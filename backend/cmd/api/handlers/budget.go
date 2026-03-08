package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/finfamily/backend/internal/budget"
)

type BudgetHandler struct {
	service budget.Service
}

func NewBudgetHandler(service budget.Service) *BudgetHandler {
	return &BudgetHandler{service: service}
}

func (h *BudgetHandler) CreateBudget(c *gin.Context) {
	var req budget.CreateBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	b, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create budget"})
		return
	}

	c.JSON(http.StatusCreated, b)
}

func (h *BudgetHandler) GetBudget(c *gin.Context) {
	id := c.Param("id")

	b, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == budget.ErrBudgetNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Budget not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get budget"})
		return
	}

	c.JSON(http.StatusOK, b)
}

func (h *BudgetHandler) ListBudgets(c *gin.Context) {
	ledgerID := c.Query("ledger_id")
	if ledgerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ledger_id is required"})
		return
	}

	budgets, err := h.service.GetByLedger(c.Request.Context(), ledgerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get budgets"})
		return
	}

	c.JSON(http.StatusOK, budgets)
}

func (h *BudgetHandler) UpdateBudget(c *gin.Context) {
	id := c.Param("id")

	var req budget.UpdateBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	b, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		if err == budget.ErrBudgetNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Budget not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update budget"})
		return
	}

	c.JSON(http.StatusOK, b)
}

func (h *BudgetHandler) DeleteBudget(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		if err == budget.ErrBudgetNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Budget not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete budget"})
		return
	}

	c.Status(http.StatusNoContent)
}
