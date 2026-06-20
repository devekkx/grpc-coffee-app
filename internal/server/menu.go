package server

import (
	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func (s *CoffeeServer) GetMenu(req *pb.MenuRequest, stream pb.CoffeeApp_GetMenuServer) error {
	items, err := s.menuStore.GetItems(req.Category)
	if err != nil {
		return err
	}
	return stream.Send(&pb.Menu{Items: items})
}
