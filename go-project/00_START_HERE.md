# 📚 UNIT 4 & 5 MASTER LEARNING GUIDE

## 🎯 Quick Navigation

| Want to... | Read this | Time |
|------------|-----------| -----|
| **See it in action** | Run `go run . --demo` | 2 min |
| **Quick overview** | [QUICK_START.md](QUICK_START.md) | 5 min |
| **Understand concepts** | [CONCEPTS_EXPLAINED.md](CONCEPTS_EXPLAINED.md) | 30 min |
| **Visualize concepts** | [CONCEPTS_VISUAL.md](CONCEPTS_VISUAL.md) | 20 min |
| **Find in code** | Section below ("WHERE IS EACH CONCEPT") | 10 min |
| **Integrate into app** | [INTEGRATION_GUIDE.go](INTEGRATION_GUIDE.go) | 15 min |
| **Verify curriculum** | [UNIT_4_5_IMPLEMENTATION_MATRIX.md](UNIT_4_5_IMPLEMENTATION_MATRIX.md) | 25 min |
| **See all files** | [FILE_INVENTORY.md](FILE_INVENTORY.md) | 10 min |

---

## 📍 WHERE IS EACH CONCEPT?

### UNIT 4: ADVANCED FEATURES

#### 1️⃣ POINTERS (Store memory addresses)
**Files:**
- [scheduler/error_handling.go](scheduler/error_handling.go) - Line 24-37 (JobError struct & NewJobError function)
- [scheduler/enhanced_worker_pool.go](scheduler/enhanced_worker_pool.go) - Line 25-28 (EnhancedJob uses *JobError)
- [handlers/concurrency_demo.go](handlers/concurrency_demo.go) - Line 62-67 (receiver *ConcurrentUserSimulator)

**Key Code Pattern:**
```go
ptr := &value       // Create pointer with &
*ptr               // Access value with *
func(p *Type) {}   // Pointer receiver
```

**Watch for:**
- Getting address with `&`
- Dereferencing with `*`
- Function receivers `(p *Type)`
- Passing by reference

---

#### 2️⃣ BCRYPT (Secure password hashing)
**Files:**
- [handlers/auth.go](handlers/auth.go) - Line 18-40 (SetPassword, VerifyPassword)
- [handlers/auth_test.go](handlers/auth_test.go) - Password verification tests

**Key Code Pattern:**
```go
hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
```

**Watch for:**
- Never store plain passwords
- Hash includes salt (stored in hash string)
- Cost factor = difficulty (default 10)
- Always verify with CompareHashAndPassword

---

#### 3️⃣ JSON (Marshal/Unmarshal data)
**Files:**
- [models/user.go](models/user.go) - Struct with `json` tags
- [models/order.go](models/order.go) - More JSON examples
- [handlers/handlers.go](handlers/handlers.go) - `c.JSON()` and `c.BindJSON()`
- [handlers/concurrency_demo.go](handlers/concurrency_demo.go) - JSON metrics

**Key Code Pattern:**
```go
type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

json.Marshal(&user)           // Go → JSON
json.Unmarshal(data, &user)   // JSON → Go
```

**Watch for:**
- Struct tags map field names
- `json:"fieldName"` format
- Marshal returns bytes
- Unmarshal takes pointer

---

#### 4️⃣ TESTING (Write good tests)
**Files:**
- [scheduler/scheduler_test.go](scheduler/scheduler_test.go) - Table-driven tests & benchmarks
- [models/user_test.go](models/user_test.go) - Unit tests with fixtures
- [handlers/auth_test.go](handlers/auth_test.go) - Authentication tests

**Key Code Pattern:**
```go
// Table-driven
cases := []struct {
    name     string
    input    int
    expected int
}{
    {"Test1", 1, 1},
    {"Test2", 2, 2},
}

for _, tc := range cases {
    t.Run(tc.name, func(t *testing.T) {
        // Test code
    })
}

// Benchmark
func BenchmarkXXX(b *testing.B) {
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            // Code to measure
        }
    })
}
```

**Watch for:**
- Test fixtures (reusable data)
- Table-driven test pattern
- SubTests with t.Run()
- Benchmarking with b.N

---

### UNIT 5: CONCURRENCY

