package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MentorApplicationRepository struct {
	pool  *pgxpool.Pool
	files *StoredFileRepository
}

func NewMentorApplicationRepository(pool *pgxpool.Pool, files *StoredFileRepository) *MentorApplicationRepository {
	return &MentorApplicationRepository{pool: pool, files: files}
}

func (r *MentorApplicationRepository) CheckActiveUser(ctx context.Context, userID uint) error {
	var activeID uint
	err := r.pool.QueryRow(
		ctx,
		`SELECT id 
		FROM users 
		WHERE id = $1
		 AND disabled_at IS NULL`,
		userID,
	).Scan(&activeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrUnauthorized
	}
	if err != nil {
		return fmt.Errorf("check active application user: %w", classifyPostgresError(err))
	}

	return nil
}

func (r *MentorApplicationRepository) ListByUserID(ctx context.Context, userID uint) ([]domain.MentorApplication, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT a.id, a.user_id, a.date_of_birth, i.id, i.name,
			(
				SELECT COALESCE(jsonb_agg(`+applicationSkillJSON+` ORDER BY s.id), '[]'::jsonb)
				FROM mentor_application_skills link
				JOIN skills s ON s.id = link.skill_id
				WHERE link.application_id = a.id
			),
			a.work_experience, a.status, a.applicant_comment, a.comment, a.reviewer_id, a.created_at, a.reviewed_at,
            (SELECT COALESCE(jsonb_agg(jsonb_build_object('ID',f.id,'Filename',f.filename,'ContentType',f.content_type,'SizeBytes',f.size_bytes) 
			ORDER BY link.sort_order),'[]'::jsonb)
            FROM mentor_application_attachments link 
			JOIN stored_files f ON f.id=link.file_id AND f.status='active' 
			WHERE link.application_id=a.id)
		FROM mentor_applications a
		JOIN industries i ON i.id = a.industry_id
		WHERE a.user_id = $1 AND a.archived_at IS NULL
		ORDER BY a.created_at DESC, a.id DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list mentor applications: %w", classifyPostgresError(err))
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[mentorApplicationRow])
	if err != nil {
		return nil, fmt.Errorf("read mentor applications: %w", classifyPostgresError(err))
	}

	applications := make([]domain.MentorApplication, len(items))
	for i, item := range items {
		applications[i] = mentorApplicationToDomain(item)
	}

	return applications, nil
}

