package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/finfamily/backend/internal/ledger"
)

type LedgerHandler struct {
	service ledger.Service
}

func NewLedgerHandler(service ledger.Service) *LedgerHandler {
	return &LedgerHandler{service: service}
}

func (h *LedgerHandler) CreateLedger(c *gin.Context) {
	userID := GetUserID(c)

	var req ledger.CreateLedgerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	l, err := h.service.Create(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create ledger"})
		return
	}

	c.JSON(http.StatusCreated, l)
}

func (h *LedgerHandler) GetLedger(c *gin.Context) {
	id := c.Param("id")

	l, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ledger not found"})
		return
	}

	c.JSON(http.StatusOK, l)
}

func (h *LedgerHandler) GetMyLedgers(c *gin.Context) {
	userID := GetUserID(c)

	ledgers, err := h.service.GetUserLedgers(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get ledgers"})
		return
	}

	c.JSON(http.StatusOK, ledgers)
}

func (h *LedgerHandler) UpdateLedger(c *gin.Context) {
	id := c.Param("id")

	var req ledger.UpdateLedgerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	l, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		if err == ledger.ErrLedgerNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Ledger not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update ledger"})
		return
	}

	c.JSON(http.StatusOK, l)
}

func (h *LedgerHandler) DeleteLedger(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		if err == ledger.ErrLedgerNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Ledger not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete ledger"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *LedgerHandler) GenerateInviteCode(c *gin.Context) {
	id := c.Param("id")
	userID := GetUserID(c)

	invite, err := h.service.GenerateInviteCode(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate invite code"})
		return
	}

	c.JSON(http.StatusCreated, invite)
}

func (h *LedgerHandler) AcceptInviteCode(c *gin.Context) {
	userID := GetUserID(c)

	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	l, err := h.service.AcceptInviteCode(c.Request.Context(), req.Code, userID)
	if err != nil {
		if err == ledger.ErrInvalidInviteCode {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired invite code"})
			return
		}
		if err == ledger.ErrAlreadyMember {
			c.JSON(http.StatusConflict, gin.H{"error": "Already a member of this ledger"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to accept invite code"})
		return
	}

	c.JSON(http.StatusOK, l)
}

func (h *LedgerHandler) GetMembers(c *gin.Context) {
	id := c.Param("id")

	members, err := h.service.GetMembers(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get members"})
		return
	}

	c.JSON(http.StatusOK, members)
}

func (h *LedgerHandler) RemoveMember(c *gin.Context) {
	id := c.Param("id")
	userID := c.Param("userId")

	if err := h.service.RemoveMember(c.Request.Context(), id, userID); err != nil {
		if err == ledger.ErrCannotRemoveOwner {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot remove owner from ledger"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove member"})
		return
	}

	c.Status(http.StatusNoContent)
}
