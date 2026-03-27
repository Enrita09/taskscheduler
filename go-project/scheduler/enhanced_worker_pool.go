package scheduler

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// ============ ENHANCED WORKER WITH ERROR HANDLING ============

// EnhancedWorkerPool extends WorkerPool with error handling and retry logic
type EnhancedWorkerPool struct {
	*WorkerPool
	errorHandler *ErrorHandler
	retryQueue   chan *EnhancedJob
	retryWg      sync.WaitGroup
	stopRetry    chan bool
}

// ErrorHandler manages job errors and retries
type ErrorHandler struct {
	failedJobs       map[string]*EnhancedJob
	succeededCount   int32
	failedCountFinal int32
	mutex            sync.RWMutex
}

// NewErrorHandler creates a new error handler
func NewErrorHandler() *ErrorHandler {
	return &ErrorHandler{
		failedJobs: make(map[string]*EnhancedJob),
	}
}

// NewEnhancedWorkerPool creates an enhanced worker pool with error handling
func NewEnhancedWorkerPool(numWorkers int) *EnhancedWorkerPool {
	return &EnhancedWorkerPool{
		WorkerPool:   NewWorkerPool(numWorkers),
		errorHandler: NewErrorHandler(),
		retryQueue:   make(chan *EnhancedJob, 1000),
		stopRetry:    make(chan bool),
	}
}

// StartWithErrorHandling starts the pool with error handling
func (ewp *EnhancedWorkerPool) StartWithErrorHandling() {
	ewp.WorkerPool.Start()

	// Start retry handler
	ewp.retryWg.Add(1)
	go ewp.handleRetries()

	fmt.Println("✅ Enhanced worker pool started with error handling")
}

// RunJobWithErrorHandling executes a job with comprehensive error handling
func (ewp *EnhancedWorkerPool) RunJobWithErrorHandling(job *Job) {
	ej := NewEnhancedJob(job)

	// Try execution with retries
	for {
		fmt.Printf("[Job %s] Attempt %d started\n", job.ID, ej.Attempts+1)

		// Execute with timeout
		done := make(chan error, 1)
		go func() {
			done <- job.Execute(1) // Would be passed actual worker ID
		}()

		// Wait for completion or timeout
		select {
		case err := <-done:
			if err == nil {
				// Success
				job.Status = Completed
				fmt.Printf("[Job %s] ✅ Succeeded\n", job.ID)
				ewp.errorHandler.recordSuccess(ej)
				return
			}

			// Handle error
			ej.Attempts++
			jobErr := convertToJobError(err)
			ej.RecordError(jobErr)

			// Log the error
			GlobalErrorLogger.LogError(job.ID, job.OrderID, jobErr, ej.Attempts, false)

			fmt.Printf("[Job %s] ❌ Error (Attempt %d): %s\n", job.ID, ej.Attempts, jobErr.Message)

			// Check if should retry
			if ej.CanRetry() {
				delay := ej.GetNextRetryDelay()
				fmt.Printf("[Job %s] ⏳ Retrying in %v...\n", job.ID, delay)
				ewp.retryQueue <- ej
				return
			} else {
				// Final failure
				job.Status = Failed
				fmt.Printf("[Job %s] 💀 Final failure (max retries exceeded)\n", job.ID)
				ewp.errorHandler.recordFinalFailure(ej)
				return
			}

		case <-time.After(30 * time.Second):
			ej.Attempts++
			timeoutErr := NewJobError(
				ErrorTypeTimeout,
				"Job execution timeout",
				"Exceeded 30 second limit",
				true,
				408,
			)
			ej.RecordError(timeoutErr)
			GlobalErrorLogger.LogError(job.ID, job.OrderID, timeoutErr, ej.Attempts, false)

			fmt.Printf("[Job %s] ⏱️ Timeout (Attempt %d)\n", job.ID, ej.Attempts)

			if ej.CanRetry() {
				ewp.retryQueue <- ej
				return
			} else {
				job.Status = Failed
				ewp.errorHandler.recordFinalFailure(ej)
				return
			}
		}
	}
}

// handleRetries processes retry queue
func (ewp *EnhancedWorkerPool) handleRetries() {
	defer ewp.retryWg.Done()

	for {
		select {
		case job := <-ewp.retryQueue:
			delay := job.GetNextRetryDelay()
			time.Sleep(delay)

			fmt.Printf("[Job %s] 🔄 Retrying (Attempt %d)...\n", job.ID, job.Attempts)

			// Re-submit for execution
			ewp.RunJobWithErrorHandling(job.Job)

		case <-ewp.stopRetry:
			return
		}
	}
}

