// Service handles the Business Logic of the product services.

package products

import (
	"context"

	repo "github.com/patshot/go_api_prac/internal/adapters/postgresql/sqlc"
)

type ProductService interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	FindProductsById(ctx context.Context, id int64) (repo.Product, error)
}

type svc struct {
	// Attach Repo here
	repo repo.Querier
}

func NewService(repo repo.Querier) ProductService {
	return &svc{
		repo: repo,
	}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *svc) FindProductsById(ctx context.Context, id int64) (repo.Product, error) {
	return s.repo.FindProductsById(ctx, id)
}

func (s *svc) UpdateProductsQuantityByID(ctx context.Context, id int64, quantity int64) (repo.Product, error) {
	return s.repo.UpdateProductsQuantityByID(ctx, repo.UpdateProductsQuantityByIDParams{
		ID:       id,
		Quantity: int32(quantity),
	})
}