#### 1️⃣ GOROUTINES (Parallel execution)
**Files:**
- [scheduler/scheduler.go](scheduler/scheduler.go) - Line 50+ (startWorkers)
- [scheduler/worker.go](scheduler/worker.go) - Line 20+ (worker loops)
- [handlers/concurrency_demo.go](handlers/concurrency_demo.go) - Line 130+ (user simulation)

**Key Code Pattern:**
```go
go function()          // Start goroutine (doesn't wait)
go func() { ... }()    // Inline goroutine

// Multiple goroutines:
for i := 0; i < numWorkers; i++ {
    go worker.Work()   // Each runs in parallel
}
```

**Watch for:**
- `go` keyword starts goroutine
- Main doesn't wait (non-blocking)
- Goroutines need coordination (WaitGroup, channels)
- No order of execution

---

#### 2️⃣ WAITGROUP (Coordinate goroutines)
**Files:**
- [handlers/concurrency_demo.go](handlers/concurrency_demo.go) - Line 105+ (RunLoadTest with WaitGroup)
- [scheduler/enhanced_worker_pool.go](scheduler/enhanced_worker_pool.go) - Line 120+ (retry coordination)

**Key Code Pattern:**
```go
var wg sync.WaitGroup

for i := 0; i < count; i++ {
    wg.Add(1)              // Say: 1 goroutine coming
    
    go func() {
        defer wg.Done()    // Mark: goroutine done
        // Work here
    }()
}

wg.Wait()                  // Block until all Done()
```

**Watch for:**
- Add(n) before goroutine
- Done() OR defer Done()
- Wait() blocks main
- Counter matches goroutine count

---

#### 3️⃣ MUTEX (Protect shared data)
**Files:**
- [scheduler/error_handling.go](scheduler/error_handling.go) - Line 95+ (errorMutex in EnhancedJob)
- [handlers/concurrency_demo.go](handlers/concurrency_demo.go) - Line 35+ (requestLogs mutex)
- [scheduler/enhanced_worker_pool.go](scheduler/enhanced_worker_pool.go) - Line 60+ (statsLock)

**Key Code Pattern:**
```go
type MyData struct {
    list  []Item
    mutex sync.RWMutex  // or sync.Mutex
}

// Write (exclusive):
func (md *MyData) Add(item Item) {
    md.mutex.Lock()
    md.list = append(md.list, item)
    md.mutex.Unlock()
}

// Read (shared):
func (md *MyData) GetAll() []Item {
    md.mutex.RLock()
    defer md.mutex.RUnlock()
    return md.list
}
```

**Watch for:**
- Lock before accessing
- Unlock after (use defer)
- RWMutex: RLock for reads, Lock for writes
- No nested locks (deadlock risk)

---

#### 4️⃣ CHANNELS (Inter-goroutine communication)
**Files:**
- [scheduler/scheduler.go](scheduler/scheduler.go) - Line 20+ (jobsQueue channel creation & submit)
- [scheduler/worker.go](scheduler/worker.go) - Line 30+ (worker receives from channel)
- [scheduler/enhanced_worker_pool.go](scheduler/enhanced_worker_pool.go) - Line 30+ (retryQueue channel)

**Key Code Pattern:**
```go
// Create buffered channel
jobsQueue := make(chan *Job, 100)

// Send into channel (blocks if full)
jobsQueue <- job

// Receive from channel (blocks if empty)
job := <-jobsQueue

// Close channel (when done)
close(jobsQueue)
```

**Watch for:**
- Buffered channels don't block (until full)
- Send blocks if buffer full
- Receive blocks if empty
- Closing unblocks receivers (with ok = false)
- Receiving from closed channel returns zero value

---

#### 5️⃣ SELECT (Wait on multiple channels)
**Files:**
- [scheduler/worker.go](scheduler/worker.go) - Line 28+ (select on jobQueue & stopChan)
- [handlers/concurrency_demo.go](handlers/concurrency_demo.go) - Line 140+ (select with context timeout)
- [scheduler/enhanced_worker_pool.go](scheduler/enhanced_worker_pool.go) - Line 155+ (select with ticker)

**Key Code Pattern:**
```go
select {
case job := <-jobQueue:        // Case 1: job available
    Process(job)
    
case <-stopChan:               // Case 2: stop signal
    return
    
case <-ticker.C:               // Case 3: periodic event
    CheckHealth()
    
default:                        // Case 4: non-blocking
    DoSomethingElse()
}
```

