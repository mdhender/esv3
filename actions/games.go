package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrInvalidStageTransition   = errors.New("game cannot advance to the requested stage")
	ErrNotAGamemaster           = errors.New("selected user does not have the gamemaster role")
	ErrGamemasterAlreadyAdded   = errors.New("user is already an active gamemaster for this game")
	ErrLastActiveGamemaster     = errors.New("a game must retain at least one active gamemaster")
	ErrAdminGamemasterProtected = errors.New("administrator gamemaster assignments cannot be deactivated")
	ErrGameArchived             = errors.New("invitations cannot be sent for an archived game")
	ErrAdminCannotPlay          = errors.New("administrators are not allowed to play in games")
	ErrAlreadyPlayer            = errors.New("user is already an active player in this game")
	ErrPendingInvitation        = errors.New("user already has a pending invitation to this game")
	ErrInvitationNotPending     = errors.New("only pending invitations may be revoked")
)

func CreateGame(ctx context.Context, creator *models.User, title string, description *string) (models.Game, error) {
	var game models.Game

	err := db.Transaction(ctx, func(ctx context.Context) error {
		game = models.Game{
			Title:       title,
			Description: description,
			Stage:       models.GameStageSetup,
		}
		if err := model.Create(ctx, &game); err != nil {
			return fmt.Errorf("create game: %w", err)
		}

		assignment := models.GameGamemaster{
			GameID:   game.ID,
			UserID:   creator.ID,
			IsActive: true,
		}
		if err := model.Create(ctx, &assignment); err != nil {
			return fmt.Errorf("assign creator as gamemaster: %w", err)
		}

		admins, err := model.Query[models.User]().WhereEq("is_admin", true).Get(ctx)
		if err != nil {
			return fmt.Errorf("load administrators: %w", err)
		}

		for _, admin := range admins {
			if admin.ID == creator.ID {
				continue
			}

			adminAssignment := models.GameGamemaster{
				GameID:   game.ID,
				UserID:   admin.ID,
				IsActive: true,
			}
			if err := model.Create(ctx, &adminAssignment); err != nil {
				return fmt.Errorf("assign administrator %d as gamemaster: %w", admin.ID, err)
			}
		}

		return nil
	})
	if err != nil {
		return models.Game{}, err
	}

	return game, nil
}

func AdvanceGameStage(ctx context.Context, game *models.Game, next models.GameStage) error {
	if !game.CanAdvanceTo(next) {
		return ErrInvalidStageTransition
	}

	values := db.Values{"stage": next}
	if next == models.GameStageRunning {
		values["started_at"] = date.Now(ctx)
	}

	if err := model.Update(ctx, game, values); err != nil {
		return fmt.Errorf("advance game stage: %w", err)
	}

	return nil
}

func AssignGameGamemaster(ctx context.Context, game *models.Game, target *models.User) (models.GameGamemaster, error) {
	if target.IsAdmin || !target.IsGamemaster {
		return models.GameGamemaster{}, ErrNotAGamemaster
	}

	existing, err := model.Query[models.GameGamemaster]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", target.ID).
		First(ctx)
	if err == nil {
		if existing.IsActive {
			return models.GameGamemaster{}, ErrGamemasterAlreadyAdded
		}

		if err := model.Update(ctx, &existing, db.Values{"is_active": true}); err != nil {
			return models.GameGamemaster{}, fmt.Errorf("reactivate game gamemaster: %w", err)
		}

		return existing, nil
	}
	var notFound *db.NotFoundError
	if !errors.As(err, &notFound) {
		return models.GameGamemaster{}, fmt.Errorf("check existing game gamemaster: %w", err)
	}

	assignment := models.GameGamemaster{
		GameID:   game.ID,
		UserID:   target.ID,
		IsActive: true,
	}
	if err := model.Create(ctx, &assignment); err != nil {
		return models.GameGamemaster{}, fmt.Errorf("create game gamemaster: %w", err)
	}

	return assignment, nil
}

func SetGameGamemasterActive(ctx context.Context, game *models.Game, gm *models.GameGamemaster, active bool) error {
	if !active {
		user, err := model.Find[models.User](ctx, gm.UserID)
		if err != nil {
			return fmt.Errorf("load gamemaster user: %w", err)
		}
		if user.IsAdmin {
			return ErrAdminGamemasterProtected
		}
	}

	if !active && gm.IsActive {
		otherActive, err := model.Query[models.GameGamemaster]().
			WhereEq("game_id", game.ID).
			WhereEq("is_active", true).
			WhereNe("id", gm.ID).
			Exists(ctx)
		if err != nil {
			return fmt.Errorf("check remaining active gamemasters: %w", err)
		}
		if !otherActive {
			return ErrLastActiveGamemaster
		}
	}

	if err := model.Update(ctx, gm, db.Values{"is_active": active}); err != nil {
		return fmt.Errorf("update game gamemaster active state: %w", err)
	}

	return nil
}

func InvitePlayerToGame(
	ctx context.Context,
	game *models.Game,
	target *models.User,
	inviter *models.User,
	expiresIn time.Duration,
) (models.GameInvitation, error) {
	if game.Stage == models.GameStageArchived {
		return models.GameInvitation{}, ErrGameArchived
	}
	if target.IsAdmin {
		return models.GameInvitation{}, ErrAdminCannotPlay
	}

	alreadyPlayer, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", target.ID).
		WhereEq("is_active", true).
		Exists(ctx)
	if err != nil {
		return models.GameInvitation{}, fmt.Errorf("check existing player: %w", err)
	}
	if alreadyPlayer {
		return models.GameInvitation{}, ErrAlreadyPlayer
	}

	now := date.Now(ctx)

	alreadyInvited, err := model.Query[models.GameInvitation]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", target.ID).
		WhereEq("status", models.GameInvitationPending).
		WhereGt("expires_at", now).
		Exists(ctx)
	if err != nil {
		return models.GameInvitation{}, fmt.Errorf("check pending invitation: %w", err)
	}
	if alreadyInvited {
		return models.GameInvitation{}, ErrPendingInvitation
	}

	invitation := models.GameInvitation{
		GameID:    game.ID,
		UserID:    target.ID,
		InvitedBy: inviter.ID,
		Status:    models.GameInvitationPending,
		ExpiresAt: now.Add(expiresIn),
	}
	if err := model.Create(ctx, &invitation); err != nil {
		return models.GameInvitation{}, fmt.Errorf("create game invitation: %w", err)
	}

	return invitation, nil
}

func RevokeGameInvitation(ctx context.Context, invitation *models.GameInvitation) error {
	if invitation.Status != models.GameInvitationPending {
		return ErrInvitationNotPending
	}

	now := date.Now(ctx)
	if err := model.Update(ctx, invitation, db.Values{
		"status":       models.GameInvitationRevoked,
		"responded_at": &now,
	}); err != nil {
		return fmt.Errorf("revoke game invitation: %w", err)
	}

	return nil
}
