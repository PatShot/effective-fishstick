// Package orders has Orders stuff

package orders

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	repo "github.com/patshot/go_api_prac/internal/adapters/postgresql/sqlc"
)

// Defining two vars carrying the Errors in Orders.
var (
	ErrProductNotFound = errors.New("product not found")
	ErrProductNoStock  = errors.New("product has no stock")
)

type OrderService interface {
	PlaceOrder(ctx context.Context, order createOrderParams) (repo.Order, error)
	GetAllOrders(ctx context.Context) ([]repo.Order, error)
}

type svc struct {
	repo *repo.Queries
	db   *pgx.Conn
}

func NewService(repo *repo.Queries, db *pgx.Conn) OrderService {
	return &svc{
		repo: repo,
		db:   db,
	}
}

func (s *svc) PlaceOrder(ctx context.Context, order createOrderParams) (repo.Order, error) {
	// validate payload

	// Check if CustomerId is less than or equal to zero - then,
	// we don't want that. So we return the error via fmt.Errorf.
	if order.CustomerId <= 0 {
		return repo.Order{}, fmt.Errorf("customer id is required")
	}

	// Same thing goes with Items. In order to use Insert at least one item is required.
	if len(order.Items) == 0 {
		return repo.Order{}, fmt.Errorf("at least one item is required")
	}

	// Now, we need to intiate a transaction for the Database. \
	// The database information will remain in the context.
	// Check for error. If not nil, return repo.Order{}, and propagate error forward.
	// Defer the rollback.
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, err
	}
	defer tx.Rollback(ctx)

	// Now, create a new transaction .WithTx(tx) from db.Begin.
	qtx := s.repo.WithTx(tx)

	// Create an order from order.CustomerId.
	// Handle, error; forward propagate with blank order as return.
	custOrder, err := qtx.InsertOrders(ctx, order.CustomerId)
	if err != nil {
		return repo.Order{}, err
	}

	// Look if the Product exists.
	for _, item := range order.Items {
		product, err := qtx.FindProductsById(ctx, item.ProductId)
		if err != nil {
			return repo.Order{}, ErrProductNotFound
		}
		if product.Quantity < item.Quantity {
			return repo.Order{}, ErrProductNoStock
		}

		//Insert Order Items
		_, err = qtx.InsertOrderItems(ctx, repo.InsertOrderItemsParams{
			OrderID:    custOrder.CustomerID,
			ProductID:  item.ProductId,
			Quantity:   item.Quantity,
			PriceCents: product.PriceInCents,
		})
		if err != nil {
			return repo.Order{}, err
		}

		// Update the product quantity
		// To be done.
		_, err = qtx.UpdateProductsQuantityByID(ctx, repo.UpdateProductsQuantityByIDParams{
			ID:       product.ID,
			Quantity: product.Quantity - item.Quantity,
		})
		if err != nil {
			return repo.Order{}, err
		}
	}

	// Commit the transaction
	if err := tx.Commit(ctx); err != nil {
		return repo.Order{}, err
	}

	return custOrder, nil
}

func (s *svc) GetAllOrders(ctx context.Context) ([]repo.Order, error) {
	return s.repo.ListOrders(ctx)
}
