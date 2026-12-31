package domain

import "strconv"

func ParseBigIntID(value string) (uint, error) {
	id, err := strconv.ParseUint(value, 10, min(63, strconv.IntSize))
	if err != nil || id == 0 {
		return 0, &FieldError{
			Err:    ErrValidation,
			Fields: map[string]string{"id": "must be a positive BIGINT ID"},
		}
	}

	return uint(id), nil
}
