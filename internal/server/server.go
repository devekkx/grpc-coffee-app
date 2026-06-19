package server

import "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"

type CoffeeServer struct {
	coffeeapp_protos.UnimplementedCoffeeAppServer
}

func NewCoffeeServer() *CoffeeServer {
	return &CoffeeServer{}
}
