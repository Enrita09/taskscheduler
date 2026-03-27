# Lab Output & Proof Guide - Screenshots to Capture

## Lab 1: Variables & Types

**Source:** `models/order.go` (struct field types)  
**Output Type:** Code + Web Dashboard

### How to Capture It:

1. **Screenshot 1: Code Proof**
   - Open `models/order.go`
   - Show lines 1-27
   - Highlight:
     - Priority type definition (Line 4)
     - Const iota usage (Lines 6-11)
     - Job struct with int, string fields
     - Order struct with int, string, float64, slice

2. **Screenshot 2: Running Application**
   - Start app: `go run main.go`
   - Show console output with initialization messages
   - Open browser: `http://localhost:8080`
   - Show dashboard with Order and Job data displayed

**What Your Lab Record Should Show:**
- [ ] Screenshot of models/order.go showing Priority type and Order struct
- [ ] Screenshot of console showing "🚀 Starting worker pool..." message
- [ ] Screenshot of browser at http://localhost:8080 showing dashboard with order data

---

## Lab 2: Control Flow

**Source:** `main.go` (routing logic, if-else patterns)  
**Output Type:** Web UI + Console

### How to Capture It:

1. **Screenshot 1: Code Proof**
   - Open `main.go`
   - Show lines 18-54
   - Highlight:
     - If-else error checks (lines 20-24)
     - Multiple if statements
     - Routing logic (lines 43-48)

2. **Screenshot 2: Application Running**
   - Terminal showing successful startup
   - No errors in database initialization

3. **Screenshot 3: Web Interface**
   - Navigate to `http://localhost:8080/submit`
   - Show the order submission form

**Expected Output:**
```
🚀 Starting worker pool...
✅ 10 workers started
[GIN] started server on :8080
```

**What Your Lab Record Should Show:**
- [ ] Screenshot of main.go showing if-else statements
- [ ] Screenshot of console showing successful startup
- [ ] Screenshot of browser at http://localhost:8080/submit showing form

---

## Lab 3: Arrays & Slices

**Source:** `models/order.go` - `Jobs []Job` slice  
**Output Type:** Code + Web Dashboard

### How to Capture It:

1. **Screenshot 1: Code Proof**
   - Open `models/order.go`
   - Show lines 22-27
   - Highlight the `Jobs []Job` slice declaration

2. **Screenshot 2: Slice in Action**
   - Start app: `go run main.go`
   - Submit 2-3 orders via `http://localhost:8080/submit`
   - Show dashboard with list of jobs (slice being displayed)

**Expected Output on Dashboard:**
```
Recent Jobs:
[List of jobs with ID, Type, OrderID, Status, etc.]
```

**What Your Lab Record Should Show:**
- [ ] Screenshot of models/order.go showing `Jobs []Job` at line 26
- [ ] Screenshot of dashboard showing list of jobs (slice of Job structs)
- [ ] Screenshot showing "Recent 10 Jobs" section populated with data

---

## Lab 4: Maps & Structs

**Source:** Struct definitions across multiple files  
**Output Type:** Code + Dashboard

### How to Capture It:

1. **Screenshot 1: Code Proof (Order Struct)**
   - Open `models/order.go`
   - Show lines 22-27 (Order struct)

2. **Screenshot 2: Code Proof (User Struct)**
   - Open `models/user.go`
   - Show lines 6-11 (User struct)

3. **Screenshot 3: Code Proof (Job Types)**
   - Open `scheduler/job.go`
   - Show lines 1-29 (Type definitions)
   - Show lines 32-43 (Job struct with pointers)

4. **Screenshot 4: Dashboard Display**
   - Submit an order and show all structs working together in dashboard

**What Your Lab Record Should Show:**
- [ ] Screenshot of models/order.go showing Order struct
- [ ] Screenshot of models/user.go showing User struct
- [ ] Screenshot of scheduler/job.go showing type definitions and Job struct
- [ ] Screenshot of dashboard showing structured data in action

