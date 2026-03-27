package models

// Custom type
type Priority int

const (
	Low Priority = iota
	Medium
	High
	Critical
)

// Job represents a task in the system
type Job struct {
	ID       int
	Name     string
	Priority Priority
	Status   string
}

// Order represents an e-commerce order
type Order struct {
	OrderID  int
	Customer string
	Amount   float64
	Jobs     []Job
}
