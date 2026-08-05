package services

import "errors"

var ErrEmailExists = errors.New("EmailExistsErr")
var ErrUsernameExists = errors.New("UsernameExistsErr")
var ErrInvalidEmail = errors.New("InvalidEmailErr")
var ErrInvalidHashedPassword = errors.New("InvalidHashedPasswordErr")
var ErrNoRows = errors.New("NoRowsErr")