**Watch for:**
- Cases checked simultaneously
- First ready case executes
- Only one case executes per select
- Default runs if no case ready (non-blocking)
- No priority order (random if multiple ready)

---

#### 6️⃣ RANGE OVER CHANNELS (Simple iteration)
**Files:**
- [scheduler/worker.go](scheduler/worker.go) - Could use range (currently uses select)
- Comment examples showing alternative pattern

**Key Code Pattern:**
```go
for job := range jobQueue {  // Receives until closed
    Process(job)             // Loop exits when closed
}
```

**Watch for:**
- Loops until channel closed
- Simpler than select (but limited)
- Can't handle multiple channels
- Can't handle stop signals (use select instead)

---

#### 7️⃣ DIRECTIONAL CHANNELS (API constraints)
**Files:**
- [scheduler/scheduler.go](scheduler/scheduler.go) - Lines show Send-only in Submit()
- [scheduler/worker.go](scheduler/worker.go) - Line 10+ (Receive-only fields)
- [handlers/concurrency_demo.go](handlers/concurrency_demo.go) - Results channel example

**Key Code Pattern:**
```go
// Bidirectional (internal)
type Scheduler struct {
    jobsQueue chan *Job
}

// Send-only (external)
func Submit(jobs chan<- *Job, job *Job) {
    jobs <- job           // ✓ Can send
    // val := <-jobs      // ✗ Compile error!
}

// Receive-only (external)
func Worker(jobQueue <-chan *Job) {
    job := <-jobQueue     // ✓ Can receive
    // jobQueue <- x      // ✗ Compile error!
}
```

**Watch for:**
- `chan<-` = send-only (arrow on right)
- `<-chan` = receive-only (arrow on left)
- Can implicitly convert bidirectional → directional
- Prevents accidental misuse

---

#### 8️⃣ ATOMIC OPERATIONS (Lock-free updates)
**Files:**
- [handlers/concurrency_demo.go](handlers/concurrency_demo.go) - Line 40+ (successCount, failureCount)
- [handlers/concurrency_demo.go](handlers/concurrency_demo.go) - Line 65+ (in SimulateUserRequest)
- [handlers/concurrency_demo.go](handlers/concurrency_demo.go) - Line 140+ (in GetResults)

**Key Code Pattern:**
```go
type Counter struct {
    count int32
}

// Atomic increment
atomic.AddInt32(&c.count, 1)

// Atomic read
total := atomic.LoadInt32(&c.count)

// Atomic write
atomic.StoreInt32(&c.count, 0)

// Atomic compare-and-swap
atomic.CompareAndSwapInt32(&c.count, old, new)
```

**Watch for:**
- Must be int32, int64, uint32, uint64, bool, or Value
- No mutex overhead
- Cannot be used on arbitrary types
- Use for high-contention counters
- Perfect for metrics

---

## 🔄 CONCEPT DEPENDENCIES

```
FOUNDATION (learn first)
├── Pointers (needed for everything)
└── Testing (validate understanding)

COMMUNICATION (learn second)
├── Goroutines (execution)
├── Channels (communication)
└── Select (wait on multiple)

SYNCHRONIZATION (learn third)
├── WaitGroup (coordinate)
├── Mutex (protect)
└── Atomic (optimize)

OPTIONAL (advanced)
├── Range over channels (simplify)
├── Directional channels (API design)
└── Context/Timeouts (graceful)

PRACTICAL (apply everything)
├── Worker pools
├── Load testing
├── Error handling
└── Metrics collection
```

---

## 🎓 LEARNING PATHS

### Path 1: Quickest (2 hours)
1. Run `go run . --demo` (see it work)
2. Read [QUICK_START.md](QUICK_START.md) (5 min, understand output)
3. Read [CONCEPTS_VISUAL.md](CONCEPTS_VISUAL.md) (20 min, see diagrams)
4. Find each concept in code using guide above (30 min)
5. Trace execution mentally (30 min)

### Path 2: Comprehensive (4 hours)
1. Start with Path 1 (2 hours)
2. Read [CONCEPTS_EXPLAINED.md](CONCEPTS_EXPLAINED.md) (30 min, detailed)
3. Study actual code files (60 min)
4. Review [INTEGRATION_GUIDE.go](INTEGRATION_GUIDE.go) (30 min)

