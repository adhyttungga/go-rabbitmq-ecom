package repository

import (
	"context"
	"errors"
	"time"

	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/model/entity"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type OrderRepository interface {
	CreateOrder(ctx context.Context, order *entity.Order) error
	UpdateOrderStatus(ctx context.Context, id uuid.UUID, orderStatus string) error
}

type OrderRepositoryImpl struct {
	db *sqlx.DB
}

func NewOrderRepository(
	db *sqlx.DB,
) OrderRepository {
	return &OrderRepositoryImpl{
		db: db,
	}
}

func (repo *OrderRepositoryImpl) CreateOrder(ctx context.Context, order *entity.Order) error {
	ct := time.Now().UnixMilli() // Current time
	var id uuid.UUID
	if err := repo.db.QueryRowContext(
		ctx,
		createOrderQuery,
		order.CustomerId,
		ct,
		ct,
		order.TotalAmount,
		order.Status,
	).Scan(&id); err != nil {
		return errors.Join(err, errors.New("db.QueryRowContext"))
	}

	return nil
}

func (repo *OrderRepositoryImpl) UpdateOrderStatus(ctx context.Context, id uuid.UUID, orderStatus string) error {
	ct := time.Now().UnixMilli() // Current time
	if _, err := repo.db.ExecContext(
		ctx,
		updateOrderStatusQuery,
		orderStatus,
		ct,
		id,
	); err != nil {
		return errors.Join(err, errors.New("db.ExecContext"))
	}

	return nil
}
