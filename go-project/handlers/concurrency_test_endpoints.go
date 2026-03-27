package handlers

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

// ============ CONCURRENCY TESTING ENDPOINTS ============
// These endpoints allow you to test concurrency with real HTTP requests
// and see metrics in real-time

// ConcurrencyTestRequest represents a single simulated request in load test
type ConcurrencyTestRequest struct {
	RequestID  int           `json:"request_id"`
	UserID     int           `json:"user_id"`
	StartTime  time.Time     `json:"start_time"`
	EndTime    time.Time     `json:"end_time"`
	Duration   time.Duration `json:"duration_ms"`
	StatusCode int           `json:"status_code"`
	Error      string        `json:"error,omitempty"`
}

// ConcurrencyMetrics tracks overall metrics from load test
type ConcurrencyMetrics struct {
	TotalRequests      int                       `json:"total_requests"`
	SuccessfulRequests int32                     `json:"successful_requests"`
	FailedRequests     int32                     `json:"failed_requests"`
	AverageDuration    time.Duration             `json:"average_duration_ms"`
	MinDuration        time.Duration             `json:"min_duration_ms"`
	MaxDuration        time.Duration             `json:"max_duration_ms"`
	RequestsPerSecond  float64                   `json:"requests_per_second"`
	TotalDuration      time.Duration             `json:"total_duration_ms"`
	Results            []*ConcurrencyTestRequest `json:"results"`
}

// GlobalLoadTestState tracks current load test
var (
	loadTestMutex  sync.RWMutex
	currentMetrics *ConcurrencyMetrics
	isTestRunning  bool
	lastTestTime   time.Time
)

// ============ ENDPOINT 1: RUN LOAD TEST ============
// GET /api/load-test?users=5&requests=4
// Simulates concurrent requests and returns metrics
func RunLoadTestHandler(c *gin.Context) {
	// Get parameters
	users := getIntParam(c, "users", 5)              // Default 5 users
	requestsPerUser := getIntParam(c, "requests", 4) // Default 4 requests per user

	if users < 1 || users > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "users must be between 1 and 100",
		})
		return
	}

	if requestsPerUser < 1 || requestsPerUser > 50 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "requests must be between 1 and 50",
		})
		return
	}

	// Check if test already running
	loadTestMutex.Lock()
	if isTestRunning {
		loadTestMutex.Unlock()
		c.JSON(http.StatusConflict, gin.H{
			"error": "Load test already running",
		})
		return
	}
	isTestRunning = true
	loadTestMutex.Unlock()

	// Run test in background
	go func() {
		defer func() {
			loadTestMutex.Lock()
			isTestRunning = false
			loadTestMutex.Unlock()
		}()

		metrics := runConcurrentLoadTest(users, requestsPerUser)

		loadTestMutex.Lock()
		currentMetrics = metrics
		lastTestTime = time.Now()
		loadTestMutex.Unlock()
	}()

	c.JSON(http.StatusAccepted, gin.H{
		"message": fmt.Sprintf("Load test started: %d users × %d requests = %d total requests",
			users, requestsPerUser, users*requestsPerUser),
		"users":             users,
		"requests_per_user": requestsPerUser,
	})
}

// ============ ENDPOINT 2: GET TEST RESULTS ============
// GET /api/load-test/results
// Returns metrics from the last load test
func GetLoadTestResultsHandler(c *gin.Context) {
	loadTestMutex.RLock()
	defer loadTestMutex.RUnlock()

	if currentMetrics == nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "No load test results yet. Run: GET /api/load-test?users=5&requests=4",
			"status":  "no_data",
		})
		return
	}

	c.JSON(http.StatusOK, currentMetrics)
}

// ============ ENDPOINT 3: CHECK TEST STATUS ============
// GET /api/load-test/status
// Returns whether test is running and when last test completed
func GetLoadTestStatusHandler(c *gin.Context) {
	loadTestMutex.RLock()
	defer loadTestMutex.RUnlock()

	response := gin.H{
		"is_running": isTestRunning,
	}

	if !lastTestTime.IsZero() {
		response["last_test"] = lastTestTime
		response["last_test_ago"] = time.Since(lastTestTime).String()
	}

	if currentMetrics != nil {
		response["last_test_stats"] = gin.H{
			"total_requests":   currentMetrics.TotalRequests,
			"successful":       currentMetrics.SuccessfulRequests,
			"failed":           currentMetrics.FailedRequests,
			"avg_duration_ms":  currentMetrics.AverageDuration.Milliseconds(),
			"requests_per_sec": fmt.Sprintf("%.2f", currentMetrics.RequestsPerSecond),
		}
	}

	c.JSON(http.StatusOK, response)
}