### Path 3: Deep Mastery (1 week)
1. Do Path 2 (4 hours)
2. Study each concept individually (1 hour each × 12 concepts = 12 hours)
3. Write custom examples (1 hour each × 4 concepts = 4 hours)
4. Integrate into your own project (2 hours)
5. Optimize and refactor (1 hour)

---

## ✅ VERIFICATION CHECKLIST

After learning, verify you understand:

### UNIT 4
- [ ] Understand pointer basics (&, *)
- [ ] Know bcrypt never stores plain password
- [ ] Can read struct json tags
- [ ] Know table-driven test pattern
- [ ] Can write simple test

### UNIT 5
- [ ] Understand `go` keyword starts goroutine
- [ ] Know WaitGroup Add/Done/Wait
- [ ] Know Mutex Lock/Unlock pattern
- [ ] Understand channel send/receive blocking
- [ ] Know select waits on multiple
- [ ] Know range loops until closed
- [ ] Understand directional channel syntax
- [ ] Know atomic counters are lock-free

---

## 🚀 NEXT STEPS

### Immediate (Today)
- [ ] Run `go run . --demo`
- [ ] Read [QUICK_START.md](QUICK_START.md)
- [ ] Read [CONCEPTS_VISUAL.md](CONCEPTS_VISUAL.md)

### This Week
- [ ] Read [CONCEPTS_EXPLAINED.md](CONCEPTS_EXPLAINED.md)
- [ ] Review code for each concept
- [ ] Run examples multiple times

### This Month
- [ ] Follow [INTEGRATION_GUIDE.go](INTEGRATION_GUIDE.go)
- [ ] Integrate into main.go
- [ ] Write your own example
- [ ] Test and verify

---

## 📞 QUICK REFERENCE

### Most Important Patterns

**Goroutine + WaitGroup + Channel:**
```go
var wg sync.WaitGroup
ch := make(chan Result, 100)

for i := 0; i < 10; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        result := DoWork()
        ch <- result
    }()
}

wg.Wait()
close(ch)

for result := range ch {
    Process(result)
}
```

**Mutex + Shared Data:**
```go
type Data struct {
    items []Item
    mu    sync.RWMutex
}

func (d *Data) Add(item Item) {
    d.mu.Lock()
    d.items = append(d.items, item)
    d.mu.Unlock()
}

func (d *Data) GetAll() []Item {
    d.mu.RLock()
    defer d.mu.RUnlock()
    return d.items
}
```

**Select + Timeout:**
```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()

done := make(chan Result)
go func() {
    result := DoWork()
    done <- result
}()

select {
case result := <-done:
    Handle(result)
case <-ctx.Done():
    HandleTimeout()
}
```

---

## 📚 FILES SUMMARY

| File | Purpose | Read Time |
|------|---------|-----------|
| [QUICK_START.md](QUICK_START.md) | Quick overview, demo output | 5 min |
| [CONCEPTS_EXPLAINED.md](CONCEPTS_EXPLAINED.md) | Where & how each concept | 30 min |
| [CONCEPTS_VISUAL.md](CONCEPTS_VISUAL.md) | Diagrams & visualizations | 20 min |
| [UNIT_4_5_IMPLEMENTATION_MATRIX.md](UNIT_4_5_IMPLEMENTATION_MATRIX.md) | Curriculum mapping | 25 min |
| [INTEGRATION_GUIDE.go](INTEGRATION_GUIDE.go) | Add to your app (6 steps) | 15 min |
| [ERROR_HANDLING_CONCURRENCY.md](ERROR_HANDLING_CONCURRENCY.md) | Technical deep dive | 30 min |
| [FILE_INVENTORY.md](FILE_INVENTORY.md) | All files created | 10 min |
| [PROJECT_STATUS.md](PROJECT_STATUS.md) | Final report | 10 min |

---

## 🎊 YOU'RE READY!

All concepts are:
- ✅ Implemented in production code
- ✅ Documented thoroughly
- ✅ Explained with examples
- ✅ Visualized with diagrams
- ✅ Located with file references
- ✅ Integrated into working examples

**Start with:** Run `go run . --demo` → Read [QUICK_START.md](QUICK_START.md) → Pick a concept → Find it in code

**Questions?** Refer to this guide!
