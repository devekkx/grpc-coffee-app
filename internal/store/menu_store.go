package store

import pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"

type MenuStore interface {
	GetItems(category string) ([]*pb.Item, error)
	GetItemByID(id string) (*pb.Item, error)
	AddItem(item *pb.Item) error
}
