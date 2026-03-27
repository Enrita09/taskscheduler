package scheduler

import (
	"fmt"
	"sync"
)

type Scheduler struct {
	WorkerPool *WorkerPool
	AllJobs    map[string]*Job
	mutex      sync.RWMutex
}

var GlobalScheduler *Scheduler

func InitScheduler(numWorkers int) {
	GlobalScheduler = &Scheduler{
		WorkerPool: NewWorkerPool(numWorkers),
		AllJobs:    make(map[string]*Job),
	}

	GlobalScheduler.WorkerPool.Start()
	fmt.Println("✅ Scheduler initialized")
}

func (s *Scheduler) SubmitOrder(orderID string, priority Priority) {
	fmt.Printf("\n📦 New Order: %s (Priority: %s)\n", orderID, priority)

	// Create jobs for this order
	jobs := CreateJobsForOrder(orderID, priority)

	// Store and submit jobs
	s.mutex.Lock()
	for _, job := range jobs {
		s.AllJobs[job.ID] = job
		fmt.Printf("   ➕ Created: %s\n", job.Type)
	}
	s.mutex.Unlock()

	// Submit to worker pool based on priority
	for _, job := range jobs {
		s.WorkerPool.Submit(job)
	}

	fmt.Printf("✅ Order %s: %d jobs queued\n\n", orderID, len(jobs))
}

func (s *Scheduler) GetAllJobs() []*Job {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	jobs := make([]*Job, 0, len(s.AllJobs))
	for _, job := range s.AllJobs {
		jobs = append(jobs, job)
	}

	return jobs
}

func (s *Scheduler) GetJobStats() map[string]int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := map[string]int{
		"total":      0,
		"pending":    0,
		"running":    0,
		"completed":  0,
		"failed":     0,
	}

	for _, job := range s.AllJobs {
		stats["total"]++
		switch job.Status {
		case Pending:
			stats["pending"]++
		case Running:
			stats["running"]++
		case Completed:
			stats["completed"]++
		case Failed:
			stats["failed"]++
		}
	}

	return stats
}

func (s *Scheduler) ClearAllJobs() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.AllJobs = make(map[string]*Job)
	fmt.Println("🗑️  All jobs cleared")
}