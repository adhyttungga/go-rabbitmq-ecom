package delivery

import (
	"errors"
	"log"
	"net/http"

	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/model/entity"
	"github.com/adhyttungga/go-rabbitmq-os/services/order-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type OrderDelivery interface{
	CreateOrder(c *gin.Context)
}

type OderDeliveryImpl struct {
	uc usecase.OrderUsecase
}

func NewOrderDelivery(
	uc usecase.OrderUsecase,
) OrderDelivery {
	return &OderDeliveryImpl{
		uc: uc,
	}
}

func (d *OderDeliveryImpl) CreateOrder(c *gin.Context) {
	var order entity.Order
	// Parse JSON request
	if err := c.ShouldBindJSON(&order); err != nil {
		log.Printf("error parse JSON request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   errors.Join(err, errors.New("c.ShouldBindJSON")).Error(),
			"message": "invalid request body",
		})
		return
	}

	err := d.uc.CreateOrder(c.Request.Context(), &order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   errors.Join(err, errors.New("uc.CreateOrder")).Error(),
			"message": "failed to create order",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "Success",
		"message": "Order has been created",
		"data":    order,
	})
}
