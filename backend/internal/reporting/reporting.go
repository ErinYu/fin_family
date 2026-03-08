package reporting

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

type Service interface {
	GetIncomeExpenseSummary(ctx context.Context, ledgerID, startDate, endDate string) (*IncomeExpenseSummary, error)
	GetCategoryBreakdown(ctx context.Context, ledgerID, startDate, endDate string) ([]*CategoryBreakdown, error)
	GetMonthlyTrends(ctx context.Context, ledgerID string, months int) ([]*MonthlyTrend, error)
}

type PostgresService struct {
	db *sqlx.DB
}

func NewPostgresService(db *sqlx.DB) Service {
	return &PostgresService{db: db}
}

type IncomeExpenseSummary struct {
	TotalIncome  decimal.Decimal `json:"total_income"`
	TotalExpense decimal.Decimal `json:"total_expense"`
	NetIncome    decimal.Decimal `json:"net_income"`
	TransactionCount int         `json:"transaction_count"`
}

type CategoryBreakdown struct {
	CategoryID   *string         `json:"category_id,omitempty"`
	CategoryName string          `json:"category_name"`
	Amount       decimal.Decimal `json:"amount"`
	Percentage   decimal.Decimal `json:"percentage"`
	TransactionCount int         `json:"transaction_count"`
}

type MonthlyTrend struct {
	Month        string          `json:"month"`
	Income       decimal.Decimal `json:"income"`
	Expense      decimal.Decimal `json:"expense"`
	NetIncome    decimal.Decimal `json:"net_income"`
	TransactionCount int         `json:"transaction_count"`
}

func (s *PostgresService) GetIncomeExpenseSummary(ctx context.Context, ledgerID, startDate, endDate string) (*IncomeExpenseSummary, error) {
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) as total_income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as total_expense,
			COALESCE(COUNT(*), 0) as transaction_count
		FROM transactions
		WHERE ledger_id = $1
			AND occurred_at >= $2
			AND occurred_at <= $3
	`

	var summary IncomeExpenseSummary
	err := s.db.GetContext(ctx, &summary, query, ledgerID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get income expense summary: %w", err)
	}

	summary.NetIncome = summary.TotalIncome.Sub(summary.TotalExpense)
	return &summary, nil
}

func (s *PostgresService) GetCategoryBreakdown(ctx context.Context, ledgerID, startDate, endDate string) ([]*CategoryBreakdown, error) {
	query := `
		SELECT
			c.id as category_id,
			COALESCE(c.name, 'Uncategorized') as category_name,
			COALESCE(SUM(t.amount), 0) as amount,
			COALESCE(COUNT(*), 0) as transaction_count
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id
		WHERE t.ledger_id = $1
			AND t.type = 'expense'
			AND t.occurred_at >= $2
			AND t.occurred_at <= $3
		GROUP BY c.id, c.name
		ORDER BY amount DESC
	`

	var breakdowns []*CategoryBreakdown
	err := s.db.SelectContext(ctx, &breakdowns, query, ledgerID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get category breakdown: %w", err)
	}

	// Calculate percentages
	var totalAmount decimal.Decimal
	for _, b := range breakdowns {
		totalAmount = totalAmount.Add(b.Amount)
	}

	for _, b := range breakdowns {
		if totalAmount.IsPositive() {
			b.Percentage = b.Amount.Div(totalAmount).Mul(decimal.NewFromInt(100))
		}
	}

	return breakdowns, nil
}

func (s *PostgresService) GetMonthlyTrends(ctx context.Context, ledgerID string, months int) ([]*MonthlyTrend, error) {
	query := `
		SELECT
			TO_CHAR(occurred_at, 'YYYY-MM') as month,
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) as income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as expense,
			COALESCE(COUNT(*), 0) as transaction_count
		FROM transactions
		WHERE ledger_id = $1
			AND occurred_at >= DATE_TRUNC('month', CURRENT_DATE - INTERVAL '1 month' * $2)
		GROUP BY TO_CHAR(occurred_at, 'YYYY-MM')
		ORDER BY month ASC
	`

	var trends []*MonthlyTrend
	err := s.db.SelectContext(ctx, &trends, query, ledgerID, months)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly trends: %w", err)
	}

	// Calculate net income for each trend
	for _, trend := range trends {
		trend.NetIncome = trend.Income.Sub(trend.Expense)
	}

	return trends, nil
}
