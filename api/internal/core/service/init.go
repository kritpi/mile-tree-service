package service

import "github.com/kritpi/mile-tree-service/api/internal/core/port"

type service struct {
	repo port.Repository
}

func New(repo port.Repository) port.Service {
	return &service{
		repo: repo,
	}
}
