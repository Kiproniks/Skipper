package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MentorProfileRepository struct {
	pool *pgxpool.Pool
}

func NewMentorProfileRepository(pool *pgxpool.Pool) *MentorProfileRepository {
	return &MentorProfileRepository{pool: pool}
}

func (r *MentorProfileRepository) GetByUserID(ctx context.Context, userID uint) (*domain.MentorProfile, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return nil, fmt.Errorf("begin mentor profile read: %w", err)
	}
	defer rollbackMentorProfileTx(ctx, tx)

	row, err := readMentorProfile(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("commit mentor profile read: %w", err)
	}

	mentor := profileToDomain(*row)
	return &mentor, nil
}

func (r *MentorProfileRepository) Update(
	ctx context.Context,
	userID uint,
	changes domain.MentorProfileChanges,
) (*domain.MentorProfile, error) {
	row := profileChangesToRow(changes)

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return nil, fmt.Errorf("begin mentor profile update: %w", err)
	}
	defer rollbackMentorProfileTx(ctx, tx)

	role, err := lockActiveUserRole(ctx, tx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUnauthorized
	}
	if err != nil {
		return nil, fmt.Errorf("lock user for mentor profile update: %w", err)
	}
	if role != domain.MentorRole {
		return nil, domain.ErrForbidden
	}
	err = lockMentorProfile(ctx, tx, userID)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(
		ctx,
		`UPDATE mentor_profiles SET
		headline = COALESCE($2, headline),
		about = COALESCE($3, about),
		help_topics = COALESCE($4, help_topics),
		accepting_new_clients = COALESCE($5, accepting_new_clients),
		contacts = COALESCE($6::jsonb, contacts),
		updated_at = clock_timestamp()
		WHERE user_id = $1`,
		userID, row.Headline, row.About, row.HelpTopics, row.AcceptingNewClients, row.Contacts,
	)
	if err != nil {
		return nil, fmt.Errorf("update mentor profile fields: %w", err)
	}
	if changes.WorkExperience != nil {
		err = replaceMentorWorkExperience(ctx, tx, userID, changes.WorkExperience)
		if err != nil {
			return nil, err
		}
	}

	updatedRow, err := readMentorProfile(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("commit mentor profile update: %w", err)
	}

	mentor := profileToDomain(*updatedRow)
	return &mentor, nil
}

func readMentorProfile(ctx context.Context, tx pgx.Tx, userID uint) (*profileRow, error) {
	var row profileRow
	err := tx.QueryRow(
		ctx,
		`SELECT 
		p.user_id, p.headline, p.about,
		p.help_topics, p.accepting_new_clients,
		p.created_at, p.updated_at, p.contacts,
		COALESCE(stats.completed_sessions_count, 0), COALESCE(stats.reviews_count, 0), stats.rating_average,
		COALESCE((SELECT jsonb_agg(`+reviewJSON+` ORDER BY r.created_at DESC, r.id DESC)
			FROM reviews r JOIN users u ON u.id = r.author_id WHERE r.mentor_id = p.user_id AND r.deleted_at IS NULL), '[]'::jsonb)
		FROM mentor_profiles p
		LEFT JOIN mentor_stats stats ON stats.mentor_id = p.user_id
		WHERE p.user_id = $1`,
		userID,
	).Scan(
		&row.UserID,
		&row.Headline,
		&row.About,
		&row.HelpTopics,
		&row.AcceptingNewClients,
		&row.CreatedAt,
		&row.UpdatedAt,
		&row.Contacts,
		&row.CompletedSessionsCount,
		&row.ReviewsCount,
		&row.RatingAverage,
		&row.Reviews,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read mentor profile fields: %w", err)
	}

	rows, err := tx.Query(
		ctx,
		`SELECT `+skillColumns+`
		FROM skills s
		JOIN mentor_profile_skills p ON p.skill_id = s.id
		WHERE p.user_id = $1
		ORDER BY s.id`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query mentor skills: %w", err)
	}
	row.Skills, err = pgx.CollectRows(rows, pgx.RowToStructByPos[skillRow])
	if err != nil {
		return nil, fmt.Errorf("read mentor skills: %w", err)
	}

	rows, err = tx.Query(
		ctx,
		`SELECT i.id, i.name
		FROM industries i 
		JOIN mentor_profile_industries p 
		ON p.industry_id = i.id
		WHERE p.user_id = $1 
		ORDER BY i.id`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query mentor industries: %w", err)
	}
	row.Industries, err = pgx.CollectRows(rows, pgx.RowToStructByPos[dictionaryItemRow])
	if err != nil {
		return nil, fmt.Errorf("read mentor industries: %w", err)
	}

	rows, err = tx.Query(
		ctx,
		`SELECT 
		id, user_id, company_name, 
		position, start_date, end_date,
		description, sort_order 
		FROM mentor_work_experience
		WHERE user_id = $1 
		ORDER BY sort_order`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query mentor work experience: %w", err)
	}
	row.WorkExperience, err = pgx.CollectRows(rows, pgx.RowToStructByPos[workExperienceRow])
	if err != nil {
		return nil, fmt.Errorf("read mentor work experience: %w", err)
	}

	return &row, nil
}

func rollbackMentorProfileTx(ctx context.Context, tx pgx.Tx) {
	rollbackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_ = tx.Rollback(rollbackCtx)
}
