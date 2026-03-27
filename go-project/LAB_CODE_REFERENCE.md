# Lab Code Reference - Exact Line Numbers & Copy-Paste Snippets

## Lab 1: Variables & Types

### File: `models/order.go` - Lines 1-27

**Copy this entire section:**
```go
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
```

**What to highlight for Lab 1:**
- Line 4: `type Priority int` - Custom type as variable
- Lines 6-11: Constants with iota (Low=0, Medium=1, High=2, Critical=3)
- Lines 14-19: Job struct with different data types (int, string)
- Lines 22-27: Order struct with int, string, float64, and slice types

### File: `models/user.go` - Lines 1-11

**Copy this section:**
```go
package models

import "database/sql"

// User represents a user in the system
type User struct {
	ID           int
	Username     string
	PasswordHash string
	Role         string // "admin" or "user"
}
```

**What to highlight:**
- Variable types: int, string (multiple string fields for different purposes)
- User struct demonstrates multiple variable types

---

## Lab 2: Control Flow

### File: `main.go` - Lines 18-54

**Copy this section (Control flow & routing logic):**
```go
func main() {
	// Initialize database
	db, err := models.InitDB("goqueue.db")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	// Create users table if not exists
	if err := models.CreateUsersTable(db); err != nil {
		log.Fatalf("Failed to create users table: %v", err)
	}

	// Initialize scheduler with 10 workers
	scheduler.InitScheduler(10)

	router := gin.Default()

	// Serve static files
	router.Static("/static", "./static")

	// Load HTML templates
	router.LoadHTMLGlob("templates/*.html")

	// Pass db to handlers via context or global (for now, set as global)
	handlers.SetDB(db)

	// Routes
	router.GET("/", handlers.RequireAuth(handlers.DashboardHandler))
	router.GET("/submit", handlers.RequireAuth(handlers.SubmitPageHandler))

	// API routes
	api := router.Group("/api")
	{
		api.POST("/submit-order", handlers.RequireAuth(handlers.SubmitOrderHandler))
```

**What to highlight for Lab 2:**
- Lines 20-24: If-else error handling (if err != nil)
- Lines 25-26: If-else error handling for table creation
- Lines 43-48: Routes with conditional middleware (RequireAuth)
- Lines 50-53: Grouping logic for API routes

---

## Lab 3: Arrays & Slices

### File: `models/order.go` - Line 26

**Slice of Job structs:**
```go
// Order represents an e-commerce order
type Order struct {
	OrderID  int
	Customer string
	Amount   float64
	Jobs     []Job     // <-- THIS IS A SLICE
}
```

**What to highlight:**
- Line 26: `Jobs []Job` - Dynamic slice of Job structs (no fixed size)

### File: `scheduler/job.go` - Lines 94-105

**Function that creates slice of jobs:**
```go
// Create jobs for an order
func CreateJobsForOrder(orderID string, priority Priority) []*Job {
	jobTypes := []struct {
		Type     JobType
		Priority Priority
```

**What to highlight:**
- Return type `[]*Job` - Return a slice of pointers to Job
- `[]struct` - Creating an anonymous struct slice

---

## Lab 4: Maps & Structs

### File: `models/order.go` - Lines 22-27

**Order Struct:**
```go
type Order struct {
	OrderID  int
	Customer string
	Amount   float64
	Jobs     []Job
}
```

### File: `models/user.go` - Lines 6-11

**User Struct:**
```go
type User struct {
	ID           int
	Username     string
	PasswordHash string
	Role         string
}
```

### File: `scheduler/job.go` - Lines 32-43

**Job Struct with Pointers:**
```go
type Job struct {
	ID          string
	OrderID     string
	Type        JobType
	Priority    Priority
	Status      JobStatus
	CreatedAt   time.Time
	StartedAt   *time.Time        // <-- POINTER FIELD
	CompletedAt *time.Time        // <-- POINTER FIELD
	WorkerID    int
	Attempts    int
	Error       error
}
```

### File: `scheduler/job.go` - Lines 1-29 (Type Definitions/Enums)

**Custom Types (like Maps):**
```go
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
```

**What to highlight:**
- Type aliasing (Priority, JobStatus as custom types)
- Maps via const blocks for job types
- Struct definitions combining different data types

---

## Lab 5: Functions & Error Handling

### File: `models/errors.go` - Complete file (Lines 1-8)

**Copy the entire file:**
```go
package models

import "strings"

// IsUniqueConstraintError checks if an error is a unique constraint violation (SQLite)
func IsUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}
```

**What to highlight:**
- Line 6: Function with error parameter
- Lines 7-8: Error checking pattern: `if err == nil`
- Returns bool (true/false)

