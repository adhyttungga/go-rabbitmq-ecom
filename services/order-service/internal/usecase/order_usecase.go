package usecase

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/model/entity"
	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/rabbitmq"
	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/repository"
	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/pkg/utils"
)

type OrderUsecase interface {
	CreateOrder(ctx context.Context, order *entity.Order) error
	UpdateOrder(ctx context.Context, deliveryBody []byte) error
}

type OrderUsecaseImpl struct {
	repo      repository.OrderRepository
	publisher rabbitmq.OrderPublisher
}

func NewOrderUsecae(
	repo repository.OrderRepository,
	publisher rabbitmq.OrderPublisher,
) OrderUsecase {
	return &OrderUsecaseImpl{
		repo:      repo,
		publisher: publisher,
	}
}

func (uc *OrderUsecaseImpl) CreateOrder(ctx context.Context, order *entity.Order) error {
	// validate order
	if err := utils.ValidateStruct(ctx, order); err != nil {
		return errors.Join(err, errors.New("ValidateStruct"))
	}

	// store order to databse
	if err := uc.repo.CreateOrder(ctx, order); err != nil {
		return errors.Join(err, errors.New("repo.CreateOrder"))
	}

	// publish order to queue
	orderMarshal, err := json.Marshal(order)
	if err != nil {
		return errors.Join(err, errors.New("json.Marshal"))
	}

	return uc.publisher.Publish(orderMarshal)
}

func (uc *OrderUsecaseImpl) UpdateOrder(ctx context.Context, deliveryBody []byte) error {
	// unmarshal body
	var order entity.Order
	if err := json.Unmarshal(deliveryBody, &order); err != nil {
		return errors.Join(err, errors.New("json.Unmarshal"))
	}

	// validate order
	if err := utils.ValidateStruct(ctx, &order); err != nil {
		return errors.Join(err, errors.New("ValidateStruct"))
	}

	// update order
	return uc.repo.UpdateOrderStatus(ctx, order.Id, order.Status)
}
