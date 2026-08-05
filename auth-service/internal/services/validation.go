package services

import (
	"regexp"

	"github.com/fidryc/nexus/auth-service/internal/domain"
)

func ValidateData(user domain.UserRegisterSchema) error {
	if user.Email == user.Password {
		return ErrEmailEqualPwd
	}
	if !ValidateEmail(user.Email) {
		return ErrInvalidEmail
	}
	if !ValidatePassword(user.Password) {
		return ErrInvalidPassword
	}
	if !ValidateUsername(user.Username) {
		return ErrInvalidUsername
	}
	return nil
}

func ValidateEmail(email string) bool {
	var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func ValidatePassword(password string) bool {
	if len(password) < 8 {
		return false
	}

	digits := 0
	hasLetter := false
	for _, r := range password {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			hasLetter = true
		default:
			// запрещаем любые символы кроме букв и цифр
			return false
		}
	}

	return digits >= 3 && hasLetter
}

func ValidateUsername(username string) bool {
	if len(username) <= 16 {
		return true
	}
	return false
}