### File: `models/db.go` - Lines 9-19

**Copy this function:**
```go
// InitDB initializes the SQLite database and returns the connection
func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
```

**What to highlight:**
- Line 10: Multiple return values: `(*sql.DB, error)`
- Lines 12-14: Error handling with `if err != nil`
- Line 16-18: Nested error handling
- Line 19: Successful return with db connection and nil error

---

## Lab 6: Interfaces & Methods (Receiver Functions)

### File: `scheduler/job.go` - Lines 45-51

**String() method (receiver function on custom types):**
```go
func (p Priority) String() string {
	return []string{"Low", "Medium", "High", "Critical"}[p]
}

func (s JobStatus) String() string {
	return []string{"Pending", "Running", "Completed", "Failed"}[s]
}
```

**What to highlight:**
- `func (p Priority) String()` - Receiver function syntax (p is receiver)
- Method attached to custom type Priority
- Returns string representation

### File: `scheduler/job.go` - Lines 53-80

**Execute method (receiver function on Job struct):**
```go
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
```

**What to highlight:**
- Line 54: `func (j *Job) Execute()` - Pointer receiver (j is receiver)
- Lines 55-57: Modifying struct fields through receiver pointer
- Lines 63-73: Switch statement (control flow + method logic)
- Returns error

---

## Lab 7: Pointers & References

### File: `scheduler/worker.go` - Lines 1-37

**Worker & WorkerPool Structs with Pointers:**
```go
package scheduler

import (
	"fmt"
	"sync"
	// "time"
)

type Worker struct {
	ID            int
	IsBusy        bool
	CurrentJob    *Job            // <-- POINTER TO JOB
	JobsCompleted int
	JobsFailed    int
	Mutex         sync.Mutex      
}

type WorkerPool struct {
	Workers       []*Worker       // <-- SLICE OF POINTERS
	JobQueue      chan *Job       // <-- CHANNEL OF POINTERS
	ResultChannel chan *Job       // <-- CHANNEL OF POINTERS
	quit          chan bool
	wg            sync.WaitGroup
}

func NewWorkerPool(numWorkers int) *WorkerPool {
	workers := make([]*Worker, numWorkers)
	for i := 0; i < numWorkers; i++ {
		workers[i] = &Worker{
			ID:            i + 1,
			IsBusy:        false,
			CurrentJob:    nil,
			JobsCompleted: 0,
			JobsFailed:    0,
		}
	}

	return &WorkerPool{
		Workers:       workers,
		JobQueue:      make(chan *Job, 1000),
		ResultChannel: make(chan *Job, 1000),
		quit:          make(chan bool),
	}
}
```

**What to highlight:**
- Line 12: `*Job` - Pointer to struct
- Line 19: `[]*Worker` - Slice of pointers
- Lines 20-21: `chan *Job` - Channel of pointers
- Lines 29-31: Creating pointers with `&Worker{}`
- Line 41: `return &WorkerPool{}` - Returning pointer to struct

### File: `scheduler/worker.go` - Lines 59-108

**Using Pointers in Functions (runWorker):**
```go
func (wp *WorkerPool) runWorker(worker *Worker) {
	defer wp.wg.Done()

	fmt.Printf("[Worker %d] Started\n", worker.ID)

	for {
		select {
		case job := <-wp.JobQueue:
			worker.Mutex.Lock()
			worker.IsBusy = true
			worker.CurrentJob = job        // Modifying through pointer
			worker.Mutex.Unlock()

			fmt.Printf("[Worker %d] 📦 Processing: %s (Order: %s)\n",
				worker.ID, job.Type, job.OrderID)

			// Execute job
			err := job.Execute(worker.ID)

			worker.Mutex.Lock()
			if err != nil {
				worker.JobsFailed++
				fmt.Printf("[Worker %d] ❌ Failed: %s - %v\n",
					worker.ID, job.Type, err)
			} else {
				worker.JobsCompleted++
				fmt.Printf("[Worker %d] ✅ Completed: %s\n",
					worker.ID, job.Type)
			}
			worker.IsBusy = false
			worker.CurrentJob = nil
			worker.Mutex.Unlock()

			// Send result
			wp.ResultChannel <- job

		case <-wp.quit:
			fmt.Printf("[Worker %d] Stopping\n", worker.ID)
			return
		}
	}
}
```

**What to highlight:**
- Line 59: `worker *Worker` - Pointer parameter
- Lines 68-70: Modifying struct fields through pointer
- Lines 82-87: Conditional logic on pointer field
- Mutex.Lock() and Unlock() for thread-safe access

---

## Lab 8: JSON Marshal/Unmarshal

