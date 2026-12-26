package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/engine"
	"app/models"
)

var (
	ErrTurnNotOpen           = errors.New("only an open turn can be locked")
	ErrTurnNotLocked         = errors.New("lock the turn before running execution phases")
	ErrTurnCannotUnlock      = errors.New("only a locked turn with no executed phases can be unlocked")
	ErrTurnPhaseNotFound     = errors.New("turn execution phase does not exist")
	ErrTurnPhaseOutOfOrder   = errors.New("previous turn execution phases must be accepted first")
	ErrTurnPhaseNotInReview  = errors.New("run this phase before reviewing, rerunning, or accepting it")
	ErrTurnPhaseCannotUnwind = errors.New("only an accepted phase can be unwound")
	ErrTurnAlreadyReleased   = errors.New("this turn has already been released")
	ErrTurnPhasesIncomplete  = errors.New("all turn execution phases must be accepted before finalizing the turn")
)

type TurnPhaseSummary struct {
	Sequence      int                    `json:"sequence"`
	Key           engine.PhaseKey        `json:"key"`
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	IsImplemented bool                   `json:"is_implemented"`
	Status        models.TurnPhaseStatus `json:"status"`
	RunCount      int                    `json:"run_count"`
	LastAction    *string                `json:"last_action"`
	ExecutedAt    *time.Time             `json:"executed_at"`
	IsCurrent     bool                   `json:"is_current"`
	CanRun        bool                   `json:"can_run"`
	CanRerun      bool                   `json:"can_rerun"`
	CanReview     bool                   `json:"can_review"`
	CanAccept     bool                   `json:"can_accept"`
	CanUnwind     bool                   `json:"can_unwind"`
}

type TurnExecutionSummary struct {
	Phases            []TurnPhaseSummary `json:"phases"`
	AcceptedCount     int                `json:"accepted_count"`
	TotalCount        int                `json:"total_count"`
	AllPhasesAccepted bool               `json:"all_phases_accepted"`
	CanLockTurn       bool               `json:"can_lock_turn"`
	CanUnlockTurn     bool               `json:"can_unlock_turn"`
	CanAcceptSet      bool               `json:"can_accept_set"`
	CanUnwindSet      bool               `json:"can_unwind_set"`
	NextTurn          *models.Turn       `json:"next_turn"`
}

func LockTurn(ctx context.Context, game *models.Game, turn *models.Turn) error {
	if turn.GameID != game.ID {
		return ErrTurnPhaseNotFound
	}
	if turn.Status != models.TurnStatusOpen {
		return ErrTurnNotOpen
	}

	now := date.Now(ctx)
	if err := model.Update(ctx, turn, db.Values{
		"status":    models.TurnStatusLocked,
		"locked_at": &now,
	}); err != nil {
		return fmt.Errorf("lock turn %d: %w", turn.Number, err)
	}

	return nil
}

func UnlockTurn(ctx context.Context, game *models.Game, turn *models.Turn) error {
	if turn.GameID != game.ID {
		return ErrTurnPhaseNotFound
	}
	if turn.Number == 0 || turn.Status != models.TurnStatusLocked {
		return ErrTurnCannotUnlock
	}

	hasExecuted, err := model.Query[models.TurnPhase]().
		WhereEq("turn_id", turn.ID).
		WhereNe("status", models.TurnPhaseStatusPending).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check executed turn phases: %w", err)
	}
	if hasExecuted {
		return ErrTurnCannotUnlock
	}

	if err := model.Update(ctx, turn, db.Values{
		"status":    models.TurnStatusOpen,
		"locked_at": nil,
	}); err != nil {
		return fmt.Errorf("unlock turn %d: %w", turn.Number, err)
	}

	return nil
}

