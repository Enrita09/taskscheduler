package scheduler

import (
	"fmt"
	"strings"
)

// ============ CALL BY VALUE DEMO ============

// IncreaseCompletedJobsByValue - Receives copy of Worker (CALL BY VALUE)
// Changes to worker.JobsCompleted are NOT reflected in original
func IncreaseCompletedJobsByValue(worker Worker) int {
	worker.JobsCompleted += 10
	fmt.Printf("  [By Value] Inside function: JobsCompleted = %d\n", worker.JobsCompleted)
	return worker.JobsCompleted
}

// ============ CALL BY POINTER DEMO ============

// IncreaseCompletedJobsByPointer - Receives pointer to Worker (CALL BY POINTER)
// Changes to worker.JobsCompleted ARE reflected in original
func IncreaseCompletedJobsByPointer(worker *Worker) int {
	worker.Mutex.Lock()
	defer worker.Mutex.Unlock()

	worker.JobsCompleted += 10
	fmt.Printf("  [By Pointer] Inside function: JobsCompleted = %d\n", worker.JobsCompleted)
	return worker.JobsCompleted
}

// UpdateJobStatus - Demonstrates pointer requirement for modifications
func UpdateJobStatus(job *Job, newStatus JobStatus) {
	if job == nil {
		fmt.Println("❌ Job is nil")
		return
	}

	fmt.Printf("  Before: Status = %s\n", job.Status.String())
	job.Status = newStatus
	fmt.Printf("  After: Status = %s\n", job.Status.String())
}

// ReadJobInfo - Can use pointer even if not modifying (best practice)
func ReadJobInfo(job *Job) {
	if job == nil {
		fmt.Println("❌ Job is nil")
		return
	}

	fmt.Printf("  Job ID: %s\n", job.ID)
	fmt.Printf("  Order ID: %s\n", job.OrderID)
	fmt.Printf("  Type: %s\n", string(job.Type))
	fmt.Printf("  Priority: %s\n", job.Priority.String())
}

// DemoPointerVsValue - Comprehensive demonstration
func DemoPointerVsValue() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("POINTERS VS VALUES DEMONSTRATION")
	fmt.Println(strings.Repeat("=", 60))

	// ========== TEST 1: SIMPLE VALUE TYPE ==========
	fmt.Println("\n--- TEST 1: Pass by Value (int) ---")
	count := 5
	fmt.Printf("Original count: %d\n", count)

	modifyCount := func(c int) {
		c += 10
		fmt.Printf("  Modified copy: %d\n", c)
	}
	modifyCount(count)
	fmt.Printf("After function: %d (✅ UNCHANGED)\n", count)

	// ========== TEST 2: POINTER TO VALUE ==========
	fmt.Println("\n--- TEST 2: Pass by Pointer (int) ---")
	count = 5
	fmt.Printf("Original count: %d\n", count)

	modifyCountPtr := func(c *int) {
		*c += 10
		fmt.Printf("  Modified via pointer: %d\n", *c)
	}
	modifyCountPtr(&count)
	fmt.Printf("After function: %d (❌ CHANGED)\n", count)

	// ========== TEST 3: WORKER BY VALUE ==========
	fmt.Println("\n--- TEST 3: Pass Worker by Value ---")
	worker1 := Worker{
		ID:            1,
		JobsCompleted: 5,
	}
	fmt.Printf("Original Worker.JobsCompleted: %d\n", worker1.JobsCompleted)
	IncreaseCompletedJobsByValue(worker1)
	fmt.Printf("After function: %d (✅ UNCHANGED - copy was modified)\n", worker1.JobsCompleted)

	// ========== TEST 4: WORKER BY POINTER ==========
	fmt.Println("\n--- TEST 4: Pass Worker by Pointer ---")
	worker2 := Worker{
		ID:            2,
		JobsCompleted: 5,
	}
	fmt.Printf("Original Worker.JobsCompleted: %d\n", worker2.JobsCompleted)
	IncreaseCompletedJobsByPointer(&worker2)
	fmt.Printf("After function: %d (❌ CHANGED - original was modified)\n", worker2.JobsCompleted)

	// ========== TEST 5: JOB STATUS UPDATE ==========
	fmt.Println("\n--- TEST 5: Update Job Status via Pointer ---")
	job := &Job{
		ID:       "JOB-001",
		OrderID:  "ORD-001",
		Type:     PaymentProcessing,
		Priority: High,
		Status:   Pending,
	}
	fmt.Println("Updating job status...")
	UpdateJobStatus(job, Running)
	fmt.Printf("Job status is now: %s\n", job.Status.String())

	// ========== TEST 6: READING JOB INFO ==========
	fmt.Println("\n--- TEST 6: Read Job Info via Pointer ---")
	fmt.Println("Job Information:")
	ReadJobInfo(job)

	// ========== TEST 7: EFFICIENCY DEMONSTRATION ==========
	fmt.Println("\n--- TEST 7: Memory Efficiency ---")

	// Large struct
	type LargeJob struct {
		data [1000]int
	}

	largeJob := LargeJob{}
	fmt.Printf("Size of LargeJob: %d bytes\n", sizeof(largeJob))
	fmt.Printf("Size of *LargeJob: %d bytes\n", sizeof(&largeJob))
	fmt.Println("\n💡 Tip: For large structs, pass pointers to avoid copying!")

	// ========== TEST 8: POINTER TO POINTER ==========
	fmt.Println("\n--- TEST 8: Pointer to Pointer ---")
	workerPtr := &worker1
	fmt.Printf("Worker ID (direct): %d\n", worker1.ID)
	fmt.Printf("Worker ID (via ptr): %d\n", workerPtr.ID)
	fmt.Printf("Worker ID (via ptr-ptr): %d\n", (*workerPtr).ID)
}

