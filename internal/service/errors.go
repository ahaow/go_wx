package service

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrInvalidLogin = errors.New("手机号或密码错误")
	ErrForbidden    = errors.New("forbidden")
)
