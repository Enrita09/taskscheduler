package main

import (
	"fmt"
	"go-project/models"
)

func processOrderJobs(order models.Order) {

	fmt.Println("\nProcessing Jobs for Order:", order.OrderID)

	for i := 0; i < len(order.Jobs); i++ {

		job := order.Jobs[i]

		fmt.Println("\nJob:", job.Name)

		if job.Priority == models.Critical {
			fmt.Println("Priority: CRITICAL → Process immediately")
		} else if job.Priority == models.High {
			fmt.Println("Priority: HIGH → Process soon")
		} else {
			fmt.Println("Priority: NORMAL → Can wait")
		}

		// simulate success/failure
		if job.Name == "Process Payment" {
			fmt.Println("Payment successful")
			order.Jobs[i].Status = "Completed"
		} else {
			fmt.Println("Job executed")
			order.Jobs[i].Status = "Completed"
		}
	}
}
