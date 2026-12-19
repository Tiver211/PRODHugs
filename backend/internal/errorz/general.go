package errorz

import "errors"

var (
	ErrCaptchaCooldown     = errors.New("captcha cooldown active")
	ErrInternalServerError = errors.New("internal server error")
	ErrCaptchaNotFound     = errors.New("captcha not found")
	ErrCaptchaForbidden    = errors.New("captcha forbidden")
	ErrCaptchaGone         = errors.New("captcha gone")
)
