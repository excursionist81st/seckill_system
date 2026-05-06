package utils

import (
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func StripBearer(s string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "bearer ") {
		return strings.TrimSpace(s[len("bearer "):])
	}
	return strings.TrimSpace(s)
}
func EncryptPasswordByBcrypt(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("密码加密失败：%w", err)
	}
	return string(hashedBytes), nil
}
func VerifyPasswordByBcrypt(hashedPassword string, inputPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(inputPassword))
	return err == nil
}
