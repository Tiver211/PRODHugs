package errorz

import "errors"

var (
	ErrCodeUnavailable     = errors.New("password code delivery unavailable")
	ErrCodeLimit           = errors.New("password code requested too recently")
	ErrInvalidPasswordCode = errors.New("invalid or expired password code")
	ErrUserAlreadyExists   = errors.New("user already exists")
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrWrongPassword       = errors.New("wrong password")
	ErrUserBanned          = errors.New("user is banned")
	ErrCannotBanAdmin      = errors.New("cannot ban admin")
	ErrCannotDeleteAdmin   = errors.New("cannot delete admin")
	ErrUserBlocked         = errors.New("user is blocked")
	ErrCannotBlockSelf     = errors.New("cannot block yourself")
	ErrInvalidTelegramID   = errors.New("invalid telegram ID")
	ErrTelegramIDTaken     = errors.New("telegram ID already linked to another account")
)