---

## Lab 5: Functions & Error Handling

**Source:** `models/errors.go`, `models/db.go`  
**Output Type:** Code + Console Output

### How to Capture It:

1. **Screenshot 1: Error Function**
   - Open `models/errors.go`
   - Show entire file (8 lines)
   - Show the IsUniqueConstraintError function

2. **Screenshot 2: Database Init Function**
   - Open `models/db.go`
   - Show lines 9-19
   - Show InitDB function with error returns

3. **Screenshot 3: Console Output**
   - Run: `go run main.go`
   - Show console startup with:
     - Successful database initialization
     - "✅ 10 workers started"
     - No error messages

**Expected Console Output:**
```
🚀 Starting worker pool...
✅ 10 workers started
[GIN] started server on :8080
```

**What Your Lab Record Should Show:**
- [ ] Screenshot of models/errors.go showing IsUniqueConstraintError function
- [ ] Screenshot of models/db.go showing InitDB function with error handling
- [ ] Screenshot of console showing successful initialization (no errors)

---

## Lab 6: Interfaces & Methods (Receiver Functions)

**Source:** `scheduler/job.go` - String() methods and Execute()  
**Output Type:** Code + Console Output

### How to Capture It:

1. **Screenshot 1: String() Methods**
   - Open `scheduler/job.go`
   - Show lines 45-51
   - Highlight receiver function syntax `func (p Priority) String()`

2. **Screenshot 2: Execute() Method**
   - Show lines 53-80
   - Show receiver function `func (j *Job) Execute(workerID int) error`
   - Note the pointer receiver

3. **Screenshot 3: Console Output**
   - Start app: `go run main.go`
   - Submit 1-2 orders
   - Show console with job execution messages

**Expected Console Output:**
```
[Worker 1] 📦 Processing: Payment Processing (Order: ORD-2026001)
[Worker 2] 📦 Processing: Inventory Update (Order: ORD-2026001)
[Worker 1] ✅ Completed: Payment Processing
```

**What Your Lab Record Should Show:**
- [ ] Screenshot of scheduler/job.go showing String() receiver functions (lines 45-51)
- [ ] Screenshot of scheduler/job.go showing Execute() receiver function (lines 53-80)
- [ ] Screenshot of console showing method execution with worker output

---

## Lab 7: Pointers & References

**Source:** `scheduler/worker.go` - Worker pool with pointers  
**Output Type:** Code + Console Output

### How to Capture It:

1. **Screenshot 1: Pointer Declarations**
   - Open `scheduler/worker.go`
   - Show lines 9-25 (Structs with pointers)
   - Highlight:
     - `*Job` in Worker struct (line 12)
     - `[]*Worker` in WorkerPool (line 19)
     - `chan *Job` in WorkerPool (lines 20-21)

2. **Screenshot 2: Pointer Usage**
   - Show lines 59-108 (runWorker function)
   - Highlight pointer operations

3. **Screenshot 3: Constructor**
   - Show lines 27-47 (NewWorkerPool)
   - Show `&Worker{}` creation (line 29)

4. **Screenshot 4: Console Output**
   - Run: `go run main.go`
   - Submit orders and show console with [Worker X] messages

**Expected Console Output:**
```
🚀 Starting worker pool...
✅ 10 workers started
[Worker 1] Started
[Worker 1] 📦 Processing: Payment Processing (Order: ORD-2026001)
[Worker 1] ✅ Completed: Payment Processing
```

**What Your Lab Record Should Show:**
- [ ] Screenshot of scheduler/worker.go showing Worker struct with `*Job` pointer (line 12)
- [ ] Screenshot of scheduler/worker.go showing WorkerPool with `[]*Worker` slice of pointers (line 19)
- [ ] Screenshot of scheduler/worker.go showing runWorker function using pointers (lines 59-80)
- [ ] Screenshot of console showing worker operations

