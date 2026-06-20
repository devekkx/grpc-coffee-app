package server

import (
	"github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
	"github.com/devekkx/grpc-coffee-app/internal/store"
)

type CoffeeServer struct {
	coffeeapp_protos.UnimplementedCoffeeAppServer
	store store.OrderStore
}

func NewCoffeeServer(s store.OrderStore) *CoffeeServer {
	return &CoffeeServer{store: s}
}
