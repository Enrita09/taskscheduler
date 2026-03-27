package scheduler

import (
	"sync"
	"sync/atomic"
	"testing"
)

// Table-driven test for Priority values
func TestPriority(t *testing.T) {
	tests := []struct {
		name     string
		priority Priority
		expected string
	}{
		{
			name:     "Low priority",
			priority: Low,
			expected: "Low",
		},
		{
			name:     "Medium priority",
			priority: Medium,
			expected: "Medium",
		},
		{
			name:     "High priority",
			priority: High,
			expected: "High",
		},
		{
			name:     "Critical priority",
			priority: Critical,
			expected: "Critical",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.priority.String()
			if result != tt.expected {
				t.Errorf("Priority.String() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// Table-driven test for JobStatus values
func TestJobStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   JobStatus
		expected string
	}{
		{
			name:     "Pending status",
			status:   Pending,
			expected: "Pending",
		},
		{
			name:     "Running status",
			status:   Running,
			expected: "Running",
		},
		{
			name:     "Completed status",
			status:   Completed,
			expected: "Completed",
		},
		{
			name:     "Failed status",
			status:   Failed,
			expected: "Failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.status.String()
			if result != tt.expected {
				t.Errorf("JobStatus.String() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// Test job creation and state transitions
func TestJobExecution(t *testing.T) {
	job := &Job{
		ID:       "JOB-001",
		OrderID:  "ORD-001",
		Type:     PaymentProcessing,
		Priority: High,
		Status:   Pending,
	}

	// Before execution
	if job.Status != Pending {
		t.Errorf("Initial status should be Pending, got %s", job.Status.String())
	}

	// Execute
	err := job.Execute(1)

	// After execution
	if err != nil {
		t.Errorf("Job execution failed: %v", err)
	}

	if job.Status != Completed {
		t.Errorf("Job status should be Completed, got %s", job.Status.String())
	}

	if job.StartedAt == nil {
		t.Error("StartedAt should not be nil")
	}

	if job.CompletedAt == nil {
		t.Error("CompletedAt should not be nil")
	}
}

// Test concurrency with multiple jobs
func TestConcurrentJobProcessing(t *testing.T) {
	// Use atomic for thread-safe counting
	var completedCount int32
	var failedCount int32

	// Simulate 10 concurrent jobs
	wg := sync.WaitGroup{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(jobNum int) {
			defer wg.Done()
			job := &Job{
				ID:       "JOB-" + string(rune(jobNum)),
				OrderID:  "ORD-001",
				Type:     PaymentProcessing,
				Priority: High,
				Status:   Pending,
			}

			err := job.Execute(jobNum)
			if err != nil {
				atomic.AddInt32(&failedCount, 1)
			} else {
				atomic.AddInt32(&completedCount, 1)
			}
		}(i)
	}

	wg.Wait()

	if atomic.LoadInt32(&completedCount) != 10 {
		t.Errorf("Expected 10 completed jobs, got %d", atomic.LoadInt32(&completedCount))
	}

	if atomic.LoadInt32(&failedCount) != 0 {
		t.Errorf("Expected 0 failed jobs, got %d", atomic.LoadInt32(&failedCount))
	}
}

// Test job types
func TestJobTypes(t *testing.T) {
	jobTypes := []JobType{
		PaymentProcessing,
		InventoryUpdate,
		EmailConfirmation,
		InvoiceGeneration,
		WarehouseNotify,
	}

	expectedTypes := 5
	if len(jobTypes) != expectedTypes {
		t.Errorf("Expected %d job types, got %d", expectedTypes, len(jobTypes))
	}

	for _, jt := range jobTypes {
		if jt == "" {
			t.Error("Job type should not be empty")
		}
	}
}

// Benchmark job execution
func BenchmarkJobExecution(b *testing.B) {
	job := &Job{
		ID:       "BENCH-001",
		OrderID:  "ORD-BENCH",
		Type:     PaymentProcessing,
		Priority: High,
		Status:   Pending,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		job.Status = Pending
		job.Execute(1)
	}
}

// Benchmark concurrent job execution
func BenchmarkConcurrentJobExecution(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wg := sync.WaitGroup{}
		for j := 0; j < 10; j++ {
			wg.Add(1)
			go func(jobNum int) {
				defer wg.Done()
				job := &Job{
					ID:       "BENCH-JOB",
					OrderID:  "ORD-BENCH",
					Type:     PaymentProcessing,
					Priority: High,
					Status:   Pending,
				}
				job.Execute(jobNum)
			}(j)
		}
		wg.Wait()
	}
}
