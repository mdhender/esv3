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

const MaxPlayersPerSpecies = 25

var (
	ErrInvalidStageTransition      = errors.New("game cannot advance to the requested stage")
	ErrSpeciesMissingTemplate      = errors.New("every species must have a nation asset template assigned before accepting players")
	ErrNationMissingTemplate       = errors.New("every nation must have a nation asset template assigned before starting the game")
	ErrSpeciesNotFound             = errors.New("selected species does not exist in this game")
	ErrSpeciesFull                 = errors.New("selected species already has the maximum number of players")
	ErrNotAGamemaster              = errors.New("selected user does not have the gamemaster role")
	ErrGamemasterAlreadyAdded      = errors.New("user is already an active gamemaster for this game")
	ErrLastActiveGamemaster        = errors.New("a game must retain at least one active gamemaster")
	ErrGameArchived                = errors.New("invitations cannot be sent for an archived game")
	ErrGameNotAcceptingInvitations = errors.New("invitations are closed once the game is running")
	ErrAdminCannotPlay             = errors.New("administrators are not allowed to play in games")
	ErrAlreadyPlayer               = errors.New("user is already an active player in this game")
	ErrPendingInvitation           = errors.New("user already has a pending invitation to this game")
	ErrInvitationNotPending        = errors.New("only pending invitations may be revoked")
	ErrInvitationClosed            = errors.New("this invitation is no longer pending")
	ErrInvitationExpired           = errors.New("this invitation has expired")
)

func CreateGame(ctx context.Context, creator *models.User, title string, description *string) (models.Game, error) {
	var game models.Game

	err := db.Transaction(ctx, func(ctx context.Context) error {
		game = models.Game{
			Title:       title,
			Description: description,
			Stage:       models.GameStageSetup,
			Seed1:       models.DefaultGameSeed1,
			Seed2:       models.DefaultGameSeed2,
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

		if _, err := EnsureGameItemTypes(ctx, game.ID); err != nil {
			return fmt.Errorf("seed game item types: %w", err)
		}

		return nil
	})
	if err != nil {
		return models.Game{}, err
	}

	return game, nil
}

func SetGameDefaultTemplate(ctx context.Context, game *models.Game, templateID *int64) error {
	if !game.CanEditTemplates() {
		return ErrTemplatesFrozen
	}
	if templateID != nil {
		exists, err := model.Query[models.NationAssetTemplate]().
			WhereEq("id", *templateID).
			Exists(ctx)
		if err != nil {
			return fmt.Errorf("check nation asset template: %w", err)
		}
		if !exists {
			return ErrTemplateNotFound
		}
	}

	if err := model.Update(ctx, game, db.Values{
		"default_nation_asset_template_id": templateID,
	}); err != nil {
		return fmt.Errorf("update game default template: %w", err)
	}

	return nil
}

func AdvanceGameStage(ctx context.Context, game *models.Game, next models.GameStage) error {
	if !game.CanAdvanceTo(next) {
		return ErrInvalidStageTransition
	}

	if next == models.GameStageAcceptingPlayers {
		species, err := model.Query[models.Species]().
			WhereEq("game_id", game.ID).
			Get(ctx)
		if err != nil {
			return fmt.Errorf("load game species: %w", err)
		}
		for _, sp := range species {
			if sp.NationAssetTemplateID == nil && game.DefaultNationAssetTemplateID == nil {
				return ErrSpeciesMissingTemplate
			}
		}
	}

	if next == models.GameStageRunning {
		pendingCount, err := CountPendingGameInvitations(ctx, game.ID)
		if err != nil {
			return err
		}
		if pendingCount > 0 {
			return ErrPendingInvitationsExist
		}

		nations, err := model.Query[models.Nation]().
			WhereEq("game_id", game.ID).
			OrderBy("number").
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return fmt.Errorf("load game nations: %w", err)
		}
		if len(nations) == 0 {
			return ErrNoNations
		}

		for _, n := range nations {
			if n.NationAssetTemplateID == nil {
				return ErrNationMissingTemplate
			}
		}

		turn0, err := model.Query[models.Turn]().
			WhereEq("game_id", game.ID).
			WhereEq("number", 0).
			First(ctx)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return ErrTurn0NotPrepared
			}
			return fmt.Errorf("load turn 0: %w", err)
		}

		orderSetCount, err := model.Query[models.OrderSet]().
			WhereEq("turn_id", turn0.ID).
			Count(ctx)
		if err != nil {
			return fmt.Errorf("count turn 0 order sets: %w", err)
		}
		if orderSetCount < len(nations) {
			return ErrTurn0NotPrepared
		}

		return db.Transaction(ctx, func(ctx context.Context) error {
			if err := executeTurnOrdersInTx(ctx, game, &turn0); err != nil {
				return err
			}

			values := db.Values{
				"stage":      next,
				"started_at": date.Now(ctx),
			}
			if err := model.Update(ctx, game, values); err != nil {
				return fmt.Errorf("advance game stage: %w", err)
			}

			return nil
		})
	}

	values := db.Values{"stage": next}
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

