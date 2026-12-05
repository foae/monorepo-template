package core

import (
	"errors"

	"monorepo-template/backend/services/example/storage/postgres"
)

var (
	ErrItemNotFound     = errors.New("item not found")
	ErrItemAccessDenied = errors.New("item does not belong to this owner")
	ErrInvalidInput     = errors.New("invalid input")
)

type Service struct {
	db *postgres.Client
}

func New(db *postgres.Client) (*Service, error) {
	if db == nil {
		return nil, errors.New("database client must not be nil")
	}

	return &Service{
		db: db,
	}, nil
}

func (s *Service) Close() {
	s.db.Close()
}