func (r *MentorApplicationRepository) ListAdminCards(ctx context.Context) ([]domain.MentorApplicationCard, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT a.id, u.id, u.name, u.last_name, u.avatar_key, i.id, i.name,
			(
				SELECT COALESCE(jsonb_agg(`+applicationSkillJSON+` ORDER BY s.id), '[]'::jsonb)
				FROM mentor_application_skills link
				JOIN skills s ON s.id = link.skill_id
				WHERE link.application_id = a.id
			),
			a.status, a.reviewer_id, a.created_at, a.reviewed_at
		FROM mentor_applications a
		JOIN users u ON u.id = a.user_id
		JOIN industries i ON i.id = a.industry_id
		WHERE a.archived_at IS NULL`,
	)
	if err != nil {
		return nil, fmt.Errorf("list mentor application cards: %w", classifyPostgresError(err))
	}

	rowsData, err := pgx.CollectRows(rows, pgx.RowToStructByPos[mentorApplicationCardRow])
	if err != nil {
		return nil, fmt.Errorf("read mentor application cards: %w", classifyPostgresError(err))
	}

	cards := make([]domain.MentorApplicationCard, len(rowsData))
	for i, row := range rowsData {
		cards[i] = mentorApplicationCardToDomain(row)
	}

	return cards, nil
}

func (r *MentorApplicationRepository) GetByID(ctx context.Context, id uint) (*domain.MentorApplication, error) {
	application, err := readMentorApplication(ctx, r.pool, id)
	if err != nil {
		return nil, fmt.Errorf("get mentor application: %w", classifyPostgresError(err))
	}

	return application, nil
}

func readMentorApplication(ctx context.Context,
	db interface {
		Query(context.Context, string, ...any) (pgx.Rows, error)
	}, id uint,
) (*domain.MentorApplication, error) {
	rows, err := db.Query(
		ctx,
		`SELECT a.id, a.user_id, a.date_of_birth, i.id, i.name,
			(
				SELECT COALESCE(jsonb_agg(`+applicationSkillJSON+` ORDER BY s.id), '[]'::jsonb)
				FROM mentor_application_skills link
				JOIN skills s ON s.id = link.skill_id
				WHERE link.application_id = a.id
			),
			a.work_experience, a.status, a.applicant_comment, a.comment, a.reviewer_id, a.created_at, a.reviewed_at,
            (SELECT COALESCE(jsonb_agg(jsonb_build_object('ID',f.id,'Filename',f.filename,'ContentType',f.content_type,'SizeBytes',f.size_bytes) ORDER BY link.sort_order),'[]'::jsonb)
             FROM mentor_application_attachments link JOIN stored_files f ON f.id=link.file_id AND f.status='active' WHERE link.application_id=a.id)
		FROM mentor_applications a
		JOIN industries i ON i.id = a.industry_id
		WHERE a.id = $1 AND a.archived_at IS NULL`,
		id,
	)
	if err != nil {
		return nil, err
	}
	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[mentorApplicationRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	application := mentorApplicationToDomain(row)

	return &application, nil
}

func (r *MentorApplicationRepository) Create(
	ctx context.Context,
	userID uint,
	industryID int64,
	skillIDs []int64,
	experience []domain.MentorApplicationExperience,
	applicantComment string,
	dateOfBirth time.Time,
	fileChanges domain.ApplicationFileChanges,
) (*domain.MentorApplication, error) {
	var application *domain.MentorApplication
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		authorRole, err := lockMentorApplicationAuthor(ctx, tx, userID)
		if err != nil {
			return err
		}
		if authorRole != domain.DefaultUserRole && authorRole != domain.MentorRole {
			return domain.ErrForbidden
		}

		err = checkApplicationBirthDate(ctx, tx, userID, &dateOfBirth)
		if err != nil {
			return err
		}
		repeat, err := hasApprovedApplication(ctx, tx, userID, industryID)
		if err != nil {
			return err
		}

		var id uint
		err = tx.QueryRow(
			ctx,
			`INSERT INTO mentor_applications
			    (user_id, industry_id, work_experience, applicant_comment, date_of_birth, is_repeat)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (user_id, industry_id)
			WHERE archived_at IS NULL AND status IN ('new', 'pending') DO NOTHING
			RETURNING id`,
			userID,
			industryID,
			experience,
			applicantComment,
			dateOfBirth,
			repeat,
		).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrMentorApplicationConflict
		}
		if err != nil {
			return fmt.Errorf("insert mentor application: %w", err)
		}

		err = checkMentorApplicationSkills(ctx, tx, industryID, skillIDs, id)
		if err != nil {
			return err
		}
		err = insertMentorApplicationSkills(ctx, tx, id, userID, skillIDs, repeat)
		if err != nil {
			return err
		}

		if fileChanges.UploadID != nil {
			err = r.files.attachApplication(ctx, tx, userID, id, *fileChanges.UploadID)
			if err != nil {
				return err
			}
		}
		application, err = readMentorApplication(ctx, tx, id)
		if err != nil {
			return err
		}
		return domain.CheckMentorApplicationContent(repeat, len(application.Skills), len(application.WorkExperience), len(application.Attachments))
	})
	if err != nil {
		return nil, fmt.Errorf("create mentor application: %w", mentorApplicationWriteError(err))
	}

	return application, nil
}

func (r *MentorApplicationRepository) Patch(
	ctx context.Context,
	userID uint,
	id uint,
	industryID *int64,
	skillIDs []int64,
	experience []domain.MentorApplicationExperience,
	applicantComment *string,
	dateOfBirth *time.Time,
	fileChanges domain.ApplicationFileChanges,
) (*domain.MentorApplication, error) {
	var application *domain.MentorApplication
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := lockMentorApplicationAuthor(ctx, tx, userID)
		if err != nil {
			return err
		}

		draft, err := lockActiveMentorApplication(ctx, tx, id)
		if err != nil {
			return err
		}
		fieldsChanged := industryID != nil || skillIDs != nil || experience != nil || applicantComment != nil || dateOfBirth != nil
		err = domain.CheckMentorApplicationPatch(userID, draft.UserID, draft.Status, fieldsChanged, fileChanges.UploadID != nil, len(fileChanges.RemoveIDs))
		if err != nil {
			return err
		}
		if dateOfBirth != nil {
			err = checkApplicationBirthDate(ctx, tx, userID, dateOfBirth)
			if err != nil {
				return err
			}
		}

		repeat := draft.IsRepeat
		selectedIndustryID := draft.IndustryID
		industryChanged := industryID != nil && *industryID != selectedIndustryID
		if industryChanged {
			selectedIndustryID = *industryID
			repeat, err = hasApprovedApplication(ctx, tx, userID, selectedIndustryID)
			if err != nil {
				return err
			}
			if skillIDs == nil {
				skillIDs, err = readMentorApplicationSkillIDs(ctx, tx, id)
				if err != nil {
					return err
				}
			}
		}
		if industryChanged || skillIDs != nil {
			err = checkMentorApplicationSkills(ctx, tx, selectedIndustryID, skillIDs, id)
			if err != nil {
				return err
			}
			err = replaceMentorApplicationSkills(ctx, tx, id, userID, skillIDs, repeat, industryChanged)
			if err != nil {
				return err
			}
		}

		if industryChanged || experience != nil || applicantComment != nil || dateOfBirth != nil {
			_, err = tx.Exec(
				ctx,
				`UPDATE mentor_applications
				SET industry_id = $2,
				    work_experience = COALESCE($3::jsonb, work_experience),
				    applicant_comment = COALESCE($4::text, applicant_comment),
				    date_of_birth = COALESCE($5::date, date_of_birth),
				    is_repeat = $6
				WHERE id = $1`,
				id,
				selectedIndustryID,
				experience,
				applicantComment,
				dateOfBirth,
				repeat,
			)
			if err != nil {
				return fmt.Errorf("update mentor application: %w", err)
			}
		}

		if len(fileChanges.RemoveIDs) > 0 {
			err = r.files.detachApplication(ctx, tx, id, fileChanges.RemoveIDs, false)
			if err != nil {
				return err
			}
		}
		if fileChanges.UploadID != nil {
			err = r.files.attachApplication(ctx, tx, userID, id, *fileChanges.UploadID)
			if err != nil {
				return err
			}
		}
		application, err = readMentorApplication(ctx, tx, id)
		if err != nil {
			return err
		}
		return domain.CheckMentorApplicationContent(repeat, len(application.Skills), len(application.WorkExperience), len(application.Attachments))
	})
	if err != nil {
		return nil, fmt.Errorf("patch mentor application: %w", mentorApplicationWriteError(err))
	}

	return application, nil
}

func (r *MentorApplicationRepository) Delete(ctx context.Context, userID uint, id uint) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := lockMentorApplicationAuthor(ctx, tx, userID)
		if err != nil {
			return err
		}

		application, err := lockActiveMentorApplication(ctx, tx, id)
		if err != nil {
			return err
		}
		err = domain.CheckOwner(userID, application.UserID)
		if err != nil {
			return err
		}

		if application.Status == domain.MentorApplicationNew || application.Status == domain.MentorApplicationPending {
			err = r.files.detachApplication(ctx, tx, id, nil, true)
			if err != nil {
				return err
			}
			_, err = tx.Exec(
				ctx,
				`DELETE FROM mentor_applications
				WHERE id = $1`,
				id,
			)
			if err != nil {
				return fmt.Errorf("delete mentor application row: %w", err)
			}
			return nil
		}

		_, err = tx.Exec(
			ctx,
			`UPDATE mentor_applications
			SET archived_at = clock_timestamp()
			WHERE id = $1`,
			id,
		)
		if err != nil {
			return fmt.Errorf("archive mentor application: %w", err)
		}
		if application.Status == domain.MentorApplicationRejected {
			return nil
		}

		return revokeMentorApplicationQualification(ctx, tx, id, application)
	})
	if err != nil {
		return fmt.Errorf("delete mentor application: %w", classifyPostgresError(err))
	}

	return nil
}

func lockMentorApplicationAuthor(ctx context.Context, tx pgx.Tx, userID uint) (string, error) {
	role, err := lockActiveUserRole(ctx, tx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrUnauthorized
	}
	if err != nil {
		return "", fmt.Errorf("lock application author: %w", err)
	}

	return role, nil
}

func lockActiveMentorApplication(ctx context.Context, tx pgx.Tx, id uint) (lockedMentorApplicationRow, error) {
	var row lockedMentorApplicationRow
	err := tx.QueryRow(
		ctx,
		`SELECT user_id, industry_id, status, date_of_birth, is_repeat
		FROM mentor_applications
		WHERE id = $1 AND archived_at IS NULL
		FOR UPDATE`,
		id,
	).Scan(
		&row.UserID,
		&row.IndustryID,
		&row.Status,
		&row.DateOfBirth,
		&row.IsRepeat,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, domain.ErrNotFound
	}
	if err != nil {
		return row, fmt.Errorf("lock mentor application: %w", err)
	}

	return row, nil
}

func hasApprovedApplication(ctx context.Context, tx pgx.Tx, userID uint, industryID int64) (bool, error) {
	var approved bool
	err := tx.QueryRow(
		ctx,
		`SELECT EXISTS (
		    SELECT 1 FROM mentor_applications
		    WHERE user_id = $1 AND industry_id = $2 AND archived_at IS NULL AND status = 'approved'
		)`,
		userID,
		industryID,
	).Scan(&approved)
	if err != nil {
		return false, fmt.Errorf("read existing industry confirmation: %w", err)
	}
	return approved, nil
}

func checkApplicationBirthDate(ctx context.Context, tx pgx.Tx, userID uint, dateOfBirth *time.Time) error {
	var accountDate *time.Time
	err := tx.QueryRow(
		ctx,
		`SELECT date_of_birth FROM users
		WHERE id = $1`,
		userID,
	).Scan(&accountDate)
	if err != nil {
		return fmt.Errorf("read application author date of birth: %w", err)
	}
	return domain.CheckMentorApplicationBirthDate(accountDate, dateOfBirth)
}

func mentorApplicationWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" && pgErr.ConstraintName == "uni_mentor_applications_user_industry" {
			return domain.ErrMentorApplicationConflict
		}
		if pgErr.Code != "23503" {
			return classifyPostgresError(err)
		}
		switch pgErr.ConstraintName {
		case "fk_mentor_applications_industry":
			return &domain.FieldError{
				Err: domain.ErrValidation,
				Fields: map[string]string{
					"industry_id": "unknown industry ID",
				}}
		case "fk_mentor_application_skills_skill":
			return &domain.FieldError{
				Err: domain.ErrValidation,
				Fields: map[string]string{
					"skill_ids": "contains an unknown skill ID",
				}}
		}
	}

	return classifyPostgresError(err)
}
