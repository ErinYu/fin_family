package ledger

import (
	"time"

	"github.com/google/uuid"
)

type LedgerType string

const (
	LedgerTypePersonal LedgerType = "personal"
	LedgerTypeShared  LedgerType = "shared"
)

type MemberRole string

const (
	RoleOwner  MemberRole = "owner"
	RoleMember MemberRole = "member"
)

type Ledger struct {
	ID        uuid.UUID              `json:"id" db:"id"`
	OwnerID   uuid.UUID              `json:"owner_id" db:"owner_id"`
	Name      string                 `json:"name" db:"name" validate:"required,min=1,max=100"`
	Type      LedgerType             `json:"type" db:"type" validate:"required,oneof=personal shared"`
	Settings  map[string]interface{} `json:"settings,omitempty" db:"settings"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt time.Time              `json:"updated_at" db:"updated_at"`
}

type LedgerMember struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	LedgerID  uuid.UUID  `json:"ledger_id" db:"ledger_id"`
	UserID    uuid.UUID  `json:"user_id" db:"user_id"`
	Role      MemberRole `json:"role" db:"role" validate:"required,oneof=owner member"`
	JoinedAt  time.Time  `json:"joined_at" db:"joined_at"`
}

type CreateLedgerRequest struct {
	Name   string     `json:"name" validate:"required,min=1,max=100"`
	Type   LedgerType `json:"type" validate:"required,oneof=personal shared"`
}

type UpdateLedgerRequest struct {
	Name     *string                `json:"name,omitempty" validate:"omitempty,min=1,max=100"`
	Settings map[string]interface{} `json:"settings,omitempty"`
}

type InviteCode struct {
	ID        uuid.UUID `json:"id" db:"id"`
	LedgerID  uuid.UUID `json:"ledger_id" db:"ledger_id"`
	Code      string    `json:"code" db:"code"`
	CreatedBy uuid.UUID `json:"created_by" db:"created_by"`
	AcceptedBy *uuid.UUID `json:"accepted_by,omitempty" db:"accepted_by"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty" db:"accepted_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
