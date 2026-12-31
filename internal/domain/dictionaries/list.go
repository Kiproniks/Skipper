package dictionaries

import (
	"context"
	"fmt"
)

func (s *Service) ListSkills(ctx context.Context) (*SkillsOutput, error) {
	skills, err := s.dictionaries.ListSkills(ctx)
	if err != nil {
		return nil, fmt.Errorf("list dictionary skills: %w", err)
	}

	output := &SkillsOutput{Skills: make([]SkillOutput, len(skills))}
	for i := range skills {
		output.Skills[i] = *skillToOutput(&skills[i])
	}

	return output, nil
}

func (s *Service) ListIndustries(ctx context.Context) (*IndustriesOutput, error) {
	industries, err := s.dictionaries.ListIndustries(ctx)
	if err != nil {
		return nil, fmt.Errorf("list dictionary industries: %w", err)
	}

	output := &IndustriesOutput{Industries: make([]IndustryOutput, len(industries))}
	for i, industry := range industries {
		output.Industries[i] = IndustryOutput{ID: industry.ID, Name: industry.Name}
	}

	return output, nil
}

func (s *Service) ListIndustriesWithSkills(ctx context.Context) ([]IndustryWithSkillsOutput, error) {
	links, err := s.dictionaries.ListIndustrySkills(ctx)
	if err != nil {
		return nil, fmt.Errorf("list industries with skills: %w", err)
	}

	groups := make([]IndustryWithSkillsOutput, 0)
	groupIndexes := make(map[uint]int)
	for _, link := range links {
		id := link.Industry.ID
		index, exists := groupIndexes[id]
		if !exists {
			index = len(groups)
			groupIndexes[id] = index
			groups = append(groups, IndustryWithSkillsOutput{
				Industry: IndustryOutput{ID: id, Name: link.Industry.Name},
			})
		}
		groups[index].Skills = append(groups[index].Skills, *skillToOutput(&link.Skill))
	}

	return groups, nil
}
