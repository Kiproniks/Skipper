package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func lockMentorProfile(ctx context.Context, tx pgx.Tx, userID uint) error {
	var lockedID uint
	err := tx.QueryRow(
		ctx,
		`SELECT user_id FROM mentor_profiles
		WHERE user_id = $1
		FOR UPDATE`,
		userID,
	).Scan(&lockedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock mentor profile: %w", err)
	}
	return nil
}

func replaceMentorWorkExperience(ctx context.Context, tx pgx.Tx, userID uint, experience []domain.MentorApplicationExperience) error {
	_, err := tx.Exec(
		ctx,
		`DELETE FROM mentor_work_experience
		WHERE user_id = $1`,
		userID,
	)
	if err != nil {
		return fmt.Errorf("clear mentor work experience: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO mentor_work_experience
		    (user_id, company_name, position, start_date, end_date, description, sort_order)
		SELECT $1, item->>'company_name', item->>'position',
		    ((item->>'start_date') || '-01')::date, ((item->>'end_date') || '-01')::date,
		    item->>'description', ordinality - 1
		FROM jsonb_array_elements($2::jsonb) WITH ORDINALITY AS experience(item, ordinality)`,
		userID,
		experience,
	)
	if err != nil {
		return fmt.Errorf("replace mentor work experience: %w", err)
	}
	return nil
}

func appendMentorApplicationExperience(ctx context.Context, tx pgx.Tx, id, userID uint) error {
	_, err := tx.Exec(
		ctx,
		`WITH submitted_experience AS (
		    SELECT item->>'company_name' AS company_name, item->>'position' AS position,
		        ((item->>'start_date') || '-01')::date AS start_date,
		        ((item->>'end_date') || '-01')::date AS end_date,
		        item->>'description' AS description, ordinality
		    FROM mentor_applications application
		    CROSS JOIN LATERAL jsonb_array_elements(application.work_experience)
		        WITH ORDINALITY AS experience(item, ordinality)
		    WHERE application.id = $1
		), distinct_experience AS (
		    SELECT DISTINCT ON (company_name, position, start_date, end_date) *
		    FROM submitted_experience
		    ORDER BY company_name, position, start_date, end_date, ordinality
		), missing_experience AS (
		    SELECT candidate.*
		    FROM distinct_experience candidate
		    WHERE NOT EXISTS (
		        SELECT 1 FROM mentor_work_experience saved
		        WHERE saved.user_id = $2 AND saved.company_name = candidate.company_name
		          AND saved.position = candidate.position AND saved.start_date = candidate.start_date
		          AND saved.end_date IS NOT DISTINCT FROM candidate.end_date
		    )
		)
		INSERT INTO mentor_work_experience
		    (user_id, company_name, position, start_date, end_date, description, sort_order)
		SELECT $2, company_name, position, start_date, end_date, description,
		    (SELECT COALESCE(max(sort_order), -1) FROM mentor_work_experience WHERE user_id = $2)
		        + row_number() OVER (ORDER BY ordinality)
		FROM missing_experience`,
		id,
		userID,
	)
	if err != nil {
		return fmt.Errorf("append missing work experience from mentor application: %w", err)
	}
	return nil
}
