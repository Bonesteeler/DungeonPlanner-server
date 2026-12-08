package service

import (
	"errors"
	"unicode/utf8"
)

const (
	minPasswordLength = 8
	maxPasswordLength = 128
)

const PasswordPolicyMessage = "Password must be 8-128 characters"

var ErrInvalidPassword = errors.New(PasswordPolicyMessage)

func validatePassword(password string) error {
	length := utf8.RuneCountInString(password)
	if length < minPasswordLength || length > maxPasswordLength {
		return ErrInvalidPassword
	}
	return nil
}