### File: `handlers/handlers.go` - Lines 46-80

**Handler Function Creating JSON Response Maps:**
```go
func DashboardHandler(c *gin.Context) {
	stats := scheduler.GlobalScheduler.GetJobStats()
	workerStats := scheduler.GlobalScheduler.WorkerPool.GetStats()
	jobs := scheduler.GlobalScheduler.GetAllJobs()

	// Get recent 10 jobs
	recentJobs := []map[string]interface{}{}
	count := 0
	for i := len(jobs) - 1; i >= 0 && count < 10; i-- {
		job := jobs[i]
		recentJobs = append(recentJobs, map[string]interface{}{
			"ID":            job.ID,
			"Type":          string(job.Type),
			"OrderID":       job.OrderID,
			"Priority":      job.Priority.String(),
			"PriorityClass": getPriorityClass(job.Priority),
			"Status":        getStatusEmoji(job.Status),
			"StatusClass":   getStatusClass(job.Status),
			"CreatedAt":     job.CreatedAt.Format("15:04:05"),
		})
		count++
	}

	// Get worker info
	workers := []map[string]interface{}{}
	for _, worker := range scheduler.GlobalScheduler.WorkerPool.Workers {
		worker.Mutex.Lock()
		currentJob := ""
		if worker.CurrentJob != nil {
			currentJob = fmt.Sprintf("%s - %s", worker.CurrentJob.Type, worker.CurrentJob.OrderID)
		}
		workers = append(workers, map[string]interface{}{
			"ID":            worker.ID,
			"IsBusy":        worker.IsBusy,
```

**What to highlight:**
- Creating maps with key-value pairs (implicit JSON structure)
- Type conversion: `string(job.Type)` from JobType to string
- `map[string]interface{}` for flexible JSON responses
- Using json-like structure for web responses

---

## Lab 9: Concurrency (MAIN EXAMPLE)

### File: `scheduler/worker.go` - Complete WorkerPool with Concurrency

**Part 1: Structs (Lines 9-25)**
```go
type Worker struct {
	ID            int
	IsBusy        bool
	CurrentJob    *Job
	JobsCompleted int
	JobsFailed    int
	Mutex         sync.Mutex
}

type WorkerPool struct {
	Workers       []*Worker
	JobQueue      chan *Job
	ResultChannel chan *Job
	quit          chan bool
	wg            sync.WaitGroup
}
```

**Part 2: Constructor (Lines 27-47)**
```go
func NewWorkerPool(numWorkers int) *WorkerPool {
	workers := make([]*Worker, numWorkers)
	for i := 0; i < numWorkers; i++ {
		workers[i] = &Worker{
			ID:            i + 1,
			IsBusy:        false,
			CurrentJob:    nil,
			JobsCompleted: 0,
			JobsFailed:    0,
		}
	}

	return &WorkerPool{
		Workers:       workers,
		JobQueue:      make(chan *Job, 1000),
		ResultChannel: make(chan *Job, 1000),
		quit:          make(chan bool),
	}
}
```

**Part 3: Start (Lines 49-57)**
```go
func (wp *WorkerPool) Start() {
	fmt.Println("🚀 Starting worker pool...")

	for _, worker := range wp.Workers {
		wp.wg.Add(1)
		go wp.runWorker(worker)    // <-- GOROUTINE
	}

	// Result collector
	go wp.collectResults()         // <-- ANOTHER GOROUTINE

	fmt.Printf("✅ %d workers started\n", len(wp.Workers))
}
```

**Part 4: Worker Goroutine (Lines 59-108)**
```go
func (wp *WorkerPool) runWorker(worker *Worker) {
	defer wp.wg.Done()

	fmt.Printf("[Worker %d] Started\n", worker.ID)

	for {
		select {                           // <-- SELECT STATEMENT
		case job := <-wp.JobQueue:         // <-- RECEIVE FROM CHANNEL
			worker.Mutex.Lock()            // <-- MUTEX LOCK
			worker.IsBusy = true
			worker.CurrentJob = job
			worker.Mutex.Unlock()

			fmt.Printf("[Worker %d] 📦 Processing: %s (Order: %s)\n",
				worker.ID, job.Type, job.OrderID)

			// Execute job
			err := job.Execute(worker.ID)

			worker.Mutex.Lock()            // <-- MUTEX LOCK AGAIN
			if err != nil {
				worker.JobsFailed++
				fmt.Printf("[Worker %d] ❌ Failed: %s - %v\n",
					worker.ID, job.Type, err)
			} else {
				worker.JobsCompleted++
				fmt.Printf("[Worker %d] ✅ Completed: %s\n",
					worker.ID, job.Type)
			}
			worker.IsBusy = false
			worker.CurrentJob = nil
			worker.Mutex.Unlock()

			wp.ResultChannel <- job        // <-- SEND TO CHANNEL

		case <-wp.quit:                    // <-- RECEIVE QUIT SIGNAL
			fmt.Printf("[Worker %d] Stopping\n", worker.ID)
			return
		}
	}
}
```

