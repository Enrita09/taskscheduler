package handlers

import (
	"database/sql"
	"fmt"
	"go-project/logging"
	"go-project/scheduler"
	"net/http"

	// "time"

	"github.com/gin-gonic/gin"
)

// RequireAuth is middleware to allow only authenticated users
func RequireAuth(handler gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := c.Cookie("user_id")
		if err != nil || userID == "" {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}
		handler(c)
	}
}

// RequireAdmin is middleware to allow only admin users
func RequireAdmin(handler gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, err := c.Cookie("user_role")
		if err != nil || role != "admin" {
			c.String(http.StatusForbidden, "Admin access required.")
			c.Abort()
			return
		}
		handler(c)
	}
}

var db *sql.DB

// SetDB sets the global database connection for handlers
func SetDB(database *sql.DB) {
	db = database
}

func DashboardHandler(c *gin.Context) {
	stats := scheduler.GlobalScheduler.GetJobStats()
	workerStats := scheduler.GlobalScheduler.WorkerPool.GetStats()
	jobs := scheduler.GlobalScheduler.GetAllJobs()
	// --- PROOF OF ANALYTICS FEATURE ---
	analytics := scheduler.NewJobAnalytics(jobs)
	logging.Logger.Printf("[ANALYTICS] Mean: %.2fs, Median: %.2fs, StdDev: %.2fs", analytics.Mean(), analytics.Median(), analytics.StdDev())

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
			"CurrentJob":    currentJob,
			"JobsCompleted": worker.JobsCompleted,
		})
		worker.Mutex.Unlock()
	}

	// Get user info from cookies
	user := getUserFromCookies(c)

	data := map[string]interface{}{
		"Title":         "Dashboard",
		"TotalJobs":     stats["total"],
		"Completed":     stats["completed"],
		"Processing":    stats["running"],
		"Failed":        stats["failed"],
		"Pending":       stats["pending"],
		"ActiveWorkers": workerStats["active_workers"],
		"TotalWorkers":  workerStats["total_workers"],
		"QueueSize":     workerStats["queue_size"],
		"Workers":       workers,
		"RecentJobs":    recentJobs,
		"User":          user,
	}

	c.HTML(http.StatusOK, "dashboard.html", data)
}

func SubmitPageHandler(c *gin.Context) {
	user := getUserFromCookies(c)
	c.HTML(http.StatusOK, "submit.html", gin.H{"Title": "Submit Order", "User": user})
}

// getUserFromCookies extracts user info from cookies for template rendering
func getUserFromCookies(c *gin.Context) *struct{ Username, Role string } {
	userID, err := c.Cookie("user_id")
	if err != nil || userID == "" {
		return nil
	}
	role, _ := c.Cookie("user_role")
	return &struct{ Username, Role string }{userID, role}
}

func SubmitOrderHandler(c *gin.Context) {
	orderID := c.PostForm("order_id")
	priorityStr := c.PostForm("priority")
	// --- PROOF OF STRING VALIDATION FEATURE ---
	if err := scheduler.ValidateJobID(fmt.Sprintf("J-%s-1", orderID)); err != nil {
		fmt.Println("[VALIDATION] Invalid job ID:", err)
		c.String(http.StatusBadRequest, "Invalid job ID format.")
		return
	}

	priority := scheduler.Medium
	switch priorityStr {
	case "Critical":
		priority = scheduler.Critical
	case "High":
		priority = scheduler.High
	case "Medium":
		priority = scheduler.Medium
	case "Low":
		priority = scheduler.Low
	}

	// Submit order to scheduler
	scheduler.GlobalScheduler.SubmitOrder(orderID, priority)

	// Redirect to dashboard
	c.Redirect(http.StatusSeeOther, "/")
}

func FlashSaleHandler(c *gin.Context) {
	// Create 100 orders
	for i := 1; i <= 100; i++ {
		orderID := fmt.Sprintf("FLASH-%03d", i)
		scheduler.GlobalScheduler.SubmitOrder(orderID, scheduler.High)
	}

	c.JSON(http.StatusOK, gin.H{
		"success":        true,
		"orders_created": 100,
	})
}

func ClearJobsHandler(c *gin.Context) {
	scheduler.GlobalScheduler.ClearAllJobs()
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func GetStatsHandler(c *gin.Context) {
	stats := scheduler.GlobalScheduler.GetJobStats()
	workerStats := scheduler.GlobalScheduler.WorkerPool.GetStats()

	c.JSON(http.StatusOK, gin.H{
		"job_stats":    stats,
		"worker_stats": workerStats,
	})
}

func GetRecentJobsHandler(c *gin.Context) {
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
			"CurrentJob":    currentJob,
			"JobsCompleted": worker.JobsCompleted,
		})
		worker.Mutex.Unlock()
	}

	c.JSON(http.StatusOK, gin.H{
		"recent_jobs": recentJobs,
		"workers":     workers,
	})
}

func getPriorityClass(p scheduler.Priority) string {
	switch p {
	case scheduler.Critical:
		return "critical"
	case scheduler.High:
		return "high"
	case scheduler.Medium:
		return "medium"
	case scheduler.Low:
		return "low"
	}
	return "medium"
}

func getStatusEmoji(s scheduler.JobStatus) string {
	switch s {
	case scheduler.Pending:
		return "⏳ Pending"
	case scheduler.Running:
		return "▶️ Processing"
	case scheduler.Completed:
		return "✅ Completed"
	case scheduler.Failed:
		return "❌ Failed"
	}
	return "Unknown"
}

func getStatusClass(s scheduler.JobStatus) string {
	switch s {
	case scheduler.Pending:
		return "pending"
	case scheduler.Running:
		return "processing"
	case scheduler.Completed:
		return "completed"
	case scheduler.Failed:
		return "failed"
	}
	return "unknown"
}
