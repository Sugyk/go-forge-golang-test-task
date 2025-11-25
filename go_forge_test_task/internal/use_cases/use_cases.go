package usecases

import (
	"context"

	"github.com/Sugyk/go_forge_test_task/internal/repository"
)

type UseCases struct {
	repo *repository.Repository
}

func NewUseCases(repo *repository.Repository) *UseCases {
	return &UseCases{
		repo: repo,
	}
}

func (u *UseCases) NumberAddUseCase(ctx context.Context, value int) ([]int, error) {
	err := u.repo.NumberAddRepository(ctx, value)
	if err != nil {
		return nil, err
	}
	return u.repo.NumberListRepository(ctx)
}
