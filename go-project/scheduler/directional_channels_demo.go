package scheduler

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ============ DIRECTIONAL CHANNELS DEMO ============

// ReceiverOnly demonstrates a receive-only channel (directional)
func DemoReceiverOnlyChannel() {
	fmt.Println("\n=== DIRECTIONAL CHANNELS: RECEIVE-ONLY ===")

	// Create a bidirectional channel
	jobs := make(chan *Job, 3)

	// Function that accepts receive-only channel
	ProcessJobsReceiveOnly := func(jobsChan <-chan *Job) {
		fmt.Println("🔹 Receiver goroutine started")
		for job := range jobsChan {
			fmt.Printf("  ✅ Received and processed: %s\n", job.ID)
			time.Sleep(100 * time.Millisecond)
		}
		fmt.Println("🔹 Receiver goroutine finished")
	}

	// Producer sends jobs
	go func() {
		for i := 1; i <= 3; i++ {
			job := &Job{
				ID:       fmt.Sprintf("JOB-%d", i),
				OrderID:  fmt.Sprintf("ORD-%d", i),
				Type:     PaymentProcessing,
				Priority: High,
				Status:   Pending,
			}
			fmt.Printf("📤 Sent: %s\n", job.ID)
			jobs <- job
			time.Sleep(50 * time.Millisecond)
		}
		close(jobs)
		fmt.Println("📤 Producer finished")
	}()

	// Consumer receives jobs
	ProcessJobsReceiveOnly(jobs)
}

// SenderOnly demonstrates a send-only channel (directional)
func DemoSenderOnlyChannel() {
	fmt.Println("\n=== DIRECTIONAL CHANNELS: SEND-ONLY ===")

	results := make(chan string, 3)

	// Function that accepts send-only channel
	ProduceResults := func(resultsChan chan<- string) {
		fmt.Println("🔹 Producer goroutine started")
		for i := 1; i <= 3; i++ {
			result := fmt.Sprintf("Result-%d", i)
			fmt.Printf("  📤 Sending: %s\n", result)
			resultsChan <- result
			time.Sleep(50 * time.Millisecond)
		}
		close(resultsChan)
		fmt.Println("🔹 Producer finished")
	}

	// Consumer receives results
	go ProduceResults(results)

	fmt.Println("📥 Consumer receiving...")
	for result := range results {
		fmt.Printf("  ✅ Received: %s\n", result)
	}
	fmt.Println("📥 Consumer finished")
}

// ============ ATOMIC OPERATIONS DEMO ============

// AtomicCounter demonstrates safe atomic operations
type AtomicCounter struct {
	value int32
}

func (ac *AtomicCounter) Increment() int32 {
	return atomic.AddInt32(&ac.value, 1)
}

func (ac *AtomicCounter) Decrement() int32 {
	return atomic.AddInt32(&ac.value, -1)
}

func (ac *AtomicCounter) Get() int32 {
	return atomic.LoadInt32(&ac.value)
}

func (ac *AtomicCounter) Set(value int32) {
	atomic.StoreInt32(&ac.value, value)
}