---

## Lab 8: JSON Marshal/Unmarshal

**Source:** `handlers/handlers.go` - API responses  
**Output Type:** Postman/curl + Browser

### How to Capture It:

1. **Screenshot 1: Code Proof**
   - Open `handlers/handlers.go`
   - Show lines 46-80
   - Highlight the map creation for JSON response

2. **Screenshot 2: Using Postman - Submit Order**
   - Start app: `go run main.go`
   - Open Postman (or use curl in terminal)
   - Create POST request to:
     ```
     POST http://localhost:8080/api/submit-order
     ```
   - Send sample JSON:
     ```json
     {
       "order_id": "ORD-TEST-001",
       "customer": "John Doe",
       "amount": 150.00,
       "priority": "Critical"
     }
     ```

3. **Screenshot 3: JSON Response**
   - Show the JSON response returned by the API

4. **Screenshot 4: Browser API Call**
   - Navigate to: `http://localhost:8080/api/stats`
   - Show JSON stats response in browser

**Expected Response:**
```json
{
  "total_workers": 10,
  "active_workers": 2,
  "jobs_completed": 5,
  "jobs_failed": 0,
  "queue_size": 3
}
```

**What Your Lab Record Should Show:**
- [ ] Screenshot of handlers/handlers.go showing map creation (lines 46-80)
- [ ] Screenshot of Postman showing POST request to /api/submit-order
- [ ] Screenshot of Postman showing JSON response
- [ ] Screenshot of browser showing /api/stats JSON output

---

## Lab 9: Concurrency (MAIN FOCUS - BEST PROOF)

**Source:** `scheduler/worker.go` - Complete WorkerPool with goroutines, channels, mutex  
**Output Type:** Console Output + Web Dashboard

### Most Important: Console Output Showing Concurrent Processing

#### Step 1: Start the Application
```bash
go run main.go
```

**Screenshot 1: Startup Console**
```
🚀 Starting worker pool...
✅ 10 workers started
[GIN] started server on :8080
```

#### Step 2: Submit Multiple Orders Quickly
1. Open browser: `http://localhost:8080/submit`
2. Submit order with form 3-4 times rapidly
3. Watch console for concurrent output

**Screenshot 2: Concurrent Worker Processing**
Expected output showing multiple workers processing jobs simultaneously:

```
📦 New Order: ORD-2026001 (Priority: Critical)
   ➕ Created: Payment Processing
   ➕ Created: Inventory Update
   ➕ Created: Email Confirmation
   ➕ Created: Invoice Generation
   ➕ Created: Warehouse Notification
✅ Order ORD-2026001: 5 jobs queued

[Worker 1] 📦 Processing: Payment Processing (Order: ORD-2026001)
[Worker 2] 📦 Processing: Inventory Update (Order: ORD-2026001)
[Worker 3] 📦 Processing: Email Confirmation (Order: ORD-2026001)
[Worker 4] 📦 Processing: Invoice Generation (Order: ORD-2026001)
[Worker 5] 📦 Processing: Warehouse Notification (Order: ORD-2026001)

[Worker 1] ✅ Completed: Payment Processing
[Worker 2] ✅ Completed: Inventory Update
[Worker 3] ✅ Completed: Email Confirmation

📦 New Order: ORD-2026002 (Priority: High)
   ➕ Created: Inventory Update
[Worker 4] ✅ Completed: Invoice Generation
[Worker 6] 📦 Processing: Inventory Update (Order: ORD-2026002)
[Worker 5] ✅ Completed: Warehouse Notification
```

**Key Things to Show:**
- Multiple [Worker X] lines at the same time (shows concurrency)
- Multiple orders being processed simultaneously
- Jobs from different orders in the queue

### Code Proof Screenshots

