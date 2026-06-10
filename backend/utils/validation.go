package utils

import (
	"errors"
	"net/url"
	"strings"
)

func ValidateEmail(email string) error {
	if email == "" || !strings.Contains(email, "@") {
		return errors.New("invalid email")
	}
	return nil
}

func ValidateURL(value string) error {
	if value == "" {
		return errors.New("url is required")
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return errors.New("invalid url")
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	return nil
}