// DemoAtomicOperations demonstrates safe atomic increments/decrements
func DemoAtomicOperations() {
	fmt.Println("\n=== ATOMIC OPERATIONS DEMO ===")

	counter := &AtomicCounter{}
	wg := sync.WaitGroup{}

	fmt.Println("Starting 10 concurrent goroutines to increment counter...")

	// Spawn 10 goroutines that increment the counter
	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				newVal := counter.Increment()
				fmt.Printf("  [G%d] Incremented → Counter: %d\n", id, newVal)
				time.Sleep(10 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	fmt.Printf("\n✅ Final Counter Value: %d (Expected: 50)\n", counter.Get())
}

// AtomicJobProcessor demonstrates atomic counters for job processing
type AtomicJobProcessor struct {
	jobsProcessed int32
	jobsFailed    int32
	pendingJobs   int32
}

func (ajp *AtomicJobProcessor) StartJob() {
	atomic.AddInt32(&ajp.pendingJobs, 1)
}

func (ajp *AtomicJobProcessor) CompleteJob() {
	atomic.AddInt32(&ajp.jobsProcessed, 1)
	atomic.AddInt32(&ajp.pendingJobs, -1)
}

func (ajp *AtomicJobProcessor) FailJob() {
	atomic.AddInt32(&ajp.jobsFailed, 1)
	atomic.AddInt32(&ajp.pendingJobs, -1)
}

func (ajp *AtomicJobProcessor) GetStats() map[string]int32 {
	return map[string]int32{
		"processed": atomic.LoadInt32(&ajp.jobsProcessed),
		"failed":    atomic.LoadInt32(&ajp.jobsFailed),
		"pending":   atomic.LoadInt32(&ajp.pendingJobs),
	}
}

// DemoAtomicJobProcessing demonstrates atomic operations in job processing
func DemoAtomicJobProcessing() {
	fmt.Println("\n=== ATOMIC JOB PROCESSING DEMO ===")

	processor := &AtomicJobProcessor{}
	wg := sync.WaitGroup{}

	fmt.Println("Processing 20 jobs concurrently with atomic counters...")

	for i := 1; i <= 20; i++ {
		wg.Add(1)
		go func(jobID int) {
			defer wg.Done()

			processor.StartJob()
			fmt.Printf("  [Job %d] Started (Pending: %d)\n", jobID, atomic.LoadInt32(&processor.pendingJobs))

			time.Sleep(time.Duration(50+jobID*10) * time.Millisecond)

			if jobID%5 == 0 {
				processor.FailJob()
				fmt.Printf("  [Job %d] ❌ Failed\n", jobID)
			} else {
				processor.CompleteJob()
				fmt.Printf("  [Job %d] ✅ Completed\n", jobID)
			}
		}(i)
	}

	wg.Wait()

	stats := processor.GetStats()
	fmt.Printf("\n📊 Final Statistics:\n")
	fmt.Printf("  ✅ Completed: %d\n", stats["processed"])
	fmt.Printf("  ❌ Failed: %d\n", stats["failed"])
	fmt.Printf("  ⏳ Pending: %d\n", stats["pending"])
	fmt.Printf("  📈 Total: %d\n", stats["processed"]+stats["failed"])
}

// ============ DIRECTIONAL CHANNEL WITH ATOMIC OPERATIONS ============

// SafeJobQueue demonstrates directional channels with atomic counters
type SafeJobQueue struct {
	jobChan   chan *Job
	queueSize int32
	processed int32
}

func NewSafeJobQueue(capacity int) *SafeJobQueue {
	return &SafeJobQueue{
		jobChan: make(chan *Job, capacity),
	}
}

// EnqueueJob (send-only perspective)
func (sjq *SafeJobQueue) EnqueueJob(job *Job) {
	atomic.AddInt32(&sjq.queueSize, 1)
	sjq.jobChan <- job
	fmt.Printf("📤 Job %s enqueued (Queue size: %d)\n", job.ID, atomic.LoadInt32(&sjq.queueSize))
}

// DequeueJob (receive-only perspective)
func (sjq *SafeJobQueue) DequeueJob() *Job {
	job := <-sjq.jobChan
	atomic.AddInt32(&sjq.queueSize, -1)
	atomic.AddInt32(&sjq.processed, 1)
	fmt.Printf("📥 Job %s dequeued (Queue size: %d, Processed: %d)\n",
		job.ID, atomic.LoadInt32(&sjq.queueSize), atomic.LoadInt32(&sjq.processed))
	return job
}

func (sjq *SafeJobQueue) GetQueueSize() int32 {
	return atomic.LoadInt32(&sjq.queueSize)
}

func (sjq *SafeJobQueue) GetProcessedCount() int32 {
	return atomic.LoadInt32(&sjq.processed)
}

// DemoCombinedDirectionalAndAtomic demonstrates combined usage
func DemoCombinedDirectionalAndAtomic() {
	fmt.Println("\n=== DIRECTIONAL CHANNELS + ATOMIC OPERATIONS ===")

	queue := NewSafeJobQueue(10)
	wg := sync.WaitGroup{}

	// Producer: sends 5 jobs
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("🔹 Producer started")
		for i := 1; i <= 5; i++ {
			job := &Job{
				ID:       fmt.Sprintf("JOB-%d", i),
				OrderID:  fmt.Sprintf("ORD-%d", i),
				Type:     PaymentProcessing,
				Priority: High,
			}
			queue.EnqueueJob(job)
			time.Sleep(100 * time.Millisecond)
		}
		fmt.Println("🔹 Producer finished")
	}()

	// Consumer: processes jobs
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("🔹 Consumer started")
		for i := 0; i < 5; i++ {
			_ = queue.DequeueJob()
			time.Sleep(150 * time.Millisecond)
		}
		fmt.Println("🔹 Consumer finished")
	}()

	wg.Wait()
	fmt.Printf("\n📊 Final Queue Stats:\n")
	fmt.Printf("  Queue Size: %d\n", queue.GetQueueSize())
	fmt.Printf("  Processed: %d\n", queue.GetProcessedCount())
}

// RunConcurrencyDemos executes all concurrency demonstrations
func RunConcurrencyDemos() {
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("CONCURRENCY CONCEPTS DEMONSTRATION")
	fmt.Println(strings.Repeat("=", 70))

	DemoReceiverOnlyChannel()
	DemoSenderOnlyChannel()
	DemoAtomicOperations()
	DemoAtomicJobProcessing()
	DemoCombinedDirectionalAndAtomic()

	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("✅ ALL CONCURRENCY DEMOS COMPLETED")
	fmt.Println(strings.Repeat("=", 70))
}
