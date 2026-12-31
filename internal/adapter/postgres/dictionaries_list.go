package postgres

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *DictionaryRepository) ListIndustrySkills(ctx context.Context) ([]domain.IndustrySkill, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT i.id, i.name, s.id, s.name, s.synonyms
		FROM industry_skills AS link
		JOIN industries i ON i.id = link.industry_id
		JOIN skills s ON s.id = link.skill_id
		ORDER BY i.name, i.id, s.name, s.id`,
	)
	if err != nil {
		return nil, fmt.Errorf("query industry skills: %w", classifyPostgresError(err))
	}

	links, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.IndustrySkill, error) {
		var industry dictionaryItemRow
		var skill skillRow
		err := row.Scan(
			&industry.ID,
			&industry.Name,
			&skill.ID,
			&skill.Name,
			&skill.Synonyms,
		)
		if err != nil {
			return domain.IndustrySkill{}, err
		}

		return domain.IndustrySkill{
			Industry: dictionaryItemToDomain(industry),
			Skill:    skillToDomain(skill),
		}, nil
	})
	if err != nil {
		return nil, fmt.Errorf("read industry skills: %w", classifyPostgresError(err))
	}

	return links, nil
}

func (r *DictionaryRepository) ListSkills(ctx context.Context) ([]domain.Skill, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT `+skillColumns+`
		FROM skills s
		ORDER BY s.name, s.id`,
	)
	if err != nil {
		return nil, fmt.Errorf("query skills: %w", classifyPostgresError(err))
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[skillRow])
	if err != nil {
		return nil, fmt.Errorf("read skills: %w", classifyPostgresError(err))
	}

	skills := make([]domain.Skill, len(items))
	for i, row := range items {
		skills[i] = skillToDomain(row)
	}

	return skills, nil
}

func (r *DictionaryRepository) ListIndustries(ctx context.Context) ([]domain.DictionaryItem, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT id, name 
		FROM industries 
		ORDER BY name, id`,
	)
	if err != nil {
		return nil, fmt.Errorf("query industries: %w", err)
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[dictionaryItemRow])
	if err != nil {
		return nil, fmt.Errorf("read industries: %w", err)
	}

	industries := make([]domain.DictionaryItem, len(items))
	for i, row := range items {
		industries[i] = dictionaryItemToDomain(row)
	}

	return industries, nil
}