func SetGameGamemasterActive(ctx context.Context, actor *models.User, game *models.Game, gm *models.GameGamemaster, active bool) error {
	if !active && gm.IsActive && !actor.IsAdmin {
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
	if game.Stage == models.GameStageRunning {
		return models.GameInvitation{}, ErrGameNotAcceptingInvitations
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

func CountPendingGameInvitations(ctx context.Context, gameID int64) (int, error) {
	now := date.Now(ctx)
	count, err := model.Query[models.GameInvitation]().
		WhereEq("game_id", gameID).
		WhereEq("status", models.GameInvitationPending).
		WhereGt("expires_at", now).
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count pending game invitations: %w", err)
	}

	return count, nil
}

func RevokePendingGameInvitations(ctx context.Context, game *models.Game) (int64, error) {
	pending, err := model.Query[models.GameInvitation]().
		WhereEq("game_id", game.ID).
		WhereEq("status", models.GameInvitationPending).
		Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("load pending game invitations: %w", err)
	}
	if len(pending) == 0 {
		return 0, nil
	}

	now := date.Now(ctx)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for i := range pending {
			if err := model.Update(ctx, &pending[i], db.Values{
				"status":       models.GameInvitationRevoked,
				"responded_at": &now,
			}); err != nil {
				return fmt.Errorf("revoke game invitation %d: %w", pending[i].ID, err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	return int64(len(pending)), nil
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

func AcceptGameInvitation(
	ctx context.Context,
	invitation *models.GameInvitation,
	speciesNumber int64,
	nationName string,
) (models.Player, models.Nation, error) {
	if invitation.Status != models.GameInvitationPending {
		return models.Player{}, models.Nation{}, ErrInvitationClosed
	}

	now := date.Now(ctx)
	if !now.Before(invitation.ExpiresAt) {
		return models.Player{}, models.Nation{}, ErrInvitationExpired
	}

	game, err := model.Find[models.Game](ctx, invitation.GameID)
	if err != nil {
		return models.Player{}, models.Nation{}, fmt.Errorf("load invited game: %w", err)
	}
	if game.Stage == models.GameStageArchived {
		return models.Player{}, models.Nation{}, ErrGameArchived
	}
	if game.Stage == models.GameStageRunning {
		return models.Player{}, models.Nation{}, ErrGameNotAcceptingInvitations
	}

	var player models.Player
	var nation models.Nation
	err = db.Transaction(ctx, func(ctx context.Context) error {
		species, err := model.Query[models.Species]().
			WhereEq("game_id", game.ID).
			WhereEq("number", speciesNumber).
			First(ctx)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return ErrSpeciesNotFound
			}
			return fmt.Errorf("load selected species: %w", err)
		}

		speciesNationCount, err := model.Query[models.Nation]().
			WhereEq("species_id", species.ID).
			Count(ctx)
		if err != nil {
			return fmt.Errorf("count species nations: %w", err)
		}
		if speciesNationCount >= MaxPlayersPerSpecies {
			return ErrSpeciesFull
		}

		existing, err := model.Query[models.Player]().
			WhereEq("game_id", invitation.GameID).
			WhereEq("user_id", invitation.UserID).
			First(ctx)
		if err == nil {
			if !existing.IsActive {
				if err := model.Update(ctx, &existing, db.Values{"is_active": true}); err != nil {
					return fmt.Errorf("reactivate player: %w", err)
				}
			}
			player = existing
		} else {
			var notFound *db.NotFoundError
			if !errors.As(err, &notFound) {
				return fmt.Errorf("check existing player: %w", err)
			}

			player = models.Player{
				GameID:   invitation.GameID,
				UserID:   invitation.UserID,
				IsActive: true,
			}
			if err := model.Create(ctx, &player); err != nil {
				return fmt.Errorf("create player: %w", err)
			}
		}

		nextNationNumber := int64(1)
		latestNation, err := model.Query[models.Nation]().
			WhereEq("game_id", game.ID).
			OrderByDesc("number").
			First(ctx)
		if err == nil {
			nextNationNumber = latestNation.Number + 1
		} else {
			var notFound *db.NotFoundError
			if !errors.As(err, &notFound) {
				return fmt.Errorf("determine next nation number: %w", err)
			}
		}

		var assignedTemplateID *int64
		if species.NationAssetTemplateID != nil {
			id := *species.NationAssetTemplateID
			assignedTemplateID = &id
		} else if game.DefaultNationAssetTemplateID != nil {
			id := *game.DefaultNationAssetTemplateID
			assignedTemplateID = &id
		}

		nation = models.Nation{
			GameID:                game.ID,
			SpeciesID:             species.ID,
			Number:                nextNationNumber,
			Name:                  nationName,
			HomePlanetID:          species.HomePlanetID,
			NationAssetTemplateID: assignedTemplateID,
		}
		if nation.Name == "" {
			nation.Name = nation.DefaultName()
		}
		if err := model.Create(ctx, &nation); err != nil {
			return fmt.Errorf("create nation for joining player: %w", err)
		}

		assignment := models.NationAssignment{
			NationID:  nation.ID,
			PlayerID:  player.ID,
			StartTurn: 0,
		}
		if err := model.Create(ctx, &assignment); err != nil {
			return fmt.Errorf("assign nation to joining player: %w", err)
		}

		if err := model.Update(ctx, invitation, db.Values{
			"status":       models.GameInvitationAccepted,
			"responded_at": &now,
		}); err != nil {
			return fmt.Errorf("accept game invitation: %w", err)
		}

		return nil
	})
	if err != nil {
		return models.Player{}, models.Nation{}, err
	}

	return player, nation, nil
}

func DeclineGameInvitation(ctx context.Context, invitation *models.GameInvitation) error {
	if invitation.Status != models.GameInvitationPending {
		return ErrInvitationClosed
	}

	now := date.Now(ctx)
	if !now.Before(invitation.ExpiresAt) {
		return ErrInvitationExpired
	}

	if err := model.Update(ctx, invitation, db.Values{
		"status":       models.GameInvitationDeclined,
		"responded_at": &now,
	}); err != nil {
		return fmt.Errorf("decline game invitation: %w", err)
	}

	return nil
}