**Part 5: CollectResults Goroutine (Lines 110-115)**
```go
func (wp *WorkerPool) collectResults() {
	for job := range wp.ResultChannel {
		// Results are collected here
		// You can add logging, database updates, etc.
		_ = job
	}
}
```

**What to highlight:**
- **Goroutines:** `go wp.runWorker()`, `go wp.collectResults()` (Lines 52, 54)
- **Channels:** `wp.JobQueue`, `wp.ResultChannel`, `wp.quit` (Lines 20-22)
- **WaitGroup:** `wp.wg.Add()` (Line 50), `defer wp.wg.Done()` (Line 60)
- **Mutex:** `worker.Mutex.Lock()`, `worker.Mutex.Unlock()` (Lines 68-70)
- **Select:** `select { case ... }` (Line 65)
- **Channel Operations:** 
  - Receive: `job := <-wp.JobQueue` (Line 66)
  - Send: `wp.ResultChannel <- job` (Line 92)

---

## Lab 10: Packages & File Organization

### File: `go.mod` - Complete

```
module go-project

go 1.25.5

require (
	github.com/gin-gonic/gin v1.11.0
	golang.org/x/crypto v0.43.0
	modernc.org/sqlite v1.46.1
)
```

### Directory Structure

**Show this organization:**
```
go-project/
│
├── go.mod                                    (Module file)
├── go.sum                                    (Dependency checksums)
├── main.go                                   (package main - entry point)
│
├── models/                                   (package models)
│   ├── order.go         (Order, Job structs)
│   ├── user.go          (User struct)
│   ├── db.go            (InitDB function)
│   ├── errors.go        (Error checking functions)
│   └── user_test.go     (Tests)
│
├── handlers/                                 (package handlers)
│   ├── handlers.go      (API handlers - DashboardHandler, etc)
│   ├── auth.go          (Auth handlers)
│   ├── auth_test.go     (Tests)
│   └── concurrency_test_endpoints.go
│
├── scheduler/                                (package scheduler)
│   ├── scheduler.go     (Main scheduler functions)
│   ├── worker.go        (Worker pool implementation) ⭐ CONCURRENCY HERE
│   ├── job.go           (Job structs, types, Execute method)
│   ├── worker.go        (Worker pool with goroutines)
│   ├── error_handling.go
│   └── scheduler_test.go (Tests)
│
├── static/                                   (Resources - served as-is)
│   ├── script.js        (JavaScript)
│   └── style.css        (CSS)
│
└── templates/                                (HTML templates - Gin rendering)
    ├── dashboard.html   (Main dashboard)
    ├── login.html       (Login page)
    ├── register.html    (Registration page)
    ├── layout.html      (Layout template)
    ├── orders.html
    └── submit.html
```

### File: `main.go` - Lines 1-10

**Imports showing packages:**
```go
package main

import (
	"context"
	"go-project/handlers"      // Import custom package
	"go-project/models"        // Import custom package
	"go-project/scheduler"     // Import custom package
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin" // Import external package
)
```

**What to highlight:**
- Package organization: `package main`, `package models`, `package handlers`, `package scheduler`
- Import syntax: `import "go-project/handlers"`
- External packages: `"github.com/gin-gonic/gin"`
- Exported functions (capital letters): DashboardHandler, InitDB, etc.

---

## Summary of Line-by-Line Locations

| Lab | File | Start Line | End Line | Concept |
|-----|------|-----------|----------|---------|
| 1 | models/order.go | 1 | 27 | Types & variables |
| 1 | models/user.go | 1 | 11 | User struct types |
| 2 | main.go | 18 | 54 | Control flow, if-else |
| 3 | models/order.go | 26 | 26 | Slice declaration |
| 4 | scheduler/job.go | 1 | 43 | Type definitions, maps |
| 5 | models/errors.go | 1 | 8 | Error handling |
| 5 | models/db.go | 9 | 19 | Functions, returns |
| 6 | scheduler/job.go | 45 | 80 | Receiver functions |
| 7 | scheduler/worker.go | 9 | 47 | Pointers & references |
| 8 | handlers/handlers.go | 46 | 80 | JSON maps |
| 9 | scheduler/worker.go | 9 | 115 | **CONCURRENCY** ⭐ |
| 10 | go.mod + all | — | — | Package organization |