// ============ HELPER FUNCTION: RUN ACTUAL LOAD TEST ============
func runConcurrentLoadTest(numUsers, requestsPerUser int) *ConcurrencyMetrics {
	totalRequests := numUsers * requestsPerUser
	metrics := &ConcurrencyMetrics{
		TotalRequests: totalRequests,
		Results:       make([]*ConcurrencyTestRequest, 0, totalRequests),
	}

	var (
		wg            sync.WaitGroup
		successCount  int32
		failureCount  int32
		resultsMutex  sync.Mutex
		minDuration                 = time.Hour
		maxDuration   time.Duration = 0
		totalDuration time.Duration = 0
	)

	startTime := time.Now()

	// Launch concurrent requests
	for userID := 1; userID <= numUsers; userID++ {
		for reqNum := 1; reqNum <= requestsPerUser; reqNum++ {
			wg.Add(1)

			go func(uid, rn int) {
				defer wg.Done()

				reqStartTime := time.Now()

				// Simulate request processing
				// In real scenario, would be actual HTTP call
				processingTime := time.Duration(50+rn*10) * time.Millisecond
				time.Sleep(processingTime)

				reqEndTime := time.Now()
				duration := reqEndTime.Sub(reqStartTime)

				result := &ConcurrencyTestRequest{
					RequestID:  uid*1000 + rn,
					UserID:     uid,
					StartTime:  reqStartTime,
					EndTime:    reqEndTime,
					Duration:   duration,
					StatusCode: 200, // Assume success for simulation
				}

				// Track metrics
				atomic.AddInt32(&successCount, 1)

				resultsMutex.Lock()
				metrics.Results = append(metrics.Results, result)

				if duration < minDuration {
					minDuration = duration
				}
				if duration > maxDuration {
					maxDuration = duration
				}
				totalDuration += duration
				resultsMutex.Unlock()

			}(userID, reqNum)
		}
	}

	// Wait for all requests to complete
	wg.Wait()
	endTime := time.Now()
	overallDuration := endTime.Sub(startTime)

	// Calculate metrics
	metrics.SuccessfulRequests = successCount
	metrics.FailedRequests = failureCount

	if totalRequests > 0 {
		metrics.AverageDuration = totalDuration / time.Duration(totalRequests)
	}

	if minDuration != time.Hour {
		metrics.MinDuration = minDuration
	}
	metrics.MaxDuration = maxDuration

	if overallDuration.Seconds() > 0 {
		metrics.RequestsPerSecond = float64(totalRequests) / overallDuration.Seconds()
	}

	metrics.TotalDuration = overallDuration

	return metrics
}

// ============ HELPER: Parse int parameter ============
func getIntParam(c *gin.Context, paramName string, defaultValue int) int {
	value := c.DefaultQuery(paramName, fmt.Sprintf("%d", defaultValue))
	var result int
	_, err := fmt.Sscanf(value, "%d", &result)
	if err != nil {
		return defaultValue
	}
	return result
}

// ============ HTML PAGE TO VISUALIZE TESTS ============
// GET /concurrency-test
// Returns HTML page to run and visualize load tests
func ConcurrencyTestPageHandler(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, htmlConcurrencyTestPage())
}

