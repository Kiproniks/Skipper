package files

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/links"

	"github.com/google/uuid"
)

type Service struct {
	files   Repository
	storage Storage
	cfg     Config
}

func NewService(repository Repository, storage Storage, cfg Config) *Service {
	if cfg.UploadTTL <= 0 {
		cfg.UploadTTL = 10 * time.Minute
	}
	if cfg.IOTimeout <= 0 {
		cfg.IOTimeout = 30 * time.Second
	}
	if cfg.DownloadTTL <= 0 {
		cfg.DownloadTTL = 5 * time.Minute
	}
	return &Service{
		files:   repository,
		storage: storage,
		cfg:     cfg,
	}
}

func (s *Service) Upload(ctx context.Context, userID uint, purpose string, inputs []Input) (*domain.FileUpload, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}
	err := validateUpload(purpose, inputs)
	if err != nil {
		return nil, err
	}
	kind, bucket := domain.FilePrivate, s.cfg.PrivateBucket
	if purpose == domain.FileArticle {
		kind, bucket = domain.FilePublic, s.cfg.PublicBucket
	} else if purpose == domain.FileAvatar {
		kind, bucket = domain.FilePublic, s.cfg.AvatarBucket
	}
	if bucket == "" {
		return nil, domain.ErrServiceUnavailable
	}
	upload := domain.FileUpload{
		ID:            uuid.New(),
		OwnerID:       userID,
		Purpose:       purpose,
		ExpectedFiles: len(inputs),
		ExpiresAt:     time.Now().UTC().Add(s.cfg.UploadTTL),
	}
	prepared := make([]preparedFile, len(inputs))
	for i, input := range inputs {
		item, err := prepareInput(input, i, purpose)
		if err != nil {
			return nil, err
		}
		item.file.UploadID = upload.ID
		item.file.OwnerID = &upload.OwnerID
		item.file.Purpose = purpose
		item.file.StorageKind = kind
		item.file.Bucket = bucket
		objectID := uuid.NewString()
		item.file.ObjectKey = fmt.Sprintf("%s/%d/%s", purpose, userID, objectID)
		if purpose == domain.FileAvatar {
			extension := "png"
			if item.file.ContentType == "image/jpeg" {
				extension = "jpeg"
			}
			item.file.ObjectKey = fmt.Sprintf("users/%d/%s.%s", userID, objectID, extension)
			item.file.Filename = "avatar." + extension
		}
		prepared[i] = item
		upload.Files = append(upload.Files, item.file)
	}
	registered, err := s.files.Register(ctx, upload)
	if err != nil {
		return nil, fmt.Errorf("register upload: %w", err)
	}
	for i, file := range registered.Files {
		err = s.putAndVerify(ctx, file, prepared[i].data)
		if err == nil {
			err = s.files.MarkUploaded(ctx, upload.ID, file.ID)
		}
		if err != nil {
			s.Abort(ctx, upload.ID)
			return nil, fmt.Errorf("upload file: %w", err)
		}
	}
	return registered, nil
}

func (s *Service) putAndVerify(ctx context.Context, file domain.StoredFile, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.IOTimeout)
	defer cancel()
	err := s.storage.PutFile(ctx, file, bytes.NewReader(data))
	if err != nil {
		return errors.Join(domain.ErrServiceUnavailable, err)
	}
	info, err := s.storage.HeadFile(ctx, file.Bucket, file.ObjectKey)
	if err != nil {
		return errors.Join(domain.ErrServiceUnavailable, err)
	}
	if info.SizeBytes != file.SizeBytes || info.ContentType != file.ContentType || !bytes.Equal(info.Checksum, file.Checksum) {
		return fmt.Errorf("uploaded file metadata or checksum mismatch: %w", domain.ErrServiceUnavailable)
	}
	return nil
}

func (s *Service) Abort(ctx context.Context, id uuid.UUID) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	err := s.files.Abort(ctx, id)
	if err != nil {
		slog.Error("abort file upload", "upload_id", id, "error", err)
	}
}

func (s *Service) Download(ctx context.Context, userID uint, canReadAny bool, rawID string) (*DownloadOutput, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	file, err := s.files.DownloadFile(ctx, userID, canReadAny, id)
	if err != nil {
		return nil, err
	}
	if file.StorageKind == domain.FilePublic {
		url, err := links.GetObjectLink(s.cfg.PublicURL, file.ObjectKey)
		if err != nil {
			return nil, err
		}
		return &DownloadOutput{
			URL: *url,
		}, nil
	}
	return s.PresignDownload(ctx, *file)
}

func (s *Service) PresignDownload(ctx context.Context, file domain.StoredFile) (*DownloadOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.IOTimeout)
	defer cancel()
	expires := time.Now().UTC().Truncate(time.Second).Add(s.cfg.DownloadTTL.Truncate(time.Second))
	url, err := s.storage.PresignFile(ctx, file, s.cfg.DownloadTTL)
	if err != nil {
		return nil, errors.Join(domain.ErrServiceUnavailable, err)
	}
	return &DownloadOutput{
		URL:       url,
		ExpiresAt: &expires,
	}, nil
}
