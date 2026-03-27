package main

import (
	"fmt"
	"go-project/models"
)

func demonstrateVariables() {

	orderID := 101
	var customerName string = "Rahul"
	var totalAmount float64
	totalAmount = 2499.50
	var priority models.Priority = models.Critical

	fmt.Println("Order ID:", orderID)
	fmt.Println("Customer:", customerName)
	fmt.Println("Total Amount:", totalAmount)
	fmt.Println("Priority Level:", priority)
}
