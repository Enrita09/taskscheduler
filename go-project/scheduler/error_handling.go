package scheduler

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// ============ CUSTOM ERROR TYPES ============

// ErrorType categorizes different job failure scenarios
type ErrorType string

const (
	ErrorTypeNetwork      ErrorType = "NETWORK_ERROR"
	ErrorTypeTimeout      ErrorType = "TIMEOUT"
	ErrorTypeValidation   ErrorType = "VALIDATION_ERROR"
	ErrorTypeDatabase     ErrorType = "DATABASE_ERROR"
	ErrorTypeServer       ErrorType = "SERVER_ERROR"
	ErrorTypeRateLimit    ErrorType = "RATE_LIMIT"
	ErrorTypePermission   ErrorType = "PERMISSION_ERROR"
	ErrorTypeResourceLock ErrorType = "RESOURCE_LOCK"
)

// JobError represents a detailed error with retry information
type JobError struct {
	Type       ErrorType
	Message    string
	Details    string
	Timestamp  time.Time
	Retryable  bool
	StatusCode int
}

func (je *JobError) Error() string {
	return fmt.Sprintf("[%s] %s: %s", je.Type, je.Message, je.Details)
}

func NewJobError(errType ErrorType, message, details string, retryable bool, statusCode int) *JobError {
	return &JobError{
		Type:       errType,
		Message:    message,
		Details:    details,
		Timestamp:  time.Now(),
		Retryable:  retryable,
		StatusCode: statusCode,
	}
}

// ============ RETRY MECHANISM WITH EXPONENTIAL BACKOFF ============

// RetryConfig configures retry behavior
type RetryConfig struct {
	MaxAttempts       int           // Max number of attempts
	InitialBackoff    time.Duration // Initial wait time
	MaxBackoff        time.Duration // Maximum wait time
	BackoffMultiplier float64       // Exponential backoff multiplier
}

// DefaultRetryConfig returns sensible defaults
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:       3,
		InitialBackoff:    time.Second,
		MaxBackoff:        30 * time.Second,
		BackoffMultiplier: 2.0,
	}
}

// CalculateBackoff calculates wait time for nth attempt
func (rc *RetryConfig) CalculateBackoff(attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}

	backoff := time.Duration(float64(rc.InitialBackoff) * math.Pow(rc.BackoffMultiplier, float64(attempt-1)))

	if backoff > rc.MaxBackoff {
		backoff = rc.MaxBackoff
	}

	return backoff
}

// ============ ENHANCED JOB WITH ERROR TRACKING ============

// EnhancedJob extends Job with better error handling
type EnhancedJob struct {
	*Job
	ErrorHistory []*JobError  // Track all errors
	RetryConfig  RetryConfig  // Retry configuration
	LastError    *JobError    // Most recent error
	ErrorMutex   sync.RWMutex // Protect error fields
}

// NewEnhancedJob creates a job with error tracking
func NewEnhancedJob(job *Job) *EnhancedJob {
	return &EnhancedJob{
		Job:          job,
		ErrorHistory: make([]*JobError, 0),
		RetryConfig:  DefaultRetryConfig(),
		ErrorMutex:   sync.RWMutex{},
	}
}

// RecordError logs an error with thread safety
func (ej *EnhancedJob) RecordError(err *JobError) {
	ej.ErrorMutex.Lock()
	defer ej.ErrorMutex.Unlock()

	ej.ErrorHistory = append(ej.ErrorHistory, err)
	ej.LastError = err
	ej.Job.Error = err
}

// GetErrorHistory returns a copy of error history
func (ej *EnhancedJob) GetErrorHistory() []*JobError {
	ej.ErrorMutex.RLock()
	defer ej.ErrorMutex.RUnlock()

	errorCopy := make([]*JobError, len(ej.ErrorHistory))
	copy(errorCopy, ej.ErrorHistory)
	return errorCopy
}

// CanRetry checks if job should be retried
func (ej *EnhancedJob) CanRetry() bool {
	ej.ErrorMutex.RLock()
	defer ej.ErrorMutex.RUnlock()

	if ej.LastError == nil {
		return false
	}

	if !ej.LastError.Retryable {
		return false
	}

	return ej.Attempts < ej.RetryConfig.MaxAttempts
}

// GetNextRetryDelay calculates wait time for next retry
func (ej *EnhancedJob) GetNextRetryDelay() time.Duration {
	ej.ErrorMutex.RLock()
	defer ej.ErrorMutex.RUnlock()

	return ej.RetryConfig.CalculateBackoff(ej.Attempts)
}

// ============ ERROR LOGGER FOR PERSISTENCE ============

// ErrorLogger persists job errors
type ErrorLogger struct {
	logs  []*ErrorLogEntry
	mutex sync.RWMutex
}

// ErrorLogEntry represents a logged error
type ErrorLogEntry struct {
	JobID     string
	OrderID   string
	ErrorType ErrorType
	Message   string
	Details   string
	Timestamp time.Time
	Attempt   int
	Retried   bool
}

// GlobalErrorLogger singleton
var GlobalErrorLogger = &ErrorLogger{
	logs:  make([]*ErrorLogEntry, 0),
	mutex: sync.RWMutex{},
}

// LogError persists an error to log
func (el *ErrorLogger) LogError(jobID, orderID string, jobErr *JobError, attempt int, retried bool) {
	el.mutex.Lock()
	defer el.mutex.Unlock()

	entry := &ErrorLogEntry{
		JobID:     jobID,
		OrderID:   orderID,
		ErrorType: jobErr.Type,
		Message:   jobErr.Message,
		Details:   jobErr.Details,
		Timestamp: jobErr.Timestamp,
		Attempt:   attempt,
		Retried:   retried,
	}

	el.logs = append(el.logs, entry)

	if len(el.logs) > 10000 { // Keep last 10k errors
		el.logs = el.logs[len(el.logs)-10000:]
	}
}

