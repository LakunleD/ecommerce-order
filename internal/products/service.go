package products

import (
	"context"

	"github.com/LakunleD/ecommerce-order/internal/db/repo"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
}
type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}