**Screenshot 3: Structs with Concurrency Components**
- Show `scheduler/worker.go` lines 9-25
- Highlight:
  - Mutex field (line 15)
  - WaitGroup field (line 24)
  - Channel fields (lines 20-21)

**Screenshot 4: Start Function (Goroutine Creation)**
- Show `scheduler/worker.go` lines 49-57
- Highlight:
  - `go wp.runWorker(worker)` - creates goroutine
  - `go wp.collectResults()` - another goroutine
  - `wp.wg.Add(1)` - WaitGroup

**Screenshot 5: Worker Goroutine Function**
- Show `scheduler/worker.go` lines 59-108
- Highlight:
  - `select { case ... }` - channel selection
  - `job := <-wp.JobQueue` - receiving from channel
  - `wp.ResultChannel <- job` - sending to channel
  - `worker.Mutex.Lock()` and `Unlock()` - mutex usage
  - `defer wp.wg.Done()` - WaitGroup Done

### Web Dashboard Proof

**Screenshot 6: Dashboard Stats**
- Show the worker pool statistics on dashboard
- Visible elements should include:
  - Total workers: 10
  - Active workers: (some number > 0 while processing)
  - Jobs completed: (increasing number)
  - Queue size: (number of pending jobs)

**Screenshot 7: Dashboard Recent Jobs**
- Show the "Recent Jobs" section dynamically updating
- Multiple jobs with different statuses (Pending, Running, Completed)

### What Your Lab Record Should Show:

**MUST HAVE:**
- [ ] Screenshot of console showing concurrent [Worker X] messages processing multiple jobs simultaneously ⭐
- [ ] Screenshot of console showing multiple orders queued with different worker processing
- [ ] Screenshot of scheduler/worker.go lines 49-57 showing goroutine creation (go keyword)
- [ ] Screenshot of scheduler/worker.go lines 59-108 showing select statement and channels

**IMPORTANT:**
- [ ] Screenshot of scheduler/worker.go showing Mutex, WaitGroup, Channels in struct
- [ ] Screenshot of web dashboard showing active workers > 0
- [ ] Screenshot of web dashboard showing updated job counts

**EXTRA CREDIT:**
- [ ] Record a 10-second video of console showing continuous concurrent processing
- [ ] Show timestamps proving jobs ran simultaneously (not sequentially)

---

## Lab 10: Packages & File Organization

**Source:** Project directory structure  
**Output Type:** File Explorer + Code Screenshots

### How to Capture It:

1. **Screenshot 1: VS Code File Explorer**
   - Open VS Code with the project
   - Show the full directory tree on the left panel
   - Should show:
     ```
     go-project/
     ├── go.mod
     ├── main.go
     ├── models/
     │   ├── order.go
     │   ├── user.go
     │   ├── db.go
     │   └── errors.go
     ├── handlers/
     │   ├── handlers.go
     │   └── auth.go
     ├── scheduler/
     │   ├── scheduler.go
     │   ├── worker.go
     │   ├── job.go
     │   └── ...
     ├── static/
     ├── templates/
     └── ...
     ```

2. **Screenshot 2: go.mod File**
   - Open `go.mod`
   - Show lines 1-7
   - Highlight module declaration and dependency organization

3. **Screenshot 3: Package Declaration**
   - Open `main.go`
   - Show lines 1-14 (package and imports)
   - Highlight:
     - `package main` declaration
     - Import of custom packages: `go-project/handlers`, etc.
     - Import of external packages: `github.com/gin-gonic/gin`

4. **Screenshot 4: Other Package Declarations**
   - Open `models/order.go` - show `package models` (line 1)
   - Open `handlers/handlers.go` - show `package handlers` (line 1)
   - Open `scheduler/worker.go` - show `package scheduler` (line 1)

5. **Screenshot 5: Command Line Tree**
   - Run in PowerShell:
     ```powershell
     tree /F go-project
     ```
   - Screenshot the output showing file tree

**What Your Lab Record Should Show:**

