package config

import (
	"errors"
)

var ErrTokenNotFound = errors.New("token not found")

type TokenStore interface {
	Save(token string) error
	Load() (string, error)
	Delete() error
}
