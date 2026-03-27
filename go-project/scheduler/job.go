package scheduler

import (
	"fmt"
	"math/rand"
	"time"
)

type Priority int
type JobStatus int
type JobType string

const (
	Low Priority = iota
	Medium
	High
	Critical
)

const (
	Pending JobStatus = iota
	Running
	Completed
	Failed
)

const (
	PaymentProcessing  JobType = "Payment Processing"
	InventoryUpdate    JobType = "Inventory Update"
	EmailConfirmation  JobType = "Email Confirmation"
	InvoiceGeneration  JobType = "Invoice Generation"
	WarehouseNotify    JobType = "Warehouse Notification"
)

type Job struct {
	ID          string
	OrderID     string
	Type        JobType
	Priority    Priority
	Status      JobStatus
	CreatedAt   time.Time
	StartedAt   *time.Time
	CompletedAt *time.Time
	WorkerID    int
	Attempts    int
	Error       error
}

func (p Priority) String() string {
	return []string{"Low", "Medium", "High", "Critical"}[p]
}

func (s JobStatus) String() string {
	return []string{"Pending", "Running", "Completed", "Failed"}[s]
}

// Execute the job (simulate work)
func (j *Job) Execute(workerID int) error {
	j.WorkerID = workerID
	j.Status = Running
	now := time.Now()
	j.StartedAt = &now

	// Simulate different execution times
	var duration time.Duration
	switch j.Type {
	case PaymentProcessing:
		duration = time.Duration(1000+rand.Intn(2000)) * time.Millisecond
	case InventoryUpdate:
		duration = time.Duration(500+rand.Intn(1000)) * time.Millisecond
	case EmailConfirmation:
		duration = time.Duration(800+rand.Intn(1200)) * time.Millisecond
	case InvoiceGeneration:
		duration = time.Duration(1200+rand.Intn(1800)) * time.Millisecond
	case WarehouseNotify:
		duration = time.Duration(400+rand.Intn(600)) * time.Millisecond
	}

	time.Sleep(duration)

	// Simulate 10% failure rate
	if rand.Float64() < 0.1 {
		j.Status = Failed
		j.Error = fmt.Errorf("simulated failure")
		completed := time.Now()
		j.CompletedAt = &completed
		return j.Error
	}

	j.Status = Completed
	completed := time.Now()
	j.CompletedAt = &completed
	return nil
}

// Create jobs for an order
func CreateJobsForOrder(orderID string, priority Priority) []*Job {
	jobTypes := []struct {
		Type     JobType
		Priority Priority
	}{
		{PaymentProcessing, Critical},   // Always critical
		{InventoryUpdate, High},         // Always high
		{EmailConfirmation, priority},   // Use order priority
		{InvoiceGeneration, priority},   // Use order priority
		{WarehouseNotify, Low},          // Always low
	}

	jobs := make([]*Job, len(jobTypes))
	for i, jt := range jobTypes {
		jobs[i] = &Job{
			ID:        fmt.Sprintf("J-%s-%d", orderID, i+1),
			OrderID:   orderID,
			Type:      jt.Type,
			Priority:  jt.Priority,
			Status:    Pending,
			CreatedAt: time.Now(),
			Attempts:  0,
		}
	}

	return jobs
}