// recordSuccess marks a job as succeeded
func (eh *ErrorHandler) recordSuccess(ej *EnhancedJob) {
	eh.mutex.Lock()
	defer eh.mutex.Unlock()
	delete(eh.failedJobs, ej.ID)
}

// recordFinalFailure marks a job with final failure
func (eh *ErrorHandler) recordFinalFailure(ej *EnhancedJob) {
	eh.mutex.Lock()
	defer eh.mutex.Unlock()
	eh.failedJobs[ej.ID] = ej
}

// GetFailedJobs returns all permanently failed jobs
func (ewp *EnhancedWorkerPool) GetFailedJobs() []*EnhancedJob {
	ewp.errorHandler.mutex.RLock()
	defer ewp.errorHandler.mutex.RUnlock()

	failed := make([]*EnhancedJob, 0, len(ewp.errorHandler.failedJobs))
	for _, job := range ewp.errorHandler.failedJobs {
		failed = append(failed, job)
	}
	return failed
}

// GetErrorReport generates an error report
func (ewp *EnhancedWorkerPool) GetErrorReport() map[string]interface{} {
	ewp.errorHandler.mutex.RLock()
	defer ewp.errorHandler.mutex.RUnlock()

	totalErrors := 0
	errorsByType := make(map[ErrorType]int)

	logs := GlobalErrorLogger.GetAllErrors()
	for _, log := range logs {
		totalErrors++
		errorsByType[log.ErrorType]++
	}

	return map[string]interface{}{
		"total_errors":      totalErrors,
		"failed_jobs_count": len(ewp.errorHandler.failedJobs),
		"errors_by_type":    errorsByType,
		"error_logs":        len(logs),
	}
}

// StopWithErrorHandling gracefully stops the pool
func (ewp *EnhancedWorkerPool) StopWithErrorHandling() {
	close(ewp.stopRetry)
	ewp.retryWg.Wait()
	ewp.WorkerPool.Stop()
}

// ============ HELPER FUNCTIONS ============

// convertToJobError converts generic error to JobError
func convertToJobError(err error) *JobError {
	if err == nil {
		return nil
	}

	// In real implementation, parse error to determine type
	return NewJobError(
		ErrorTypeServer,
		"Job execution failed",
		err.Error(),
		true,
		500,
	)
}

// ============ DEMONSTRATION ============

// DemoWorkerPoolErrorHandling demonstrates enhanced worker pool
func DemoWorkerPoolErrorHandling() {
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("ENHANCED WORKER POOL WITH ERROR HANDLING")
	fmt.Println(strings.Repeat("=", 70))

	// Create enhanced pool
	pool := NewEnhancedWorkerPool(2)
	pool.StartWithErrorHandling()

	fmt.Println("\n Creating 5 test jobs with potential failures...")

	// Create test jobs
	jobs := []*Job{
		{
			ID:       "JOB-ERR-001",
			OrderID:  "ORD-001",
			Type:     PaymentProcessing,
			Priority: High,
			Status:   Pending,
		},
		{
			ID:       "JOB-ERR-002",
			OrderID:  "ORD-002",
			Type:     InventoryUpdate,
			Priority: Medium,
			Status:   Pending,
		},
		{
			ID:       "JOB-ERR-003",
			OrderID:  "ORD-003",
			Type:     EmailConfirmation,
			Priority: High,
			Status:   Pending,
		},
	}

	// Submit jobs with error handling
	for _, job := range jobs {
		fmt.Printf("\n📤 Submitting: %s\n", job.ID)
		pool.RunJobWithErrorHandling(job)
	}

	// Wait for all processing
	time.Sleep(5 * time.Second)

	// Generate report
	fmt.Println("\n📊 Error Report:")
	report := pool.GetErrorReport()
	for key, val := range report {
		fmt.Printf("  %s: %v\n", key, val)
	}

	failedJobs := pool.GetFailedJobs()
	if len(failedJobs) > 0 {
		fmt.Printf("\n❌ Failed Jobs (%d):\n", len(failedJobs))
		for _, ej := range failedJobs {
			fmt.Printf("  - %s: %v errors\n", ej.ID, len(ej.GetErrorHistory()))
		}
	}

	// Cleanup
	pool.StopWithErrorHandling()
	fmt.Println("\n✅ Enhanced worker pool stopped")
	fmt.Println(strings.Repeat("=", 70))
}
