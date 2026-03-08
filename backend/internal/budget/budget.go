package budget

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PeriodType string

const (
	PeriodTypeDaily   PeriodType = "daily"
	PeriodTypeWeekly  PeriodType = "weekly"
	PeriodTypeMonthly PeriodType = "monthly"
	PeriodTypeYearly  PeriodType = "yearly"
)

type Budget struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	LedgerID        uuid.UUID       `json:"ledger_id" db:"ledger_id"`
	CategoryID      *uuid.UUID      `json:"category_id,omitempty" db:"category_id"`
	Name            string          `json:"name" db:"name" validate:"required,max=100"`
	Amount          decimal.Decimal `json:"amount" db:"amount" validate:"required,gt=0"`
	PeriodType      PeriodType      `json:"period_type" db:"period_type" validate:"required,oneof=daily weekly monthly yearly"`
	StartDate       time.Time       `json:"start_date" db:"start_date" validate:"required"`
	EndDate         *time.Time      `json:"end_date,omitempty" db:"end_date"`
	AlertThreshold  decimal.Decimal `json:"alert_threshold" db:"alert_threshold"`
	Rollover        bool            `json:"rollover" db:"rollover"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at" db:"updated_at"`

	// Computed fields
	Spent           decimal.Decimal `json:"spent" db:"spent"`
	Remaining       decimal.Decimal `json:"remaining"`
	ProgressPercent float64         `json:"progress_percent"`
	IsOverBudget    bool            `json:"is_over_budget"`
	CategoryName    *string         `json:"category_name,omitempty" db:"category_name"`
}

type CreateBudgetRequest struct {
	LedgerID       uuid.UUID       `json:"ledger_id" validate:"required"`
	CategoryID     *uuid.UUID      `json:"category_id,omitempty"`
	Name           string          `json:"name" validate:"required,max=100"`
	Amount         decimal.Decimal `json:"amount" validate:"required,gt=0"`
	PeriodType     PeriodType      `json:"period_type" validate:"required,oneof=daily weekly monthly yearly"`
	StartDate      time.Time       `json:"start_date" validate:"required"`
	EndDate        *time.Time      `json:"end_date,omitempty"`
	AlertThreshold decimal.Decimal `json:"alert_threshold"`
	Rollover       bool            `json:"rollover"`
}

type UpdateBudgetRequest struct {
	Name           *string          `json:"name,omitempty" validate:"omitempty,max=100"`
	Amount         *decimal.Decimal `json:"amount,omitempty" validate:"omitempty,gt=0"`
	PeriodType     *PeriodType      `json:"period_type,omitempty" validate:"omitempty,oneof=daily weekly monthly yearly"`
	StartDate      *time.Time       `json:"start_date,omitempty"`
	EndDate        *time.Time       `json:"end_date,omitempty"`
	AlertThreshold *decimal.Decimal `json:"alert_threshold,omitempty"`
	Rollover       *bool            `json:"rollover,omitempty"`
}

type BudgetAlert struct {
	BudgetID       uuid.UUID       `json:"budget_id"`
	BudgetName     string          `json:"budget_name"`
	Spent          decimal.Decimal `json:"spent"`
	Amount         decimal.Decimal `json:"amount"`
	Remaining      decimal.Decimal `json:"remaining"`
	ProgressPercent float64        `json:"progress_percent"`
	AlertType      string          `json:"alert_type"`
}
