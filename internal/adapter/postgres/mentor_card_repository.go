package postgres

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MentorCardRepository struct {
	pool *pgxpool.Pool
}

func NewMentorCardRepository(pool *pgxpool.Pool) *MentorCardRepository {
	return &MentorCardRepository{pool: pool}
}

func (r *MentorCardRepository) List(ctx context.Context) ([]domain.MentorCard, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT u.id, u.name, u.last_name, u.avatar_key, p.headline, p.accepting_new_clients,
			(
				SELECT COALESCE(jsonb_agg(`+skillJSON+` ORDER BY s.id), '[]'::jsonb)
				FROM mentor_profile_skills link
				JOIN skills s ON s.id = link.skill_id
				WHERE link.user_id = u.id
			) AS skills,
			(
				SELECT COALESCE(jsonb_agg(jsonb_build_object('id', i.id, 'name', i.name) ORDER BY i.id), '[]'::jsonb)
				FROM mentor_profile_industries link
				JOIN industries i ON i.id = link.industry_id
				WHERE link.user_id = u.id
			) AS industries,
			COALESCE(stats.completed_sessions_count, 0), COALESCE(stats.reviews_count, 0), stats.rating_average
		FROM users u
		JOIN mentor_profiles p ON p.user_id = u.id
		LEFT JOIN mentor_stats stats ON stats.mentor_id = u.id
		WHERE u.role = 'mentor' AND u.disabled_at IS NULL
		ORDER BY u.id`)
	if err != nil {
		return nil, fmt.Errorf("query mentor cards: %w", classifyPostgresError(err))
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[mentorCardRow])
	if err != nil {
		return nil, fmt.Errorf("read mentor cards: %w", classifyPostgresError(err))
	}

	mentorCards := make([]domain.MentorCard, len(items))
	for i, row := range items {
		mentorCards[i] = mentorCardToDomain(row)
	}

	return mentorCards, nil
}
