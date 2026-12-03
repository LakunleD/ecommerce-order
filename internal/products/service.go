package products

import (
	"context"
	"errors"

	"github.com/LakunleD/ecommerce-order/internal/db/repo"
	"github.com/jackc/pgx/v5"
)

var ErrProductNotFound = errors.New("product not found")

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	GetProductByID(ctx context.Context, id int64) (repo.Product, error)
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

func (s *svc) GetProductByID(ctx context.Context, id int64) (repo.Product, error) {
	product, err := s.repo.GetProductByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return repo.Product{}, ErrProductNotFound
	}
	return product, err
}
