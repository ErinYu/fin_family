package transaction

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type TransactionType string

const (
	TransactionTypeIncome  TransactionType = "income"
	TransactionTypeExpense TransactionType = "expense"
)

type Transaction struct {
	ID                    uuid.UUID              `json:"id" db:"id"`
	LedgerID              uuid.UUID              `json:"ledger_id" db:"ledger_id"`
	UserID                uuid.UUID              `json:"user_id" db:"user_id"`
	AccountID             *uuid.UUID             `json:"account_id,omitempty" db:"account_id"`
	CategoryID            *uuid.UUID             `json:"category_id,omitempty" db:"category_id"`
	Type                  TransactionType        `json:"type" db:"type" validate:"required,oneof=income expense"`
	Amount                decimal.Decimal        `json:"amount" db:"amount" validate:"required,gt=0"`
	Description           string                 `json:"description,omitempty" db:"description"`
	OccurredAt            time.Time              `json:"occurred_at" db:"occurred_at" validate:"required"`
	RecurringTransactionID *uuid.UUID            `json:"recurring_transaction_id,omitempty" db:"recurring_transaction_id"`
	Metadata              map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt             time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time              `json:"updated_at" db:"updated_at"`

	// Join fields
	CategoryName *string `json:"category_name,omitempty" db:"category_name"`
	AccountName  *string `json:"account_name,omitempty" db:"account_name"`
}

type CreateTransactionRequest struct {
	LedgerID    uuid.UUID              `json:"ledger_id" validate:"required"`
	AccountID   *uuid.UUID             `json:"account_id,omitempty"`
	CategoryID  *uuid.UUID             `json:"category_id,omitempty"`
	Type        TransactionType        `json:"type" validate:"required,oneof=income expense"`
	Amount      decimal.Decimal        `json:"amount" validate:"required,gt=0"`
	Description string                 `json:"description,omitempty"`
	OccurredAt  time.Time              `json:"occurred_at" validate:"required"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type UpdateTransactionRequest struct {
	AccountID   *uuid.UUID              `json:"account_id,omitempty"`
	CategoryID  *uuid.UUID              `json:"category_id,omitempty"`
	Amount      *decimal.Decimal        `json:"amount,omitempty" validate:"omitempty,gt=0"`
	Description *string                 `json:"description,omitempty"`
	OccurredAt  *time.Time              `json:"occurred_at,omitempty"`
	Metadata    map[string]interface{}  `json:"metadata,omitempty"`
}

type TransactionFilter struct {
	LedgerID    *string           `json:"ledger_id,omitempty"`
	UserID      *string           `json:"user_id,omitempty"`
	Type        *TransactionType  `json:"type,omitempty"`
	CategoryID  *string           `json:"category_id,omitempty"`
	AccountID   *string           `json:"account_id,omitempty"`
	StartDate   *time.Time        `json:"start_date,omitempty"`
	EndDate     *time.Time        `json:"end_date,omitempty"`
	Search      *string           `json:"search,omitempty"`
	Limit       int               `json:"limit,omitempty"`
	Offset      int               `json:"offset,omitempty"`
}

type RecurringTransaction struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	LedgerID        uuid.UUID       `json:"ledger_id" db:"ledger_id"`
	UserID          uuid.UUID       `json:"user_id" db:"user_id"`
	CategoryID      *uuid.UUID      `json:"category_id,omitempty" db:"category_id"`
	AccountID       *uuid.UUID      `json:"account_id,omitempty" db:"account_id"`
	Type            TransactionType `json:"type" db:"type" validate:"required,oneof=income expense"`
	Amount          decimal.Decimal `json:"amount" db:"amount" validate:"required,gt=0"`
	Description     string          `json:"description,omitempty" db:"description"`
	Frequency       string          `json:"frequency" db:"frequency" validate:"required,oneof=daily weekly monthly yearly"`
	DayOfMonth      *int            `json:"day_of_month,omitempty" db:"day_of_month"`
	DayOfWeek       *string         `json:"day_of_week,omitempty" db:"day_of_week"`
	StartDate       time.Time       `json:"start_date" db:"start_date" validate:"required"`
	EndDate        *time.Time      `json:"end_date,omitempty" db:"end_date"`
	IsActive        bool            `json:"is_active" db:"is_active"`
	LastProcessedAt *time.Time      `json:"last_processed_at,omitempty" db:"last_processed_date"`
	NextDueAt       *time.Time      `json:"next_due_at,omitempty" db:"next_due_date"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at" db:"updated_at"`
}

type CreateRecurringTransactionRequest struct {
	LedgerID    uuid.UUID       `json:"ledger_id" validate:"required"`
	CategoryID  *uuid.UUID      `json:"category_id,omitempty"`
	AccountID   *uuid.UUID      `json:"account_id,omitempty"`
	Type        TransactionType `json:"type" validate:"required,oneof=income expense"`
	Amount      decimal.Decimal `json:"amount" validate:"required,gt=0"`
	Description string          `json:"description,omitempty"`
	Frequency   string          `json:"frequency" validate:"required,oneof=daily weekly monthly yearly"`
	DayOfMonth  *int            `json:"day_of_month,omitempty"`
	DayOfWeek   *string         `json:"day_of_week,omitempty"`
	StartDate   time.Time       `json:"start_date" validate:"required"`
	EndDate     *time.Time      `json:"end_date,omitempty"`
}