func LoadTurnExecution(ctx context.Context, game *models.Game, turn *models.Turn) (TurnExecutionSummary, error) {
	rowsByKey, err := ensureTurnPhaseRows(ctx, turn.ID)
	if err != nil {
		return TurnExecutionSummary{}, err
	}

	defs := engine.Phases()
	isOpen := turn.Status == models.TurnStatusOpen
	isReleased := turn.Status == models.TurnStatusReleased
	canExecute := !isOpen && !isReleased

	currentIndex := -1
	acceptedCount := 0
	anyExecuted := false
	for i, def := range defs {
		row := rowsByKey[def.Key]
		if row.Status == models.TurnPhaseStatusAccepted {
			acceptedCount++
			anyExecuted = true
		} else {
			if currentIndex == -1 {
				currentIndex = i
			}
			if row.Status == models.TurnPhaseStatusReview || row.RunCount > 0 {
				anyExecuted = true
			}
		}
	}

	summaries := make([]TurnPhaseSummary, 0, len(defs))
	for i, def := range defs {
		row := rowsByKey[def.Key]
		isCurrent := canExecute && i == currentIndex
		isPending := row.Status == models.TurnPhaseStatusPending
		isReview := row.Status == models.TurnPhaseStatusReview
		isAccepted := row.Status == models.TurnPhaseStatusAccepted

		summaries = append(summaries, TurnPhaseSummary{
			Sequence:      def.Sequence,
			Key:           def.Key,
			Name:          def.Name,
			Description:   def.Description,
			IsImplemented: def.IsImplemented,
			Status:        row.Status,
			RunCount:      row.RunCount,
			LastAction:    row.LastAction,
			ExecutedAt:    row.ExecutedAt,
			IsCurrent:     isCurrent,
			CanRun:        isCurrent && isPending,
			CanRerun:      isCurrent && isReview,
			CanReview:     isCurrent && isReview,
			CanAccept:     isCurrent && isReview,
			CanUnwind:     canExecute && isAccepted,
		})
	}

	var nextTurn *models.Turn
	foundNext, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("number", turn.Number+1).
		First(ctx)
	if err == nil {
		nextTurn = &foundNext
	} else {
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return TurnExecutionSummary{}, fmt.Errorf("load next turn: %w", err)
		}
	}

	allAccepted := acceptedCount == len(defs) && len(defs) > 0

	return TurnExecutionSummary{
		Phases:            summaries,
		AcceptedCount:     acceptedCount,
		TotalCount:        len(defs),
		AllPhasesAccepted: allAccepted,
		CanLockTurn:       isOpen,
		CanUnlockTurn:     turn.Number > 0 && turn.Status == models.TurnStatusLocked && !anyExecuted,
		CanAcceptSet:      canExecute && allAccepted,
		CanUnwindSet:      canExecute && anyExecuted,
		NextTurn:          nextTurn,
	}, nil
}

func LoadTurnPhaseReview(ctx context.Context, game *models.Game, turn *models.Turn, phaseKey engine.PhaseKey) (TurnPhaseSummary, error) {
	if _, ok := engine.PhaseByKey(phaseKey); !ok {
		return TurnPhaseSummary{}, ErrTurnPhaseNotFound
	}

	summary, err := LoadTurnExecution(ctx, game, turn)
	if err != nil {
		return TurnPhaseSummary{}, err
	}

	for _, phase := range summary.Phases {
		if phase.Key == phaseKey {
			if !phase.CanReview {
				return TurnPhaseSummary{}, ErrTurnPhaseNotInReview
			}
			return phase, nil
		}
	}

	return TurnPhaseSummary{}, ErrTurnPhaseNotFound
}

