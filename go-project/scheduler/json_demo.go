package scheduler

import (
	"encoding/json"
	"fmt"
	"log"
)

// JobData represents a Job in JSON-serializable format
type JobData struct {
	ID          string  `json:"id"`
	OrderID     string  `json:"order_id"`
	Type        string  `json:"type"`
	Priority    string  `json:"priority"`
	Status      string  `json:"status"`
	CompletedAt *string `json:"completed_at,omitempty"`
}

// DemoJSONMarshal demonstrates JSON marshaling (Go object → JSON string)
func DemoJSONMarshal() {
	fmt.Println("\n=== JSON MARSHALING DEMO ===")

	job := &Job{
		ID:       "JOB-12345",
		OrderID:  "ORD-001",
		Type:     PaymentProcessing,
		Priority: High,
		Status:   Completed,
	}

	// Method 1: Marshal to JSON bytes
	jobJSON, err := json.Marshal(job)
	if err != nil {
		log.Fatal("Marshal error:", err)
	}
	fmt.Println("✅ Marshaled Job (bytes):", string(jobJSON))

	// Method 2: MarshalIndent for pretty printing
	prettyJSON, err := json.MarshalIndent(job, "", "  ")
	if err != nil {
		log.Fatal("MarshalIndent error:", err)
	}
	fmt.Println("\n✅ Marshaled Job (pretty):")
	fmt.Println(string(prettyJSON))

	// Method 3: Marshal custom struct with tags
	jobData := JobData{
		ID:       job.ID,
		OrderID:  job.OrderID,
		Type:     string(job.Type),
		Priority: job.Priority.String(),
		Status:   job.Status.String(),
	}

	customJSON, err := json.Marshal(jobData)
	if err != nil {
		log.Fatal("Custom Marshal error:", err)
	}
	fmt.Println("\n✅ Custom JobData (with tags):", string(customJSON))
}

// DemoJSONUnmarshal demonstrates JSON unmarshaling (JSON string → Go object)
func DemoJSONUnmarshal() {
	fmt.Println("\n=== JSON UNMARSHALING DEMO ===")

	// JSON data as string
	jsonData := `{
		"id": "JOB-54321",
		"order_id": "ORD-002",
		"type": "InventoryUpdate",
		"priority": "Critical",
		"status": "Running"
	}`

	// Method 1: Unmarshal into custom struct
	var jobData JobData
	err := json.Unmarshal([]byte(jsonData), &jobData)
	if err != nil {
		log.Fatal("Unmarshal error:", err)
	}

	fmt.Println("✅ Unmarshaled JobData:")
	fmt.Printf("  ID: %s\n", jobData.ID)
	fmt.Printf("  OrderID: %s\n", jobData.OrderID)
	fmt.Printf("  Type: %s\n", jobData.Type)
	fmt.Printf("  Priority: %s\n", jobData.Priority)
	fmt.Printf("  Status: %s\n", jobData.Status)

	// Method 2: Unmarshal into map (dynamic)
	var jobMap map[string]interface{}
	err = json.Unmarshal([]byte(jsonData), &jobMap)
	if err != nil {
		log.Fatal("Unmarshal to map error:", err)
	}

	fmt.Println("\n✅ Unmarshaled into map:")
	for key, value := range jobMap {
		fmt.Printf("  %s: %v\n", key, value)
	}
}

// DemoJSONEncoder demonstrates streaming JSON encoding
func DemoJSONEncoder() {
	fmt.Println("\n=== JSON ENCODER DEMO (Streaming) ===")

	// Create multiple jobs
	jobs := []JobData{
		{ID: "JOB-001", OrderID: "ORD-001", Type: "Payment", Priority: "High", Status: "Completed"},
		{ID: "JOB-002", OrderID: "ORD-002", Type: "Inventory", Priority: "Medium", Status: "Running"},
		{ID: "JOB-003", OrderID: "ORD-003", Type: "Email", Priority: "Low", Status: "Pending"},
	}

	// Encode to JSON string
	var jsonStr string
	encoder := json.NewEncoder(&stringWriter{&jsonStr})
	err := encoder.Encode(jobs)
	if err != nil {
		log.Fatal("Encoder error:", err)
	}

	fmt.Println("✅ Encoded jobs:")
	fmt.Println(jsonStr)
}

// DemoJSONDecoder demonstrates streaming JSON decoding
func DemoJSONDecoder() {
	fmt.Println("\n=== JSON DECODER DEMO (Streaming) ===")

	jsonData := `[
		{"id": "JOB-A", "order_id": "ORD-A", "type": "Payment", "priority": "High", "status": "Completed"},
		{"id": "JOB-B", "order_id": "ORD-B", "type": "Email", "priority": "Low", "status": "Pending"}
	]`

	var jobs []JobData
	decoder := json.NewDecoder(&stringReader{jsonData, 0})
	err := decoder.Decode(&jobs)
	if err != nil {
		log.Fatal("Decoder error:", err)
	}

	fmt.Println("✅ Decoded jobs:")
	for _, job := range jobs {
		fmt.Printf("  - %s: %s (%s)\n", job.ID, job.Type, job.Status)
	}
}

// Simple string writer for encoding example
type stringWriter struct {
	str *string
}

func (sw *stringWriter) Write(p []byte) (n int, err error) {
	*sw.str += string(p)
	return len(p), nil
}

// Simple string reader for decoding example
type stringReader struct {
	str   string
	index int
}

func (sr *stringReader) Read(p []byte) (n int, err error) {
	if sr.index >= len(sr.str) {
		return 0, nil
	}
	n = copy(p, []byte(sr.str[sr.index:]))
	sr.index += n
	return n, nil
}

// RunJSONDemos - Run all JSON demos
func RunJSONDemos() {
	DemoJSONMarshal()
	DemoJSONUnmarshal()
	DemoJSONEncoder()
	DemoJSONDecoder()
}
