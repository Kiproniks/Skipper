package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const skillColumns = `s.id, s.name, s.synonyms`
const skillJSON = `jsonb_build_object('id', s.id, 'name', s.name, 'synonyms', s.synonyms)`
const skillReturning = `id, name, synonyms`

type DictionaryRepository struct {
	pool *pgxpool.Pool
}

func NewDictionaryRepository(pool *pgxpool.Pool) *DictionaryRepository {
	return &DictionaryRepository{pool: pool}
}

func (r *DictionaryRepository) CreateSkill(ctx context.Context, skill domain.Skill) (*domain.Skill, error) {
	row := skillToRow(skill)

	err := r.pool.QueryRow(
		ctx,
		`INSERT INTO skills
		(name, synonyms)
		VALUES ($1, $2)
		RETURNING `+skillReturning,
		row.Name,
		row.Synonyms,
	).Scan(
		&row.ID,
		&row.Name,
		&row.Synonyms,
	)
	if err != nil {
		return nil, fmt.Errorf("create skill: %w", classifyPostgresError(err))
	}

	created := skillToDomain(row)

	return &created, nil
}

func (r *DictionaryRepository) UpdateSkill(ctx context.Context, id int64, changes domain.SkillChanges) (*domain.Skill, error) {
	var row skillRow

	err := r.pool.QueryRow(
		ctx,
		`UPDATE skills
		SET name = COALESCE($2, name), synonyms = COALESCE($3, synonyms)
		WHERE id = $1 RETURNING `+skillReturning,
		id,
		changes.Name,
		changes.Synonyms,
	).Scan(
		&row.ID,
		&row.Name,
		&row.Synonyms,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update skill: %w", classifyPostgresError(err))
	}

	updated := skillToDomain(row)

	return &updated, nil
}

func (r *DictionaryRepository) CreateIndustry(ctx context.Context, industry domain.DictionaryItem) (*domain.DictionaryItem, error) {
	row := dictionaryItemToRow(industry)

	err := r.pool.QueryRow(ctx,
		`INSERT INTO industries (name) 
		VALUES ($1) RETURNING id, name`,
		row.Name,
	).Scan(&row.ID, &row.Name)
	if err != nil {
		return nil, fmt.Errorf("create industry: %w", err)
	}

	created := dictionaryItemToDomain(row)

	return &created, nil
}

func (r *DictionaryRepository) GetSkillsByIDs(ctx context.Context, ids []int64) ([]domain.Skill, error) {
	if len(ids) == 0 {
		return []domain.Skill{}, nil
	}

	rows, err := r.pool.Query(ctx,
		`SELECT `+skillColumns+`
		FROM skills s
		WHERE s.id = ANY($1::bigint[])
		ORDER BY s.id`,
		ids,
	)
	if err != nil {
		return nil, fmt.Errorf("query skills by IDs: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[skillRow])
	if err != nil {
		return nil, fmt.Errorf("read skills by IDs: %w", err)
	}

	skills := make([]domain.Skill, len(items))
	for i, row := range items {
		skills[i] = skillToDomain(row)
	}

	return skills, nil
}

func (r *DictionaryRepository) GetIndustriesByIDs(ctx context.Context, ids []int64) ([]domain.DictionaryItem, error) {
	if len(ids) == 0 {
		return []domain.DictionaryItem{}, nil
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, name 
		FROM industries 
		WHERE id = ANY($1::bigint[]) 
		ORDER BY id`,
		ids,
	)
	if err != nil {
		return nil, fmt.Errorf("query industries by IDs: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[dictionaryItemRow])
	if err != nil {
		return nil, fmt.Errorf("read industries by IDs: %w", err)
	}

	industries := make([]domain.DictionaryItem, len(items))
	for i, row := range items {
		industries[i] = dictionaryItemToDomain(row)
	}

	return industries, nil
}
