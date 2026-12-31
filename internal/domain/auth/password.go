package auth

const (
	memory      uint32 = 64 * 1024
	iterations  uint32 = 3
	parallelism uint8  = 4
	saltLength         = 16
	keyLength   uint32 = 32
)

func hashPassword(password string) (string, error) {
	return "", nil
}

func checkPassword(password string, hashPassword string) (bool, error) {
	return true, nil
}
