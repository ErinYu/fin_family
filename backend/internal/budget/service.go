package budget

import (
	"context"
	"math"

	"github.com/shopspring/decimal"
)

type Service interface {
	Create(ctx context.Context, req CreateBudgetRequest) (*Budget, error)
	GetByID(ctx context.Context, id string) (*Budget, error)
	GetByLedger(ctx context.Context, ledgerID string) ([]*Budget, error)
	Update(ctx context.Context, id string, req UpdateBudgetRequest) (*Budget, error)
	Delete(ctx context.Context, id string) error
	CheckAlerts(ctx context.Context) ([]*BudgetAlert, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, req CreateBudgetRequest) (*Budget, error) {
	budget := &Budget{
		LedgerID:      req.LedgerID,
		CategoryID:    req.CategoryID,
		Name:          req.Name,
		Amount:        req.Amount,
		PeriodType:    req.PeriodType,
		StartDate:     req.StartDate,
		EndDate:       req.EndDate,
		AlertThreshold: req.AlertThreshold,
		Rollover:      req.Rollover,
	}

	if err := s.repo.Create(ctx, budget); err != nil {
		return nil, err
	}

	// Fetch with spent amount
	return s.repo.FindByID(ctx, budget.ID.String())
}

func (s *service) GetByID(ctx context.Context, id string) (*Budget, error) {
	budget, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	s.calculateBudgetMetrics(budget)
	return budget, nil
}

func (s *service) GetByLedger(ctx context.Context, ledgerID string) ([]*Budget, error) {
	budgets, err := s.repo.FindByLedger(ctx, ledgerID, true)
	if err != nil {
		return nil, err
	}

	for _, budget := range budgets {
		s.calculateBudgetMetrics(budget)
	}

	return budgets, nil
}

func (s *service) Update(ctx context.Context, id string, req UpdateBudgetRequest) (*Budget, error) {
	budget, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		budget.Name = *req.Name
	}
	if req.Amount != nil {
		budget.Amount = *req.Amount
	}
	if req.PeriodType != nil {
		budget.PeriodType = *req.PeriodType
	}
	if req.StartDate != nil {
		budget.StartDate = *req.StartDate
	}
	if req.EndDate != nil {
		budget.EndDate = req.EndDate
	}
	if req.AlertThreshold != nil {
		budget.AlertThreshold = *req.AlertThreshold
	}
	if req.Rollover != nil {
		budget.Rollover = *req.Rollover
	}

	if err := s.repo.Update(ctx, budget); err != nil {
		return nil, err
	}

	// Fetch with spent amount
	return s.repo.FindByID(ctx, budget.ID.String())
}

func (s *service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *service) CheckAlerts(ctx context.Context) ([]*BudgetAlert, error) {
	budgets, err := s.repo.GetActiveBudgets(ctx)
	if err != nil {
		return nil, err
	}

	var alerts []*BudgetAlert

	for _, budget := range budgets {
		s.calculateBudgetMetrics(budget)

		if budget.IsOverBudget || budget.ProgressPercent >= float64(budget.AlertThreshold.IntPart()) {
			alert := &BudgetAlert{
				BudgetID:        budget.ID,
				BudgetName:      budget.Name,
				Spent:           budget.Spent,
				Amount:          budget.Amount,
				Remaining:       budget.Remaining,
				ProgressPercent: budget.ProgressPercent,
			}

			if budget.IsOverBudget {
				alert.AlertType = "over_budget"
			} else {
				alert.AlertType = "warning"
			}

			alerts = append(alerts, alert)
		}
	}

	return alerts, nil
}

func (s *service) calculateBudgetMetrics(budget *Budget) {
	budget.Remaining = budget.Amount.Sub(budget.Spent)

	if budget.Amount.IsPositive() {
		budget.ProgressPercent = float64(budget.Spent.IntPart()) / float64(budget.Amount.IntPart()) * 100
	}

	budget.IsOverBudget = budget.Spent.GreaterThan(budget.Amount)
}
