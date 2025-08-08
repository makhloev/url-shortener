package storage

import "errors"

var (
	ErrURLNotFound = errors.New("url not found")
	ErrURLExists   = errors.New("url exists")
)

type Storage interface {
	Save(alias string, url string) error
	Get(alias string) (string, error)
	Delete(alias string) error 
}
