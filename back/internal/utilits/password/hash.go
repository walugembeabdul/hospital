package password

import "golang.org/x/crypto/bcrypt"

func HashMyPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(hashed), err

}
