package ledger

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	Create(ctx context.Context, ownerID string, req CreateLedgerRequest) (*Ledger, error)
	GetByID(ctx context.Context, id string) (*Ledger, error)
	GetUserLedgers(ctx context.Context, userID string) ([]*Ledger, error)
	Update(ctx context.Context, id string, req UpdateLedgerRequest) (*Ledger, error)
	Delete(ctx context.Context, id string) error

	GenerateInviteCode(ctx context.Context, ledgerID, createdBy string) (*InviteCode, error)
	AcceptInviteCode(ctx context.Context, code, userID string) (*Ledger, error)
	GetMembers(ctx context.Context, ledgerID string) ([]*LedgerMember, error)
	RemoveMember(ctx context.Context, ledgerID, userID string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, ownerID string, req CreateLedgerRequest) (*Ledger, error) {
	ledger := &Ledger{
		OwnerID:  uuid.MustParse(ownerID),
		Name:     req.Name,
		Type:     req.Type,
		Settings: make(map[string]interface{}),
	}

	if err := s.repo.Create(ctx, ledger); err != nil {
		return nil, err
	}

	// Add owner as a member automatically
	if ledger.Type == LedgerTypeShared {
		member := &LedgerMember{
			LedgerID: ledger.ID,
			UserID:   ledger.OwnerID,
			Role:     RoleOwner,
		}
		_ = s.repo.AddMember(ctx, member)
	}

	return ledger, nil
}

func (s *service) GetByID(ctx context.Context, id string) (*Ledger, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *service) GetUserLedgers(ctx context.Context, userID string) ([]*Ledger, error) {
	return s.repo.GetUserLedgers(ctx, userID)
}

func (s *service) Update(ctx context.Context, id string, req UpdateLedgerRequest) (*Ledger, error) {
	ledger, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		ledger.Name = *req.Name
	}
	if req.Settings != nil {
		ledger.Settings = req.Settings
	}

	if err := s.repo.Update(ctx, ledger); err != nil {
		return nil, err
	}

	return ledger, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *service) GenerateInviteCode(ctx context.Context, ledgerID, createdBy string) (*InviteCode, error) {
	// Generate random 8-character code
	code := generateInviteCode()

	invite := &InviteCode{
		LedgerID:  uuid.MustParse(ledgerID),
		Code:      code,
		CreatedBy: uuid.MustParse(createdBy),
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour), // 7 days
	}

	if err := s.repo.CreateInviteCode(ctx, invite); err != nil {
		return nil, err
	}

	return invite, nil
}

func (s *service) AcceptInviteCode(ctx context.Context, code, userID string) (*Ledger, error) {
	invite, err := s.repo.FindInviteCode(ctx, code)
	if err != nil {
		return nil, err
	}

	// Check if already a member
	members, _ := s.repo.GetMembers(ctx, invite.LedgerID.String())
	for _, m := range members {
		if m.UserID.String() == userID {
			return nil, ErrAlreadyMember
		}
	}

	// Accept the invite
	if err := s.repo.AcceptInviteCode(ctx, code, userID); err != nil {
		return nil, err
	}

	// Add as member
	member := &LedgerMember{
		LedgerID: invite.LedgerID,
		UserID:   uuid.MustParse(userID),
		Role:     RoleMember,
	}
	_ = s.repo.AddMember(ctx, member)

	return s.repo.FindByID(ctx, invite.LedgerID.String())
}

func (s *service) GetMembers(ctx context.Context, ledgerID string) ([]*LedgerMember, error) {
	return s.repo.GetMembers(ctx, ledgerID)
}

func (s *service) RemoveMember(ctx context.Context, ledgerID, userID string) error {
	return s.repo.RemoveMember(ctx, ledgerID, userID)
}

func generateInviteCode() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)[:8]
}
