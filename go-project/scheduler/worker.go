package scheduler

import (
	"fmt"
	"sync"
	// "time"
)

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

func (wp *WorkerPool) Start() {
	fmt.Println("🚀 Starting worker pool...")

	for _, worker := range wp.Workers {
		wp.wg.Add(1)
		go wp.runWorker(worker)
	}

	// Result collector
	go wp.collectResults()

	fmt.Printf("✅ %d workers started\n", len(wp.Workers))
}

func (wp *WorkerPool) runWorker(worker *Worker) {
	defer wp.wg.Done()

	fmt.Printf("[Worker %d] Started\n", worker.ID)

	for {
		select {
		case job := <-wp.JobQueue:
			worker.Mutex.Lock()
			worker.IsBusy = true
			worker.CurrentJob = job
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

func (wp *WorkerPool) collectResults() {
	for job := range wp.ResultChannel {
		// Results are collected here
		// You can add logging, database updates, etc.
		_ = job
	}
}

func (wp *WorkerPool) Submit(job *Job) {
	wp.JobQueue <- job
}

func (wp *WorkerPool) Stop() {
	close(wp.quit)
	close(wp.JobQueue)
	wp.wg.Wait()
	close(wp.ResultChannel)
}

func (wp *WorkerPool) GetStats() map[string]interface{} {
	activeWorkers := 0
	totalCompleted := 0
	totalFailed := 0

	for _, worker := range wp.Workers {
		worker.Mutex.Lock()
		if worker.IsBusy {
			activeWorkers++
		}
		totalCompleted += worker.JobsCompleted
		totalFailed += worker.JobsFailed
		worker.Mutex.Unlock()
	}

	return map[string]interface{}{
		"total_workers":   len(wp.Workers),
		"active_workers":  activeWorkers,
		"idle_workers":    len(wp.Workers) - activeWorkers,
		"jobs_completed":  totalCompleted,
		"jobs_failed":     totalFailed,
		"queue_size":      len(wp.JobQueue),
	}
}