// GetErrorLog retrieves logs for a job
func (el *ErrorLogger) GetErrorLog(jobID string) []*ErrorLogEntry {
	el.mutex.RLock()
	defer el.mutex.RUnlock()

	var result []*ErrorLogEntry
	for _, entry := range el.logs {
		if entry.JobID == jobID {
			result = append(result, entry)
		}
	}
	return result
}

// GetAllErrors retrieves all logged errors
func (el *ErrorLogger) GetAllErrors() []*ErrorLogEntry {
	el.mutex.RLock()
	defer el.mutex.RUnlock()

	result := make([]*ErrorLogEntry, len(el.logs))
	copy(result, el.logs)
	return result
}

// ============ SIMULATION FUNCTIONS FOR DIFFERENT ERROR TYPES ============

// SimulateJobWithError simulates a job execution that may fail
func SimulateJobWithError(job *Job) *JobError {
	failureRandom := float64(job.Priority) * 0.05 // Higher priority = higher failure rate

	if failureRandom > 0.3 {
		return nil // Success
	}

	errorTypes := []struct {
		errType   ErrorType
		message   string
		details   string
		retryable bool
		code      int
	}{
		{
			ErrorTypeNetwork,
			"Network connection failed",
			"Unable to connect to payment gateway",
			true,
			503,
		},
		{
			ErrorTypeTimeout,
			"Request timeout",
			"Operation exceeded 30 second timeout",
			true,
			408,
		},
		{
			ErrorTypeValidation,
			"Validation error",
			"Email address format is invalid",
			false,
			400,
		},
		{
			ErrorTypeDatabase,
			"Database error",
			"Deadlock detected in transaction",
			true,
			500,
		},
		{
			ErrorTypeRateLimit,
			"Rate limit exceeded",
			"Too many requests to external API",
			true,
			429,
		},
	}

	// Select random error type
	selected := errorTypes[len(errorTypes)%5]
	return NewJobError(
		selected.errType,
		selected.message,
		selected.details,
		selected.retryable,
		selected.code,
	)
}

// ============ DEMONSTRATION ============

// DemoErrorHandling demonstrates comprehensive error handling
func DemoErrorHandling() {
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("ADVANCED ERROR HANDLING DEMONSTRATION")
	fmt.Println(strings.Repeat("=", 70))

	// Test 1: Error types
	fmt.Println("\n--- TEST 1: Custom Error Types ---")
	testErrors := []*JobError{
		NewJobError(ErrorTypeNetwork, "Connection failed", "Timeout after 5s", true, 503),
		NewJobError(ErrorTypeValidation, "Invalid input", "Email format wrong", false, 400),
		NewJobError(ErrorTypeRateLimit, "Too many requests", "Retry after 60s", true, 429),
	}

	for _, err := range testErrors {
		fmt.Printf("  Type: %s | Retryable: %v | Code: %d\n", err.Type, err.Retryable, err.StatusCode)
		fmt.Printf("    └─ %s\n", err.Error())
	}

	// Test 2: Exponential backoff
	fmt.Println("\n--- TEST 2: Exponential Backoff Calculation ---")
	config := DefaultRetryConfig()
	fmt.Printf("  Config: Max=%d, Initial=%v, Multiplier=%.1f\n",
		config.MaxAttempts, config.InitialBackoff, config.BackoffMultiplier)

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		backoff := config.CalculateBackoff(attempt)
		fmt.Printf("  Attempt %d → Wait: %v\n", attempt, backoff)
	}

	// Test 3: Error history tracking
	fmt.Println("\n--- TEST 3: Error History Tracking ---")
	job := &Job{
		ID:       "JOB-ERROR-001",
		OrderID:  "ORD-001",
		Type:     PaymentProcessing,
		Priority: High,
		Status:   Pending,
	}

	ej := NewEnhancedJob(job)
	fmt.Printf("  Job: %s (Order: %s)\n", ej.ID, ej.OrderID)

	// Simulate errors
	err1 := NewJobError(ErrorTypeNetwork, "Connection timeout", "Gateway unreachable", true, 503)
	err2 := NewJobError(ErrorTypeRateLimit, "Rate limited", "Too many requests", true, 429)

	ej.RecordError(err1)
	ej.Attempts++
	fmt.Printf("  Error 1: %s (Retry: %v)\n", err1.Message, ej.CanRetry())

	ej.RecordError(err2)
	ej.Attempts++
	fmt.Printf("  Error 2: %s (Retry: %v)\n", err2.Message, ej.CanRetry())

	fmt.Printf("  Total errors: %d\n", len(ej.GetErrorHistory()))

	// Test 4: Error logging
	fmt.Println("\n--- TEST 4: Error Persistence Logging ---")
	for i := 1; i <= 3; i++ {
		err := NewJobError(ErrorTypeDatabase, "DB error", "Connection pool exhausted", true, 500)
		GlobalErrorLogger.LogError("JOB-001", "ORD-001", err, i, i > 1)
	}

	logs := GlobalErrorLogger.GetErrorLog("JOB-001")
	fmt.Printf("  Total logged errors for JOB-001: %d\n", len(logs))
	for i, log := range logs {
		fmt.Printf("  [%d] %s at %s (Attempt: %d)\n", i+1, log.ErrorType, log.Timestamp.Format("15:04:05"), log.Attempt)
	}

	fmt.Println("\n" + strings.Repeat("=", 70))
}
