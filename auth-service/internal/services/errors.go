package services

import (
	"errors"
)

var (
	ErrNotFound             = errors.New("NotFoundErr")
	ErrInvalidLoginPassword = errors.New("InvalidLoginPasswordErr")
	ErrFailedCreateToken    = errors.New("FailedCreateTokenErr")
	ErrFailedSaveToken      = errors.New("FailedSaveTokenErr")
	ErrInvalidTokens        = errors.New("InvalidTokensErr")
	ErrEmailEqualPwd        = errors.New("EmailEqualPwdErr")
	ErrInvalidEmail         = errors.New("InvalidEmailErr")
	ErrInvalidPassword      = errors.New("InvalidPasswordErr")
	ErrInvalidUsername      = errors.New("InvalidUsernameErr")
)
