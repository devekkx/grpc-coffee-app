package main

import (
	"fmt"
	"strings"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func printMenu(items []*pb.Item) {
	fmt.Println(strings.Repeat("─", 50))
	fmt.Printf("%-4s %-20s %-10s %s\n", "ID", "Name", "Price", "Category")
	fmt.Println(strings.Repeat("─", 50))
	for _, item := range items {
		avail := "✓"
		if !item.Available {
			avail = "✗"
		}
		fmt.Printf("%-4s %-20s $%-9.2f %-12s %s\n", item.Id, item.Name, item.Price, item.Category, avail)
	}
	fmt.Println(strings.Repeat("─", 50))
}

func printReceipt(r *pb.Receipt) {
	fmt.Printf("Order ID : %s\n", r.Id)
	fmt.Printf("Total    : $%.2f\n", r.Total)
}
