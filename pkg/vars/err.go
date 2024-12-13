package vars

import "errors"

var (
	ErrAlreadyExist      = errors.New("already exist")
	ErrDBNotInitialized  = errors.New("Database not initialized")
	ErrUserAlreadyExist  = errors.New("User already exists")
	ErrUserNotExist      = errors.New("User not exists")
	ErrDataLimitExceeded = errors.New("Data limit exceeded")
)
