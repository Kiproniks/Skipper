package postgres

import "skipper-backend/internal/domain"

func skillToDomain(row skillRow) domain.Skill {
	synonyms := row.Synonyms
	if synonyms == nil {
		synonyms = []string{}
	}
	return domain.Skill{
		ID:       row.ID,
		Name:     row.Name,
		Synonyms: synonyms,
	}
}

func skillToRow(skill domain.Skill) skillRow {
	synonyms := skill.Synonyms
	if synonyms == nil {
		synonyms = []string{}
	}
	return skillRow{
		ID:       skill.ID,
		Name:     skill.Name,
		Synonyms: synonyms,
	}
}

func dictionaryItemToDomain(row dictionaryItemRow) domain.DictionaryItem {
	return domain.DictionaryItem{
		ID:   row.ID,
		Name: row.Name,
	}
}

func dictionaryItemToRow(item domain.DictionaryItem) dictionaryItemRow {
	return dictionaryItemRow{
		ID:   item.ID,
		Name: item.Name,
	}
}
