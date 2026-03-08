package transaction

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	Create(ctx context.Context, userID string, req CreateTransactionRequest) (*Transaction, error)
	GetByID(ctx context.Context, id string) (*Transaction, error)
	Find(ctx context.Context, filter TransactionFilter) ([]*Transaction, error)
	Update(ctx context.Context, id string, req UpdateTransactionRequest) (*Transaction, error)
	Delete(ctx context.Context, id string) error

	CreateRecurring(ctx context.Context, userID string, req CreateRecurringTransactionRequest) (*RecurringTransaction, error)
	GetRecurring(ctx context.Context, ledgerID string) ([]*RecurringTransaction, error)
	UpdateRecurring(ctx context.Context, id string, req CreateRecurringTransactionRequest) (*RecurringTransaction, error)
	DeleteRecurring(ctx context.Context, id string) error
	ProcessDueRecurring(ctx context.Context) ([]*Transaction, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, userID string, req CreateTransactionRequest) (*Transaction, error) {
	txn := &Transaction{
		LedgerID:    req.LedgerID,
		UserID:     parseUUID(userID),
		AccountID:   req.AccountID,
		CategoryID:  req.CategoryID,
		Type:       req.Type,
		Amount:     req.Amount,
		Description: req.Description,
		OccurredAt: req.OccurredAt,
		Metadata:   req.Metadata,
	}

	if err := s.repo.Create(ctx, txn); err != nil {
		return nil, err
	}

	return txn, nil
}

func (s *service) GetByID(ctx context.Context, id string) (*Transaction, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *service) Find(ctx context.Context, filter TransactionFilter) ([]*Transaction, error) {
	return s.repo.Find(ctx, filter)
}

func (s *service) Update(ctx context.Context, id string, req UpdateTransactionRequest) (*Transaction, error) {
	txn, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.AccountID != nil {
		txn.AccountID = req.AccountID
	}
	if req.CategoryID != nil {
		txn.CategoryID = req.CategoryID
	}
	if req.Amount != nil {
		txn.Amount = *req.Amount
	}
	if req.Description != nil {
		txn.Description = *req.Description
	}
	if req.OccurredAt != nil {
		txn.OccurredAt = *req.OccurredAt
	}
	if req.Metadata != nil {
		txn.Metadata = req.Metadata
	}

	if err := s.repo.Update(ctx, txn); err != nil {
		return nil, err
	}

	return txn, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *service) CreateRecurring(ctx context.Context, userID string, req CreateRecurringTransactionRequest) (*RecurringTransaction, error) {
	rt := &RecurringTransaction{
		LedgerID:    req.LedgerID,
		UserID:      parseUUID(userID),
		CategoryID:  req.CategoryID,
		AccountID:   req.AccountID,
		Type:        req.Type,
		Amount:      req.Amount,
		Description: req.Description,
		Frequency:   req.Frequency,
		DayOfMonth:  req.DayOfMonth,
		DayOfWeek:   req.DayOfWeek,
		StartDate:   req.StartDate,
		EndDate:     &req.EndDate,
		IsActive:    true,
		NextDueAt:   calculateNextDue(req.StartDate, req.Frequency, req.DayOfMonth, req.DayOfWeek),
	}

	if err := s.repo.CreateRecurring(ctx, rt); err != nil {
		return nil, err
	}

	return rt, nil
}

func (s *service) GetRecurring(ctx context.Context, ledgerID string) ([]*RecurringTransaction, error) {
	return s.repo.FindRecurringByLedger(ctx, ledgerID)
}

func (s *service) UpdateRecurring(ctx context.Context, id string, req CreateRecurringTransactionRequest) (*RecurringTransaction, error) {
	// Find existing, update fields, save
	// Implementation similar to update transaction
	return nil, nil
}

func (s *service) DeleteRecurring(ctx context.Context, id string) error {
	return s.repo.DeleteRecurring(ctx, id)
}

func (s *service) ProcessDueRecurring(ctx context.Context) ([]*Transaction, error) {
	// Find all recurring transactions due today
	// Create actual transactions
	// Update next due date
	// Return created transactions
	return nil, nil
}

func parseUUID(s string) *uuid.UUID {
	id, _ := uuid.Parse(s)
	return &id
}

func calculateNextDue(start time.Time, frequency string, dayOfMonth *int, dayOfWeek *string) *time.Time {
	var next time.Time

	now := time.Now()
	today := now.Truncate(24 * time.Hour)

	switch frequency {
	case "daily":
		next = today.Add(24 * time.Hour)
	case "weekly":
		next = today.Add(7 * 24 * time.Hour)
	case "monthly":
		next = today.AddDate(0, 1, 0)
		if dayOfMonth != nil {
			next = time.Date(next.Year(), next.Month(), *dayOfMonth, 0, 0, 0, 0, next.Location())
		}
	case "yearly":
		next = today.AddDate(1, 0, 0)
	}

	return &next
}
