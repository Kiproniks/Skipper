package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

const maxMentorProfileIndustries = 10

func applyMentorApplicationQualification(ctx context.Context, tx pgx.Tx, id uint, application lockedMentorApplicationRow) error {
	err := lockMentorProfile(ctx, tx, application.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		_, err = tx.Exec(
			ctx,
			`INSERT INTO mentor_profiles (user_id, headline)
			VALUES ($1, 'Ментор')`,
			application.UserID,
		)
	}
	if err != nil {
		return fmt.Errorf("prepare mentor profile: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO mentor_profile_industries (user_id, industry_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, industry_id) DO NOTHING`,
		application.UserID,
		application.IndustryID,
	)
	if err != nil {
		return fmt.Errorf("confirm mentor profile industry: %w", err)
	}

	err = refreshMentorApplicationSkills(ctx, tx, id, application.UserID)
	if err != nil {
		return err
	}
	err = appendMentorApplicationExperience(ctx, tx, id, application.UserID)
	if err != nil {
		return err
	}
	err = checkMentorQualificationLimits(ctx, tx, application.UserID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		ctx,
		`UPDATE users
		SET role = CASE WHEN role = $2 THEN $3 ELSE role END,
		    date_of_birth = COALESCE(date_of_birth, $4::date)
		WHERE id = $1 AND (role = $2 OR (date_of_birth IS NULL AND $4::date IS NOT NULL))`,
		application.UserID,
		domain.DefaultUserRole,
		domain.MentorRole,
		application.DateOfBirth,
	)
	if err != nil {
		return fmt.Errorf("update user after mentor application approval: %w", err)
	}
	return nil
}

func revokeMentorApplicationQualification(ctx context.Context, tx pgx.Tx, id uint, application lockedMentorApplicationRow) error {
	err := lockMentorProfile(ctx, tx, application.UserID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	if err == nil {
		_, err = tx.Exec(
			ctx,
			`DELETE FROM mentor_profile_industries
			WHERE user_id = $1 AND industry_id = $2
			  AND NOT EXISTS (
			    SELECT 1 FROM mentor_applications
			    WHERE user_id = $1 AND industry_id = $2 AND status = 'approved' AND archived_at IS NULL
			  )`,
			application.UserID,
			application.IndustryID,
		)
		if err != nil {
			return fmt.Errorf("remove unconfirmed mentor profile industry: %w", err)
		}
		err = refreshMentorApplicationSkills(ctx, tx, id, application.UserID)
		if err != nil {
			return err
		}
	}

	var skillCount int
	err = tx.QueryRow(
		ctx,
		`SELECT count(*) FROM mentor_profile_skills
		WHERE user_id = $1`,
		application.UserID,
	).Scan(&skillCount)
	if err != nil {
		return fmt.Errorf("count skills after revoking mentor application: %w", err)
	}
	if skillCount > domain.MaxMentorSkills {
		return domain.ErrQualificationLimitExceeded
	}

	_, err = tx.Exec(
		ctx,
		`UPDATE users
		SET role = $2
		WHERE id = $1 AND role = $3
		  AND NOT EXISTS (
		    SELECT 1 FROM mentor_applications
		    WHERE user_id = $1 AND status = 'approved' AND archived_at IS NULL
		  )`,
		application.UserID,
		domain.DefaultUserRole,
		domain.MentorRole,
	)
	if err != nil {
		return fmt.Errorf("revoke mentor role: %w", err)
	}
	return nil
}

func refreshMentorApplicationSkills(ctx context.Context, tx pgx.Tx, id, userID uint) error {
	_, err := tx.Exec(
		ctx,
		`DELETE FROM mentor_profile_skills
		WHERE user_id = $1 AND skill_id IN (
		    SELECT skill_id FROM mentor_application_skills WHERE application_id = $2
		)`,
		userID,
		id,
	)
	if err != nil {
		return fmt.Errorf("clear affected mentor profile skills: %w", err)
	}
	_, err = tx.Exec(
		ctx,
		`WITH latest_actions AS (
		    SELECT DISTINCT ON (skill.skill_id) skill.skill_id, skill.action
		    FROM mentor_application_skills affected
		    JOIN mentor_application_skills skill ON skill.skill_id = affected.skill_id
		    JOIN mentor_applications application ON application.id = skill.application_id
		    WHERE affected.application_id = $2 AND application.user_id = $1
		      AND application.status = 'approved' AND application.archived_at IS NULL
		    ORDER BY skill.skill_id, application.reviewed_at DESC, application.id DESC
		)
		INSERT INTO mentor_profile_skills (user_id, skill_id)
		SELECT $1, skill_id FROM latest_actions WHERE action = 'add'`,
		userID,
		id,
	)
	if err != nil {
		return fmt.Errorf("apply latest approved mentor skill actions: %w", err)
	}
	return nil
}

func checkMentorQualificationLimits(ctx context.Context, tx pgx.Tx, userID uint) error {
	var industries, skills, experience int
	err := tx.QueryRow(
		ctx,
		`SELECT
		    (SELECT count(*) FROM mentor_profile_industries WHERE user_id = $1),
		    (SELECT count(*) FROM mentor_profile_skills WHERE user_id = $1),
		    (SELECT count(*) FROM mentor_work_experience WHERE user_id = $1)`,
		userID,
	).Scan(
		&industries,
		&skills,
		&experience,
	)
	if err != nil {
		return fmt.Errorf("count mentor profile qualifications: %w", err)
	}
	if industries > maxMentorProfileIndustries || skills > domain.MaxMentorSkills || experience > domain.MaxMentorWorkExperience {
		return domain.ErrQualificationLimitExceeded
	}
	return nil
}
