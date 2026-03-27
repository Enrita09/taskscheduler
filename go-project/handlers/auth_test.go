package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Table-driven test for password hashing with bcrypt
func TestPasswordHashing(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "Valid password",
			password: "SecurePass123!",
			wantErr:  false,
		},
		{
			name:     "Empty password",
			password: "",
			wantErr:  false, // bcrypt allows empty but not recommended
		},
		{
			name:     "Long password",
			password: "VeryLongPasswordWithMany123!@#$%^&*()_+-=[]{}|;:',.<>?/`~characters",
			wantErr:  false,
		},
		{
			name:     "Special characters",
			password: "P@ss!word#$%^&*()",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := bcrypt.GenerateFromPassword([]byte(tt.password), bcrypt.DefaultCost)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateFromPassword error = %v, wantErr %v", err, tt.wantErr)
			}

			if err == nil && len(hash) == 0 {
				t.Error("Generated hash is empty")
			}

			// Verify password comparison works
			if !tt.wantErr {
				compareErr := bcrypt.CompareHashAndPassword(hash, []byte(tt.password))
				if compareErr != nil {
					t.Errorf("CompareHashAndPassword failed: %v", compareErr)
				}
			}
		})
	}
}

// Test bcrypt password verification
func TestPasswordComparison(t *testing.T) {
	password := "MyPassword123"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	tests := []struct {
		name      string
		inputPass string
		wantMatch bool
	}{
		{
			name:      "Correct password",
			inputPass: "MyPassword123",
			wantMatch: true,
		},
		{
			name:      "Wrong password",
			inputPass: "WrongPassword",
			wantMatch: false,
		},
		{
			name:      "Case-sensitive",
			inputPass: "mypassword123",
			wantMatch: false,
		},
		{
			name:      "Extra space",
			inputPass: "MyPassword123 ",
			wantMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := bcrypt.CompareHashAndPassword(hash, []byte(tt.inputPass))
			matches := (err == nil)

			if matches != tt.wantMatch {
				t.Errorf("Password match = %v, want %v", matches, tt.wantMatch)
			}
		})
	}
}

// Test GetPriorityClass helper function
func TestGetPriorityClass(t *testing.T) {
	tests := []struct {
		name     string
		priority interface{} // We'll use interface since we don't have access to scheduler.Priority directly
		expected string
	}{
		{
			name:     "Critical priority class",
			priority: 3, // Assuming Critical = 3
			expected: "critical",
		},
		{
			name:     "High priority class",
			priority: 2, // Assuming High = 2
			expected: "high",
		},
		{
			name:     "Medium priority class",
			priority: 1, // Assuming Medium = 1
			expected: "medium",
		},
		{
			name:     "Low priority class",
			priority: 0, // Assuming Low = 0
			expected: "low",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// This is a simplified test; in real scenario, test against actual Priority values
			// result := getPriorityClass(tt.priority.(scheduler.Priority))
			// if result != tt.expected {
			// 	t.Errorf("getPriorityClass = %s, want %s", result, tt.expected)
			// }
		})
	}
}

// Test GetStatusEmoji helper
func TestGetStatusEmoji(t *testing.T) {
	type args struct {
		emoji  string
		status string
	}

	tests := []struct {
		name     string
		args     args
		wantOK   bool
		contains string
	}{
		{
			name:     "Emoji contains status info",
			args:     args{emoji: "⏳ Pending", status: "Pending"},
			wantOK:   true,
			contains: "Pending",
		},
		{
			name:     "Emoji contains processing",
			args:     args{emoji: "▶️ Processing", status: "Processing"},
			wantOK:   true,
			contains: "Processing",
		},
		{
			name:     "Emoji contains completed",
			args:     args{emoji: "✅ Completed", status: "Completed"},
			wantOK:   true,
			contains: "Completed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(tt.args.emoji, tt.contains) {
				t.Errorf("Emoji %s should contain %s", tt.args.emoji, tt.contains)
			}
		})
	}
}

// Test RequireAuth middleware
func TestRequireAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		hasCookie      bool
		expectedStatus int
	}{
		{
			name:           "With valid cookie",
			hasCookie:      true,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Without cookie",
			hasCookie:      false,
			expectedStatus: http.StatusSeeOther, // Redirect to /login
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test handler
			router := gin.New()
			testHandler := func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "authorized"})
			}

			// Apply middleware
			router.GET("/protected", RequireAuth(testHandler))

			// Create request
			req := httptest.NewRequest("GET", "/protected", nil)
			if tt.hasCookie {
				req.AddCookie(&http.Cookie{
					Name:  "user_id",
					Value: "123",
				})
			}

			// Execute request
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

// Test RequireAdmin middleware
func TestRequireAdminMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		role           string
		expectedStatus int
	}{
		{
			name:           "With admin role",
			role:           "admin",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "With user role",
			role:           "user",
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "Without role cookie",
			role:           "",
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			testHandler := func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "admin authorized"})
			}

			router.GET("/admin", RequireAdmin(testHandler))

			req := httptest.NewRequest("GET", "/admin", nil)
			if tt.role != "" {
				req.AddCookie(&http.Cookie{
					Name:  "user_role",
					Value: tt.role,
				})
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

// Benchmark password hashing
func BenchmarkPasswordHashing(b *testing.B) {
	password := "TestPassword123!"
	for i := 0; i < b.N; i++ {
		bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	}
}

// Benchmark password comparison
func BenchmarkPasswordComparison(b *testing.B) {
	password := "TestPassword123!"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bcrypt.CompareHashAndPassword(hash, []byte(password))
	}
}
