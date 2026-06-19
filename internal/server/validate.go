package server

import (
	"errors"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
	"github.com/devekkx/grpc-coffee-app/internal/middleware"
)

func validateOrder(order *pb.Order) error {
	if order == nil {
		return errors.New("order must not be nil")
	}
	order.CustomerName = middleware.SanitizeCustomerName(order.CustomerName)
	if order.CustomerName == "" {
		return errors.New("customer name is required")
	}
	if len(order.Items) == 0 {
		return errors.New("order must contain at least one item")
	}
	for _, item := range order.Items {
		if item.ItemId == "" {
			return errors.New("each order item must have an item ID")
		}
		if item.Quantity <= 0 {
			return errors.New("item quantity must be greater than zero")
		}
	}
	return nil
}
