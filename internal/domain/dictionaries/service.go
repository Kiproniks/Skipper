package dictionaries

type Service struct {
	dictionaries DictionaryRepository
}

func NewService(dictionaryRepo DictionaryRepository) *Service {
	return &Service{dictionaries: dictionaryRepo}
}
