package dictionaries

import domaindictionaries "skipper-backend/internal/domain/dictionaries"

func skillsToResponse(skills *domaindictionaries.SkillsOutput) SkillsResponse {
	response := SkillsResponse{Skills: make([]SkillResponse, len(skills.Skills))}
	for i := range skills.Skills {
		response.Skills[i] = skillToResponse(&skills.Skills[i])
	}
	return response
}

func industriesToResponse(industries *domaindictionaries.IndustriesOutput) IndustriesResponse {
	response := IndustriesResponse{Industries: make([]IndustryResponse, len(industries.Industries))}
	for i, industry := range industries.Industries {
		response.Industries[i] = IndustryResponse{ID: industry.ID, Name: industry.Name}
	}
	return response
}

func industriesWithSkillsToResponse(groups []domaindictionaries.IndustryWithSkillsOutput) []IndustryWithSkillsResponse {
	response := make([]IndustryWithSkillsResponse, len(groups))
	for i, group := range groups {
		skills := make([]SkillResponse, len(group.Skills))
		for j, skill := range group.Skills {
			skills[j] = skillToResponse(&skill)
		}
		response[i] = IndustryWithSkillsResponse{ID: group.Industry.ID, Industry: group.Industry.Name, Skills: skills}
	}
	return response
}

func skillToResponse(skill *domaindictionaries.SkillOutput) SkillResponse {
	return SkillResponse{
		ID:       skill.ID,
		Name:     skill.Name,
		Synonyms: skill.Synonyms}
}