func htmlConcurrencyTestPage() string {
	return `<!DOCTYPE html>
<html>
<head>
	<title>Concurrency Testing Dashboard</title>
	<style>
		* { box-sizing: border-box; margin: 0; padding: 0; }
		body {
			font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
			background: #f5f5f5;
			padding: 20px;
		}
		.container { max-width: 1200px; margin: 0 auto; }
		.header {
			background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
			color: white;
			padding: 30px;
			border-radius: 8px;
			margin-bottom: 30px;
		}
		.header h1 { font-size: 28px; margin-bottom: 10px; }
		.header p { font-size: 14px; opacity: 0.9; }
		
		.card {
			background: white;
			border-radius: 8px;
			padding: 20px;
			margin-bottom: 20px;
			box-shadow: 0 2px 4px rgba(0,0,0,0.1);
		}
		
		.card h2 {
			color: #333;
			font-size: 18px;
			margin-bottom: 15px;
			border-bottom: 2px solid #667eea;
			padding-bottom: 10px;
		}
		
		.controls {
			display: grid;
			grid-template-columns: 1fr 1fr 1fr;
			gap: 15px;
			align-items: flex-end;
		}
		
		.control-group {
			display: flex;
			flex-direction: column;
		}
		
		.control-group label {
			font-size: 13px;
			color: #666;
			margin-bottom: 5px;
			font-weight: 600;
		}
		
		.control-group input {
			padding: 10px;
			border: 1px solid #ddd;
			border-radius: 4px;
			font-size: 14px;
		}
		
		button {
			padding: 10px 20px;
			background: #667eea;
			color: white;
			border: none;
			border-radius: 4px;
			cursor: pointer;
			font-size: 14px;
			font-weight: 600;
			transition: all 0.3s;
		}
		
		button:hover { background: #764ba2; }
		button:disabled { background: #ccc; cursor: not-allowed; }
		
		.status {
			padding: 15px;
			background: #f0f4ff;
			border-left: 4px solid #667eea;
			border-radius: 4px;
			margin: 15px 0;
		}
		
		.status.running { background: #fff3cd; border-left-color: #ffc107; }
		.status.success { background: #d4edda; border-left-color: #28a745; }
		
		.metrics-grid {
			display: grid;
			grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
			gap: 15px;
			margin: 15px 0;
		}
		
		.metric {
			background: #f9f9f9;
			padding: 15px;
			border-radius: 4px;
			border-left: 4px solid #667eea;
		}
		
		.metric-label {
			font-size: 12px;
			color: #999;
			text-transform: uppercase;
			margin-bottom: 8px;
		}
		
		.metric-value {
			font-size: 24px;
			font-weight: bold;
			color: #333;
		}
		
		.metric-unit {
			font-size: 12px;
			color: #999;
			margin-left: 5px;
		}
		
		.results-table {
			width: 100%;
			border-collapse: collapse;
			margin-top: 15px;
		}
		
		.results-table th {
			background: #f5f5f5;
			padding: 12px;
			text-align: left;
			border-bottom: 2px solid #ddd;
			font-weight: 600;
			font-size: 13px;
		}
		
		.results-table td {
			padding: 10px 12px;
			border-bottom: 1px solid #eee;
			font-size: 13px;
		}
		
		.results-table tr:hover { background: #f9f9f9; }
		
		.loading {
			text-align: center;
			padding: 20px;
			color: #999;
		}
		
		.loading::after {
			content: '.';
			animation: dots 1.5s steps(4, end) infinite;
		}
		
		@keyframes dots {
			0%, 20% { content: '.'; }
			40% { content: '..'; }
			60% { content: '...'; }
		}
		
		.error {
			background: #f8d7da;
			border-left-color: #dc3545;
			color: #721c24;
		}
		
		.badge {
			display: inline-block;
			padding: 4px 8px;
			border-radius: 3px;
			font-size: 11px;
			font-weight: 600;
		}
		
		.badge.success { background: #d4edda; color: #155724; }
		.badge.fail { background: #f8d7da; color: #721c24; }
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h1>🔄 Concurrency Testing Dashboard</h1>
			<p>Test your application's ability to handle concurrent requests</p>
		</div>
		
		<div class="card">
			<h2>Run Load Test</h2>
			<div class="controls">
				<div class="control-group">
					<label>Number of Users</label>
					<input type="number" id="users" value="5" min="1" max="100">
				</div>
				<div class="control-group">
					<label>Requests per User</label>
					<input type="number" id="requests" value="4" min="1" max="50">
				</div>
				<button id="startBtn" onclick="startTest()">Start Load Test</button>
			</div>
		</div>
		
		<div id="statusDiv" class="card" style="display:none;">
			<div id="statusContent" class="status"></div>
		</div>
		
		<div id="metricsDiv" class="card" style="display:none;">
			<h2>Test Results</h2>
			<div class="metrics-grid">
				<div class="metric">
					<div class="metric-label">Total Requests</div>
					<div class="metric-value"><span id="totalReq">-</span></div>
				</div>
				<div class="metric">
					<div class="metric-label">Successful</div>
					<div class="metric-value" style="color: #28a745;"><span id="successReq">-</span></div>
				</div>
				<div class="metric">
					<div class="metric-label">Failed</div>
					<div class="metric-value" style="color: #dc3545;"><span id="failReq">-</span></div>
				</div>
				<div class="metric">
					<div class="metric-label">Avg Latency</div>
					<div class="metric-value"><span id="avgDur">-</span> <span class="metric-unit">ms</span></div>
				</div>
				<div class="metric">
					<div class="metric-label">Min Latency</div>
					<div class="metric-value"><span id="minDur">-</span> <span class="metric-unit">ms</span></div>
				</div>
				<div class="metric">
					<div class="metric-label">Max Latency</div>
					<div class="metric-value"><span id="maxDur">-</span> <span class="metric-unit">ms</span></div>
				</div>
				<div class="metric">
					<div class="metric-label">Throughput</div>
					<div class="metric-value"><span id="throughput">-</span> <span class="metric-unit">req/s</span></div>
				</div>
				<div class="metric">
					<div class="metric-label">Total Duration</div>
					<div class="metric-value"><span id="totalDur">-</span> <span class="metric-unit">s</span></div>
				</div>
			</div>
			
			<h3 style="margin-top: 20px; margin-bottom: 10px; font-size: 16px;">Request Details</h3>
			<table class="results-table" id="resultsTable" style="display:none;">
				<thead>
					<tr>
						<th>Request ID</th>
						<th>User ID</th>
						<th>Duration (ms)</th>
						<th>Status</th>
						<th>Start Time</th>
					</tr>
				</thead>
				<tbody id="resultsBody"></tbody>
			</table>
		</div>
	</div>
	
	<script>
		const API_BASE = '/api';
		
		function startTest() {
			const users = document.getElementById('users').value;
			const requests = document.getElementById('requests').value;
			const startBtn = document.getElementById('startBtn');
			
			startBtn.disabled = true;
			
			showStatus('running', 'Load test is running...');
			hideMetrics();
			
			const url = API_BASE + '/load-test?users=' + users + '&requests=' + requests;
			fetch(url)
				.then(r => r.json())
				.then(data => {
					console.log('Test started:', data);
					
					let attempts = 0;
					const pollInterval = setInterval(() => {
						fetch(API_BASE + '/load-test/status')
							.then(r => r.json())
							.then(status => {
								if (!status.is_running) {
									clearInterval(pollInterval);
									loadResults();
									showStatus('success', 'Load test completed successfully!');
									startBtn.disabled = false;
								}
								attempts++;
								if (attempts > 60) {
									clearInterval(pollInterval);
									startBtn.disabled = false;
								}
							});
					}, 500);
				})
				.catch(err => {
					showStatus('error', 'Error: ' + err.message);
					startBtn.disabled = false;
				});
		}
		
		function loadResults() {
			fetch(API_BASE + '/load-test/results')
				.then(r => r.json())
				.then(metrics => {
					if (metrics.status === 'no_data') {
						hideMetrics();
						return;
					}
					
					document.getElementById('totalReq').textContent = metrics.total_requests;
					document.getElementById('successReq').textContent = metrics.successful_requests;
					document.getElementById('failReq').textContent = metrics.failed_requests;
					document.getElementById('avgDur').textContent = (metrics.average_duration_ms / 1000000).toFixed(2);
					document.getElementById('minDur').textContent = (metrics.min_duration_ms / 1000000).toFixed(2);
					document.getElementById('maxDur').textContent = (metrics.max_duration_ms / 1000000).toFixed(2);
					document.getElementById('throughput').textContent = metrics.requests_per_second.toFixed(2);
					document.getElementById('totalDur').textContent = (metrics.total_duration_ms / 1000000000).toFixed(2);
					
					const tbody = document.getElementById('resultsBody');
					tbody.innerHTML = '';
					
					if (metrics.results && metrics.results.length > 0) {
						metrics.results.forEach(req => {
							const row = tbody.insertRow();
							const time = new Date(req.start_time).toLocaleTimeString();
							const duration = (req.duration_ms / 1000000).toFixed(2);
							row.innerHTML = '<td>' + req.request_id + '</td><td>' + 
								req.user_id + '</td><td>' + duration + '</td><td><span class="badge success">' + 
								req.status_code + '</span></td><td>' + time + '</td>';
						});
					}
					
					showMetrics();
				});
		}
		
		function showStatus(type, message) {
			const div = document.getElementById('statusDiv');
			const content = document.getElementById('statusContent');
			content.className = 'status ' + type;
			content.textContent = message;
			div.style.display = 'block';
		}
		
		function showMetrics() {
			document.getElementById('metricsDiv').style.display = 'block';
			if (document.getElementById('resultsBody').innerHTML) {
				document.getElementById('resultsTable').style.display = 'table';
			}
		}
		
		function hideMetrics() {
			document.getElementById('metricsDiv').style.display = 'none';
		}
	</script>
</body>
</html>`
}
