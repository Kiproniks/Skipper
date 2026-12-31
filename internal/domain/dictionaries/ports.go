package dictionaries

import (
	"context"

	"skipper-backend/internal/domain"
)

type DictionaryRepository interface {
	ListSkills(ctx context.Context) ([]domain.Skill, error)
	ListIndustries(ctx context.Context) ([]domain.DictionaryItem, error)
	ListIndustrySkills(ctx context.Context) ([]domain.IndustrySkill, error)
	CreateSkill(ctx context.Context, skill domain.Skill) (*domain.Skill, error)
	UpdateSkill(ctx context.Context, id int64, changes domain.SkillChanges) (*domain.Skill, error)
	CreateIndustry(ctx context.Context, industry domain.DictionaryItem) (*domain.DictionaryItem, error)
}
