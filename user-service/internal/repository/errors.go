package repository

import (
	"errors"
)

var ErrRepository = errors.New("UniqueConstraintErr")
var ErrUniqueConstraint = errors.New("UniqueConstraintErr")
var ErrEmailUniqueConstraint = errors.New("EmailUniqueConstraintErr")
var ErrUsernameUniqueConstraint = errors.New("EmailUniqueConstraintErr")
var ErrNoRows = errors.New("NoRowsErr")
