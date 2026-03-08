package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/finfamily/backend/internal/transaction"
)

type TransactionHandler struct {
	service transaction.Service
}

func NewTransactionHandler(service transaction.Service) *TransactionHandler {
	return &TransactionHandler{service: service}
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	userID := GetUserID(c)

	var req transaction.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	txn, err := h.service.Create(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create transaction"})
		return
	}

	c.JSON(http.StatusCreated, txn)
}

func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	id := c.Param("id")

	txn, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == transaction.ErrTransactionNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get transaction"})
		return
	}

	c.JSON(http.StatusOK, txn)
}

func (h *TransactionHandler) ListTransactions(c *gin.Context) {
	var filter transaction.TransactionFilter

	if ledgerID := c.Query("ledger_id"); ledgerID != "" {
		filter.LedgerID = &ledgerID
	}
	if txnType := c.Query("type"); txnType != "" {
		t := transaction.TransactionType(txnType)
		filter.Type = &t
	}
	if categoryID := c.Query("category_id"); categoryID != "" {
		filter.CategoryID = &categoryID
	}
	if accountID := c.Query("account_id"); accountID != "" {
		filter.AccountID = &accountID
	}
	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	filter.Limit = 100
	filter.Offset = 0

	txn, err := h.service.Find(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get transactions"})
		return
	}

	c.JSON(http.StatusOK, txn)
}

func (h *TransactionHandler) UpdateTransaction(c *gin.Context) {
	id := c.Param("id")

	var req transaction.UpdateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	txn, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		if err == transaction.ErrTransactionNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update transaction"})
		return
	}

	c.JSON(http.StatusOK, txn)
}

func (h *TransactionHandler) DeleteTransaction(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		if err == transaction.ErrTransactionNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete transaction"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *TransactionHandler) CreateRecurring(c *gin.Context) {
	userID := GetUserID(c)

	var req transaction.CreateRecurringTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rt, err := h.service.CreateRecurring(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create recurring transaction"})
		return
	}

	c.JSON(http.StatusCreated, rt)
}

func (h *TransactionHandler) ListRecurring(c *gin.Context) {
	ledgerID := c.Query("ledger_id")
	if ledgerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ledger_id is required"})
		return
	}

	rt, err := h.service.GetRecurring(c.Request.Context(), ledgerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get recurring transactions"})
		return
	}

	c.JSON(http.StatusOK, rt)
}

func (h *TransactionHandler) DeleteRecurring(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.DeleteRecurring(c.Request.Context(), id); err != nil {
		if err == transaction.ErrTransactionNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Recurring transaction not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete recurring transaction"})
		return
	}

	c.Status(http.StatusNoContent)
}
