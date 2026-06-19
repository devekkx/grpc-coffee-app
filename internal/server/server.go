package server

import (
	"github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
	"github.com/devekkx/grpc-coffee-app/internal/store"
)

type CoffeeServer struct {
	coffeeapp_protos.UnimplementedCoffeeAppServer
	store     store.OrderStore
	menuStore store.MenuStore
}

func NewCoffeeServer(s store.OrderStore, m store.MenuStore) *CoffeeServer {
	return &CoffeeServer{store: s, menuStore: m}
}
