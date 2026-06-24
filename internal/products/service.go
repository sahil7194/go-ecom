package products

import (
	"context"

	repo "github.com/sahil7194/ecom/internal/adapters/postgres/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	FindProductById(ctx context.Context, id int64) (repo.Product, error)
}

type svc struct {
	rep repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{rep: repo}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.rep.ListProducts(ctx)
}

func (s *svc) FindProductById(ctx context.Context, id int64) (repo.Product, error) {
	return s.rep.FindProductById(ctx, id)
}
