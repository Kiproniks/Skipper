package postgres

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

const applicationSkillJSON = `jsonb_build_object('id', s.id, 'name', s.name, 'synonyms', s.synonyms, 'action', link.action)`

func readMentorApplicationSkillIDs(ctx context.Context, tx pgx.Tx, id uint) ([]int64, error) {
	rows, err := tx.Query(
		ctx,
		`SELECT skill_id FROM mentor_application_skills
		WHERE application_id = $1
		ORDER BY skill_id`,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("query application skill IDs: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("read application skill IDs: %w", err)
	}
	if ids == nil {
		return []int64{}, nil
	}
	return ids, nil
}

func insertMentorApplicationSkills(ctx context.Context, tx pgx.Tx, id, userID uint, skillIDs []int64, repeat bool) error {
	_, err := tx.Exec(
		ctx,
		`INSERT INTO mentor_application_skills (application_id, skill_id, action)
		SELECT $1, selected.skill_id,
		    CASE WHEN $4 AND profile.skill_id IS NOT NULL THEN 'remove' ELSE 'add' END
		FROM unnest($2::bigint[]) AS selected(skill_id)
		LEFT JOIN mentor_profile_skills profile ON profile.user_id = $3 AND profile.skill_id = selected.skill_id
		ON CONFLICT (application_id, skill_id) DO NOTHING`,
		id,
		skillIDs,
		userID,
		repeat,
	)
	if err != nil {
		return fmt.Errorf("insert mentor application skills: %w", err)
	}
	return nil
}

func replaceMentorApplicationSkills(ctx context.Context, tx pgx.Tx, id, userID uint, skillIDs []int64, repeat, industryChanged bool) error {
	_, err := tx.Exec(
		ctx,
		`DELETE FROM mentor_application_skills
		WHERE application_id = $1 AND ($3 OR NOT (skill_id = ANY($2::bigint[])))`,
		id,
		skillIDs,
		industryChanged,
	)
	if err != nil {
		return fmt.Errorf("remove unselected mentor application skills: %w", err)
	}
	return insertMentorApplicationSkills(ctx, tx, id, userID, skillIDs, repeat)
}

func checkMentorApplicationSkills(ctx context.Context, tx pgx.Tx, industryID int64, skillIDs []int64, applicationID uint) error {
	var industryExists bool
	var selectedSkillIDs, existingSkillIDs, industrySkillIDs []int64
	err := tx.QueryRow(
		ctx,
		`WITH selected_skills AS (
			SELECT skill_id, position
			FROM unnest(COALESCE($2::bigint[], ARRAY(
				SELECT skill_id FROM mentor_application_skills
				WHERE application_id = $3 ORDER BY skill_id
			))) WITH ORDINALITY AS selected(skill_id, position)
		)
		SELECT EXISTS (SELECT 1 FROM industries WHERE id = $1),
			ARRAY(SELECT skill_id FROM selected_skills ORDER BY position),
			ARRAY(SELECT s.id FROM skills s
				JOIN selected_skills selected ON selected.skill_id = s.id),
			ARRAY(SELECT link.skill_id FROM industry_skills link
				JOIN selected_skills selected ON selected.skill_id = link.skill_id
				WHERE link.industry_id = $1)`,
		industryID,
		skillIDs,
		applicationID,
	).Scan(
		&industryExists,
		&selectedSkillIDs,
		&existingSkillIDs,
		&industrySkillIDs,
	)
	if err != nil {
		return fmt.Errorf("read mentor application skill relations: %w", err)
	}

	return domain.CheckMentorApplicationSkills(industryExists, selectedSkillIDs, existingSkillIDs, industrySkillIDs)
}