func RunTurnPhaseAction(
	ctx context.Context,
	game *models.Game,
	turn *models.Turn,
	phaseKey engine.PhaseKey,
	action models.TurnPhaseAction,
) (engine.PhaseDefinition, error) {
	if turn.GameID != game.ID {
		return engine.PhaseDefinition{}, ErrTurnPhaseNotFound
	}
	if turn.Status == models.TurnStatusReleased {
		return engine.PhaseDefinition{}, ErrTurnAlreadyReleased
	}
	if turn.Status == models.TurnStatusOpen {
		return engine.PhaseDefinition{}, ErrTurnNotLocked
	}

	targetDef, ok := engine.PhaseByKey(phaseKey)
	if !ok {
		return engine.PhaseDefinition{}, ErrTurnPhaseNotFound
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		rowsByKey, err := ensureTurnPhaseRows(ctx, turn.ID)
		if err != nil {
			return err
		}

		defs := engine.Phases()
		priorAllAccepted := true
		for _, def := range defs {
			if def.Sequence >= targetDef.Sequence {
				break
			}
			if rowsByKey[def.Key].Status != models.TurnPhaseStatusAccepted {
				priorAllAccepted = false
				break
			}
		}

		targetRow := rowsByKey[targetDef.Key]
		now := date.Now(ctx)

		switch action {
		case models.TurnPhaseActionRun:
			if !priorAllAccepted || targetRow.Status != models.TurnPhaseStatusPending {
				return ErrTurnPhaseOutOfOrder
			}

			if err := executeTurnPhase(ctx, game, turn, targetDef.Key); err != nil {
				return err
			}

			lastAction := string(models.TurnPhaseActionRun)
			if err := model.Update(ctx, &targetRow, db.Values{
				"status":      models.TurnPhaseStatusReview,
				"run_count":   targetRow.RunCount + 1,
				"last_action": &lastAction,
				"executed_at": &now,
			}); err != nil {
				return fmt.Errorf("run turn phase %s: %w", targetDef.Key, err)
			}

			if turn.Status != models.TurnStatusRunning {
				if err := model.Update(ctx, turn, db.Values{"status": models.TurnStatusRunning}); err != nil {
					return fmt.Errorf("mark turn running: %w", err)
				}
			}

		case models.TurnPhaseActionRerun:
			if !priorAllAccepted || targetRow.Status != models.TurnPhaseStatusReview {
				return ErrTurnPhaseNotInReview
			}

			if err := unwindTurnPhase(ctx, game, turn, targetDef.Key); err != nil {
				return err
			}
			if err := executeTurnPhase(ctx, game, turn, targetDef.Key); err != nil {
				return err
			}

			lastAction := string(models.TurnPhaseActionRerun)
			if err := model.Update(ctx, &targetRow, db.Values{
				"status":      models.TurnPhaseStatusReview,
				"run_count":   targetRow.RunCount + 1,
				"last_action": &lastAction,
				"executed_at": &now,
			}); err != nil {
				return fmt.Errorf("rerun turn phase %s: %w", targetDef.Key, err)
			}

		case models.TurnPhaseActionAccept:
			if !priorAllAccepted || targetRow.Status != models.TurnPhaseStatusReview {
				return ErrTurnPhaseNotInReview
			}

			lastAction := string(models.TurnPhaseActionAccept)
			if err := model.Update(ctx, &targetRow, db.Values{
				"status":      models.TurnPhaseStatusAccepted,
				"last_action": &lastAction,
			}); err != nil {
				return fmt.Errorf("accept turn phase %s: %w", targetDef.Key, err)
			}
			rowsByKey[targetDef.Key] = targetRow

			allAccepted := true
			for _, def := range defs {
				if rowsByKey[def.Key].Status != models.TurnPhaseStatusAccepted {
					allAccepted = false
					break
				}
			}

			nextStatus := models.TurnStatusRunning
			if allAccepted {
				nextStatus = models.TurnStatusReview
			}
			if turn.Status != nextStatus {
				if err := model.Update(ctx, turn, db.Values{"status": nextStatus}); err != nil {
					return fmt.Errorf("update turn status: %w", err)
				}
			}

		case models.TurnPhaseActionUnwind:
			if targetRow.Status != models.TurnPhaseStatusAccepted {
				return ErrTurnPhaseCannotUnwind
			}

			unwoundAction := string(models.TurnPhaseActionUnwind)
			for i := len(defs) - 1; i >= 0; i-- {
				def := defs[i]
				if def.Sequence < targetDef.Sequence {
					break
				}
				row := rowsByKey[def.Key]
				if row.Status == models.TurnPhaseStatusPending && row.RunCount == 0 && row.ExecutedAt == nil && def.Sequence > targetDef.Sequence {
					continue
				}
				if row.Status != models.TurnPhaseStatusPending || row.RunCount > 0 {
					if err := unwindTurnPhase(ctx, game, turn, def.Key); err != nil {
						return err
					}
				}
				var lastAction *string
				if def.Sequence == targetDef.Sequence {
					lastAction = &unwoundAction
				}
				if err := model.Update(ctx, &row, db.Values{
					"status":      models.TurnPhaseStatusPending,
					"run_count":   0,
					"last_action": lastAction,
					"executed_at": nil,
				}); err != nil {
					return fmt.Errorf("unwind turn phase %s: %w", def.Key, err)
				}
				rowsByKey[def.Key] = row
			}

			anyAccepted := false
			for _, def := range defs {
				if rowsByKey[def.Key].Status == models.TurnPhaseStatusAccepted {
					anyAccepted = true
					break
				}
			}
			nextStatus := models.TurnStatusLocked
			if anyAccepted {
				nextStatus = models.TurnStatusRunning
			}
			if turn.Status != nextStatus {
				if err := model.Update(ctx, turn, db.Values{"status": nextStatus}); err != nil {
					return fmt.Errorf("update turn status after unwind: %w", err)
				}
			}
		}

		return nil
	})
	if err != nil {
		return engine.PhaseDefinition{}, err
	}

	return targetDef, nil
}

