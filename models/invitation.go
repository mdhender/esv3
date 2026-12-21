package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Invitation struct {
	model.Model

	ID         int64      `json:"id"`
	Email      string     `json:"email"`
	InvitedBy  int64      `json:"invited_by"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Inviter *User `json:"inviter,omitzero" model:"belongs_to,foreign_key=invited_by"`
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (i Invitation) IsPending(now time.Time) bool {
	return i.AcceptedAt == nil && now.Before(i.ExpiresAt)
}

func (i Invitation) MatchesEmail(email string) bool {
	return NormalizeEmail(email) == NormalizeEmail(i.Email)
}

type GameInvitationStatus string

const (
	GameInvitationPending  GameInvitationStatus = "pending"
	GameInvitationAccepted GameInvitationStatus = "accepted"
	GameInvitationDeclined GameInvitationStatus = "declined"
	GameInvitationRevoked  GameInvitationStatus = "revoked"
)

type GameInvitation struct {
	model.Model

	ID          int64                `json:"id"`
	GameID      int64                `json:"game_id"`
	UserID      int64                `json:"user_id"`
	InvitedBy   int64                `json:"invited_by"`
	Status      GameInvitationStatus `json:"status" db:",default"`
	ExpiresAt   time.Time            `json:"expires_at"`
	RespondedAt *time.Time           `json:"responded_at"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`

	Game    *Game `json:"game,omitzero" model:"belongs_to"`
	User    *User `json:"user,omitzero" model:"belongs_to"`
	Inviter *User `json:"inviter,omitzero" model:"belongs_to,foreign_key=invited_by"`
}

func (g GameInvitation) IsPending(now time.Time) bool {
	return g.Status == GameInvitationPending && now.Before(g.ExpiresAt)
}

func RespondToGameInvitation(invitation *GameInvitation) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.IsAdmin {
			return auth.Deny("Administrators are not allowed to play in games.")
		}
		if invitation.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
