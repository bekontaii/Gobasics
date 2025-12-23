package main

import (
	"fmt"
)

type Item struct {
	Name  string
	Price float64
}
type Order struct {
	items []Item
	ID    uint64
}
type Store struct {
	Orders map[uint64]Order
}

func (s *Store) AddOrder(order Order) error {
	if _, ok := s.Orders[order.ID]; ok {
		return fmt.Errorf("Order %v already exists", order.ID)
	}
	s.Orders[order.ID] = order
	return nil
}
func (s *Store) AddItem(OrderID uint64, item Item) error {
	if _, ok := s.Orders[OrderID]; !ok {
		return fmt.Errorf("Order %v does not exist", OrderID)
	}
	if item.Name == "" {
		return fmt.Errorf("Item %v does not exist", item.Name)
	}
	if item.Price <= 0 {
		return fmt.Errorf("Item %v does not have a valid price", item.Name)
	}
	order := s.Orders[OrderID]
	order.items = append(order.items, item)
	s.Orders[OrderID] = order
	return nil
}
func (s *Store) RemoveItem(OrderID uint64, itemName string) error {
	if _, ok := s.Orders[OrderID]; !ok {
		return fmt.Errorf("Order %v does not exist", OrderID)
	}
	order := s.Orders[OrderID]

	for i := 0; i < len(order.items); i++ {
		if order.items[i].Name == itemName {
			order.items = append(order.items[:i], order.items[i+1:]...)
			s.Orders[OrderID] = order
			return nil
		}
	}

	return fmt.Errorf("Item %v does not exist", itemName)
}
func (s *Store) ListOrders() []Order {
	var orders []Order
	for _, order := range s.Orders {
		orders = append(orders, order)
	}
	return orders
}
func (s *Store) TotalRevenue() float64 {
	var revenue float64
	for _, order := range s.Orders {
		for _, item := range order.items {
			revenue += item.Price
		}
	}
	return revenue
}
func main() {
	store := Store{Orders: make(map[uint64]Order)}
	for {
		fmt.Println("\nMagazin")
		fmt.Println("1.Create Order")
		fmt.Println("2.Create Item")
		fmt.Println("3.Remove Item from Order")
		fmt.Println("4.List Orders")
		fmt.Println("5.Show Total Revenue")
		fmt.Println("6.Exit")

		var choice int
		fmt.Println("Choose option: ")
		fmt.Scan(&choice)
		switch choice {
		case 1:
			var ID uint64
			fmt.Println("Enter Order ID:")
			fmt.Scan(&ID)
			store.AddOrder(Order{ID: ID})
		case 2:

			var id uint64
			fmt.Print("Enter Order ID: ")
			fmt.Scan(&id)

			var item Item
			fmt.Print("Enter Item Name: ")
			fmt.Scan(&item.Name)
			fmt.Print("Enter Item Price: ")
			fmt.Scan(&item.Price)

			err := store.AddItem(id, item)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Item added")
			}
		case 3:
			var id uint64
			var name string
			fmt.Println("Enter Order ID: ")
			fmt.Scan(&id)
			fmt.Println("Enter Item Name: ")
			fmt.Scan(&name)
			err := store.RemoveItem(id, name)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Item removed")
			}
		case 4:
			for _, order := range store.ListOrders() {
				fmt.Println("Order ID", order.ID)
				for _, item := range order.items {
					fmt.Println(item.Name, item.Price)
				}
			}
		case 5:
			fmt.Println("Total Revenue:", store.TotalRevenue())
		case 6:
			fmt.Println("Bye")
			return

		default:
			fmt.Println("Error")
		}

	}
}