func AcceptTurnExecution(ctx context.Context, game *models.Game, turn *models.Turn) (models.Turn, error) {
	if turn.GameID != game.ID {
		return models.Turn{}, ErrTurnPhaseNotFound
	}
	if turn.Status == models.TurnStatusReleased {
		return models.Turn{}, ErrTurnAlreadyReleased
	}
	if turn.Status == models.TurnStatusOpen {
		return models.Turn{}, ErrTurnNotLocked
	}

	rowsByKey, err := ensureTurnPhaseRows(ctx, turn.ID)
	if err != nil {
		return models.Turn{}, err
	}
	for _, def := range engine.Phases() {
		if rowsByKey[def.Key].Status != models.TurnPhaseStatusAccepted {
			return models.Turn{}, ErrTurnPhasesIncomplete
		}
	}

	seed1, err := models.RandomSeed()
	if err != nil {
		return models.Turn{}, err
	}
	seed2, err := models.RandomSeed()
	if err != nil {
		return models.Turn{}, err
	}

	now := date.Now(ctx)
	var nextTurn models.Turn

	err = db.Transaction(ctx, func(ctx context.Context) error {
		updates := db.Values{
			"status":      models.TurnStatusReleased,
			"released_at": &now,
		}
		if turn.LockedAt == nil {
			updates["locked_at"] = &now
		}
		if err := model.Update(ctx, turn, updates); err != nil {
			return fmt.Errorf("release turn %d: %w", turn.Number, err)
		}

		nextNumber := turn.Number + 1
		existing, err := model.Query[models.Turn]().
			WhereEq("game_id", game.ID).
			WhereEq("number", nextNumber).
			First(ctx)
		if err == nil {
			nextTurn = existing
			return nil
		}
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return fmt.Errorf("check next turn %d: %w", nextNumber, err)
		}

		nextTurn = models.Turn{
			GameID: game.ID,
			Number: nextNumber,
			Status: models.TurnStatusOpen,
			Seed1:  seed1,
			Seed2:  seed2,
		}
		if err := model.Create(ctx, &nextTurn); err != nil {
			return fmt.Errorf("create turn %d: %w", nextNumber, err)
		}

		return nil
	})
	if err != nil {
		return models.Turn{}, err
	}

	return nextTurn, nil
}