- [ ] Screenshot of VS Code showing complete project file tree
- [ ] Screenshot of go.mod showing module declaration and dependencies
- [ ] Screenshot of main.go showing package declaration and custom package imports
- [ ] Screenshot showing package declarations in models/, handlers/, scheduler/ packages
- [ ] Screenshot of PowerShell tree output showing directory organization

---

## Summary: Quick Capture Checklist

| Lab | Key Screenshots | Commands |
|-----|-----------------|----------|
| 1 | Code (order.go) + Dashboard | `go run main.go` |
| 2 | Code (main.go) + Form page | `go run main.go` + browser |
| 3 | Code (order.go) + Jobs list | `go run main.go` + submit orders |
| 4 | Code (structs) + Dashboard | `go run main.go` + browser |
| 5 | Code (errors.go, db.go) + Console | `go run main.go` |
| 6 | Code (methods) + Console output | `go run main.go` + submit orders |
| 7 | Code (pointers) + Console output | `go run main.go` + submit orders |
| 8 | Code (handlers) + Postman/curl | `go run main.go` + API calls |
| 9 | **Console concurrent output** ⭐ | `go run main.go` + submit multiple orders |
| 9 | Code (goroutines, channels) | `go run main.go` |
| 9 | Dashboard stats | Browser http://localhost:8080 |
| 10 | File tree + package declarations | `tree /F go-project` + code files |

---

## Step-by-Step: How to Generate All 10 Lab Proofs in 30 Minutes

### Phase 1: Setup (2 minutes)
1. Open terminal in project directory
2. Run: `go run main.go`
3. Wait for "✅ workers started" message

### Phase 2: Capture Static Code Screenshots (8 minutes)
- [ ] Lab 1: models/order.go
- [ ] Lab 2: main.go
- [ ] Lab 5: models/errors.go + models/db.go
- [ ] Lab 6: scheduler/job.go (String + Execute)
- [ ] Lab 7: scheduler/worker.go (types + constructor)
- [ ] Lab 10: go.mod + package declarations

### Phase 3: Capture Console Output (5 minutes)
- [ ] Lab 1: Screenshot console startup
- [ ] Lab 5: Screenshot successful initialization
- [ ] Lab 6: Submit orders, capture console with methods
- [ ] Lab 7: Submit orders, capture pointer operations
- [ ] **Lab 9: Submit MULTIPLE orders (3-4 times), capture concurrent workers** ⭐

### Phase 4: Capture Web Screenshots (10 minutes)
- [ ] Lab 1-4: http://localhost:8080 dashboard
- [ ] Lab 2: http://localhost:8080/submit form
- [ ] Lab 3: Dashboard recent jobs list
- [ ] Lab 8: Postman API call to /api/submit-order
- [ ] Lab 8: Browser /api/stats endpoint
- [ ] Lab 9: Dashboard showing active workers

### Phase 5: File Organization (5 minutes)
- [ ] Lab 10: VS Code file tree screenshot
- [ ] Lab 10: PowerShell tree command output

**Total Time: ~30 minutes for complete proof documentation**

---

## Lab 9 CONCURRENCY - Most Important Console Output Markers

When capturing Lab 9 screenshots, look for these markers of concurrency:

✅ **Proof of Concurrent Execution:**
- Multiple `[Worker X]` messages showing different worker IDs processing simultaneously
- Job times overlapping in the output (not sequential)
- Multiple workers picking jobs before any complete

❌ **What Would Be Wrong (Sequential):**
```
[Worker 1] Processing: Job 1
[Worker 1] Completed: Job 1
[Worker 2] Processing: Job 2
[Worker 2] Completed: Job 2
```

✅ **What You Want (Concurrent):**
```
[Worker 1] Processing: Job 1
[Worker 2] Processing: Job 2
[Worker 3] Processing: Job 3
[Worker 1] Completed: Job 1
[Worker 4] Processing: Job 4
```
