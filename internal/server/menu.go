package server

import (
	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func (s *CoffeeServer) GetMenu(req *pb.MenuRequest, stream pb.CoffeeApp_GetMenuServer) error {
	items := getMenuItems(req.Category)
	for _, batch := range items {
		if err := stream.Send(&pb.Menu{Items: batch}); err != nil {
			return err
		}
	}
	return nil
}

func getMenuItems(category string) [][]*pb.Item {
	all := []*pb.Item{
		{Id: "1", Name: "Espresso", Price: 2.50, Category: "coffee"},
		{Id: "2", Name: "Latte", Price: 4.00, Category: "coffee"},
		{Id: "3", Name: "Croissant", Price: 3.00, Category: "food"},
	}
	if category == "" {
		return [][]*pb.Item{all}
	}
	var filtered []*pb.Item
	for _, item := range all {
		if item.Category == category {
			filtered = append(filtered, item)
		}
	}
	return [][]*pb.Item{filtered}
}