func UnwindTurnExecution(ctx context.Context, game *models.Game, turn *models.Turn) error {
	if turn.GameID != game.ID {
		return ErrTurnPhaseNotFound
	}
	if turn.Status == models.TurnStatusReleased {
		return ErrTurnAlreadyReleased
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		rowsByKey, err := ensureTurnPhaseRows(ctx, turn.ID)
		if err != nil {
			return err
		}

		unwoundAction := string(models.TurnPhaseActionUnwind)
		defs := engine.Phases()
		for i := len(defs) - 1; i >= 0; i-- {
			def := defs[i]
			row := rowsByKey[def.Key]
			if row.Status == models.TurnPhaseStatusPending && row.RunCount == 0 && row.ExecutedAt == nil {
				continue
			}
			if row.Status != models.TurnPhaseStatusPending || row.RunCount > 0 {
				if err := unwindTurnPhase(ctx, game, turn, def.Key); err != nil {
					return err
				}
			}
			if err := model.Update(ctx, &row, db.Values{
				"status":      models.TurnPhaseStatusPending,
				"run_count":   0,
				"last_action": &unwoundAction,
				"executed_at": nil,
			}); err != nil {
				return fmt.Errorf("unwind turn phase %s: %w", def.Key, err)
			}
		}

		if turn.Status == models.TurnStatusReview || turn.Status == models.TurnStatusRunning {
			if err := model.Update(ctx, turn, db.Values{
				"status": models.TurnStatusLocked,
			}); err != nil {
				return fmt.Errorf("reset turn status after full unwind: %w", err)
			}
		}

		return nil
	})
}

func ensureTurnPhaseRows(ctx context.Context, turnID int64) (map[engine.PhaseKey]models.TurnPhase, error) {
	existing, err := model.Query[models.TurnPhase]().
		WhereEq("turn_id", turnID).
		OrderBy("sequence").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load turn phases: %w", err)
	}

	rowsByKey := make(map[engine.PhaseKey]models.TurnPhase, len(existing))
	for _, row := range existing {
		rowsByKey[engine.PhaseKey(row.PhaseKey)] = row
	}

	for _, def := range engine.Phases() {
		if row, ok := rowsByKey[def.Key]; ok {
			if row.Sequence != def.Sequence {
				if err := model.Update(ctx, &row, db.Values{"sequence": def.Sequence}); err != nil {
					return nil, fmt.Errorf("sync turn phase sequence %s: %w", def.Key, err)
				}
				rowsByKey[def.Key] = row
			}
			continue
		}

		row := models.TurnPhase{
			TurnID:   turnID,
			PhaseKey: string(def.Key),
			Sequence: def.Sequence,
			Status:   models.TurnPhaseStatusPending,
			RunCount: 0,
		}
		if err := model.Create(ctx, &row); err != nil {
			return nil, fmt.Errorf("create turn phase %s: %w", def.Key, err)
		}
		rowsByKey[def.Key] = row
	}

	return rowsByKey, nil
}

func executeTurnPhase(ctx context.Context, game *models.Game, turn *models.Turn, phaseKey engine.PhaseKey) error {
	switch phaseKey {
	case engine.PhaseFarmingProduction:
		return ExecuteFarmingProduction(ctx, game, turn)
	case engine.PhasePassiveSurveyProbes:
		return ExecutePassiveSurveyProbes(ctx, game, turn)
	default:
		return nil
	}
}

func unwindTurnPhase(ctx context.Context, game *models.Game, turn *models.Turn, phaseKey engine.PhaseKey) error {
	return UnwindPhaseEvents(ctx, turn, phaseKey)
}
