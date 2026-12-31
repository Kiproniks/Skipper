package ids

import "strconv"

func ParseInt32(value string) (int32, error) {
	id, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(id), nil
}

func ParseInt64(value string) (int64, error) {
	return strconv.ParseInt(value, 10, 64)
}