// Memory size calculator (simplified)
func sizeof(v interface{}) int {
	switch v.(type) {
	case int:
		return 8
	case *int:
		return 8 // Pointer size on 64-bit
	case Worker:
		return 136 // Approximate
	case *Worker:
		return 8
	default:
		return 0
	}
}

// ============ REAL-WORLD EXAMPLE ============

// ProcessOrder - Real-world example showing pointer necessity
func ProcessOrder(workerPtr *Worker, jobPtr *Job) {
	if workerPtr == nil || jobPtr == nil {
		fmt.Println("❌ Invalid worker or job")
		return
	}

	fmt.Printf("\n🔄 Processing job %s with worker %d\n", jobPtr.ID, workerPtr.ID)

	// Must use pointer to modify worker state
	workerPtr.Mutex.Lock()
	workerPtr.IsBusy = true
	workerPtr.CurrentJob = jobPtr
	workerPtr.Mutex.Unlock()

	// Must use pointer to execute job (modifies job state)
	jobPtr.Execute(workerPtr.ID)

	// Update worker stats
	workerPtr.Mutex.Lock()
	if jobPtr.Status == Completed {
		workerPtr.JobsCompleted++
		fmt.Printf("✅ Worker %d completed %d jobs\n", workerPtr.ID, workerPtr.JobsCompleted)
	} else {
		workerPtr.JobsFailed++
		fmt.Printf("❌ Worker %d failed %d jobs\n", workerPtr.ID, workerPtr.JobsFailed)
	}
	workerPtr.IsBusy = false
	workerPtr.CurrentJob = nil
	workerPtr.Mutex.Unlock()
}

// RunPointerDemos - Run all pointer demonstrations
func RunPointerDemos() {
	DemoPointerVsValue()

	// Real-world example
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("REAL-WORLD EXAMPLE: Processing with Pointers")
	fmt.Println(strings.Repeat("=", 60))

	worker := &Worker{ID: 1, JobsCompleted: 0}
	job := &Job{
		ID:       "JOB-001",
		OrderID:  "ORD-001",
		Type:     PaymentProcessing,
		Priority: High,
		Status:   Pending,
	}

	ProcessOrder(worker, job)
}
