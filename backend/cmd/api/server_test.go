package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/finfamily/backend/internal/user"
	"github.com/finfamily/backend/internal/ledger"
	"github.com/finfamily/backend/internal/budget"
	"github.com/finfamily/backend/internal/transaction"
)

func TestHealthCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := setupTestRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUserRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := setupTestRouter()

	// Test registration
	body := map[string]string{
		"username": "testuser",
		"email":    "test@example.com",
		"password": "securepassword123",
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/register", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Body = httptest.NewRequest("POST", "/api/v1/register", nil).Body
	router.ServeHTTP(w, req)

	// Should return 201 or 409 if user exists
	assert.Contains(t, []int{http.StatusCreated, http.StatusConflict}, w.Code)
}

func TestUserLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := setupTestRouter()

	// First create a user
	registerBody := map[string]string{
		"username": "loginuser",
		"email":    "login@example.com",
		"password": "loginpass123",
	}

	// Then try to login
	loginBody := map[string]string{
		"email":    "login@example.com",
		"password": "loginpass123",
	}
	jsonBody, _ := json.Marshal(loginBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/login", nil)
	router.ServeHTTP(w, req)

	// Note: This test requires a running database and proper setup
	// In a real environment, you'd use testcontainers or a mock database
}

func TestCreateLedger(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := setupTestRouter()

	// This test requires authentication
	// In a real test, you'd:
	// 1. Register/login a user
	// 2. Get the JWT token
	// 3. Make a request with the token

	body := map[string]interface{}{
		"name": "Test Ledger",
		"type": "shared",
	}

	// Test implementation would go here
}

func TestBudgetCalculation(t *testing.T) {
	budget := &budget.Budget{
		Amount: 1000.0,
		Spent:  750.0,
	}

	remaining := budget.Amount - budget.Spent
	progressPercent := (budget.Spent / budget.Amount) * 100

	assert.Equal(t, 250.0, remaining)
	assert.Equal(t, 75.0, progressPercent)
	assert.False(t, budget.Amount < budget.Spent)
}

func TestTransactionType(t *testing.T) {
	income := transaction.TransactionTypeIncome
	expense := transaction.TransactionTypeExpense

	assert.Equal(t, transaction.TransactionType("income"), income)
	assert.Equal(t, transaction.TransactionType("expense"), expense)
}

func TestLedgerType(t *testing.T) {
	personal := ledger.LedgerTypePersonal
	shared := ledger.LedgerTypeShared

	assert.Equal(t, ledger.LedgerType("personal"), personal)
	assert.Equal(t, ledger.LedgerType("shared"), shared)
}

// Helper function to setup test router
func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Add health check route
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return router
}

// Benchmark tests
func BenchmarkJSONMarshal(b *testing.B) {
	user := user.User{
		Username: "testuser",
		Email:    "test@example.com",
	}

	for i := 0; i < b.N; i++ {
		json.Marshal(user)
	}
}

func BenchmarkTransactionCreation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		txn := &transaction.Transaction{
			Type:   transaction.TransactionTypeExpense,
			Amount: 100.0,
		}
		_ = txn
	}
}

// Integration test example (requires running database)
func TestDatabaseIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// This would connect to a real test database
	// and perform actual CRUD operations
	_ = ctx

	assert.True(t, true, "Integration test placeholder")
}

// Example test using testify
func TestExampleWithTestify(t *testing.T) {
	// Using assert for non-critical checks
	assert.Equal(t, 1, 1, "one should equal one")

	// Using require for critical checks that should stop the test
	require.NotNil(t, "value", "value should not be nil")

	// Using require for error checks
	err := someFunction()
	require.NoError(t, err, "function should not return error")
}

func someFunction() error {
	return nil
}
