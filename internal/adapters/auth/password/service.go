package password

import "golang.org/x/crypto/bcrypt"

type Service struct{}

func New() Service {
	return Service{}
}

func (Service) Hash(rawPassword string) (string, error) {
	encoded, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(encoded), nil
}

func (Service) Compare(rawPassword string, passwordHash string) error {
	return bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(rawPassword))
}
