package files

import (
	"io"
	"time"

	"skipper-backend/internal/domain"
)

const MaxFileSize int64 = 5 << 20
const MaxFiles = 5

type Input struct {
	Filename string
	Body     io.Reader
}

type Config struct {
	AvatarBucket  string
	PublicBucket  string
	PublicURL     string
	PrivateBucket string
	UploadTTL     time.Duration
	IOTimeout     time.Duration
	DownloadTTL   time.Duration
}

type ObjectInfo struct {
	SizeBytes   int64
	ContentType string
	Checksum    []byte
}

type DownloadOutput struct {
	URL       string
	ExpiresAt *time.Time
}

type preparedFile struct {
	file domain.StoredFile
	data []byte
}
