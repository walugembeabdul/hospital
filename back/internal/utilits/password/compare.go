package password

import "golang.org/x/crypto/bcrypt"

func ConfirmMyPassword(hashed, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password))
	return err == nil
}
