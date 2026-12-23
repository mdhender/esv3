package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/engine"
	"app/models"
	"app/tests"
)

func TestGamemasterTurnExecutionPhasesAndFinalization(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	otherGM := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	player := client.Create(factories.User)

	client.ActingAs(&gm).
		Post("/gamemaster/games", url.Values{"title": {"Engine Test Campaign"}})

	game, err := model.Query[models.Game]().WhereEq("title", "Engine Test Campaign").First(client.Context())
	if err != nil {
		t.Fatalf("load game: %v", err)
	}

	turn1 := models.Turn{
		GameID: game.ID,
		Number: 1,
		Status: models.TurnStatusOpen,
		Seed1:  models.DefaultGameSeed1,
		Seed2:  models.DefaultGameSeed2,
	}
	if err := model.Create(client.Context(), &turn1); err != nil {
		t.Fatalf("create turn 1: %v", err)
	}

	execURL := fmt.Sprintf("/gamemaster/games/%d/turns/%d/execution", game.ID, turn1.ID)
	lockURL := fmt.Sprintf("/gamemaster/games/%d/turns/%d/lock", game.ID, turn1.ID)
	phaseURL := func(key engine.PhaseKey) string {
		return fmt.Sprintf("%s/phases/%s", execURL, key)
	}

	// Non-assigned GM and regular player cannot access execution screen.
	client.ActingAs(&otherGM).Get(execURL).AssertStatus(http.StatusNotFound)
	client.ActingAs(&player).Get(execURL).AssertStatus(http.StatusForbidden)

	phases := engine.Phases()
	if len(phases) != 25 {
		t.Fatalf("expected 25 engine phases, got %d", len(phases))
	}
	if phases[0].Key != engine.PhaseFarmingProduction || phases[1].Key != engine.PhaseMiningProduction || phases[2].Key != engine.PhaseManufacturingProduction {
		t.Fatalf("expected production phases first, got %s, %s, %s", phases[0].Key, phases[1].Key, phases[2].Key)
	}
	if phases[23].Key != engine.PhaseDemographicChanges || phases[23].Name != "Demographic Changes" {
		t.Fatalf("expected phase 24 to be Demographic Changes, got key=%s name=%q", phases[23].Key, phases[23].Name)
	}

	// While Turn 1 is Open, all phase controls are locked behind Lock Turn.
	client.ActingAs(&gm).
		Get(execURL).
		AssertStatus(http.StatusOK).
		AssertInertia("Gamemaster/Turns/Execution").
		AssertProp("accepted_count", 0).
		AssertProp("total_count", 25).
		AssertProp("all_phases_accepted", false).
		AssertProp("can_lock_turn", true).
		AssertProp("can_unlock_turn", false).
		AssertProp("can_accept_set", false).
		AssertProp("can_unwind_set", false)

	// Cannot run Phase 1 while turn is still Open.
	client.ActingAs(&gm).
		From(execURL).
		Patch(phaseURL(engine.PhaseFarmingProduction), url.Values{"action": {"run"}}).
		AssertRedirectBackWithErrors("phase")

	// Lock Turn 1, verify Unlock Turn is available, unlock and re-lock.
	client.ActingAs(&gm).Post(lockURL, nil).AssertRedirect(execURL)
	client.ActingAs(&gm).
		Get(execURL).
		AssertStatus(http.StatusOK).
		AssertProp("can_lock_turn", false).
		AssertProp("can_unlock_turn", true)

	client.ActingAs(&gm).Delete(lockURL).AssertRedirect(execURL)
	client.Refresh(&turn1)
	if turn1.Status != models.TurnStatusOpen {
		t.Fatalf("expected turn 1 open after unlock, got %s", turn1.Status)
	}

	client.ActingAs(&gm).Post(lockURL, nil).AssertRedirect(execURL)
	client.Refresh(&turn1)
	if turn1.Status != models.TurnStatusLocked {
		t.Fatalf("expected turn 1 locked, got %s", turn1.Status)
	}

	// Cannot run Phase 2 out of order, nor accept/rerun/unwind Phase 1 before running it.
	client.ActingAs(&gm).
		From(execURL).
		Patch(phaseURL(engine.PhaseMiningProduction), url.Values{"action": {"run"}}).
		AssertRedirectBackWithErrors("phase")
	client.ActingAs(&gm).
		From(execURL).
		Patch(phaseURL(engine.PhaseFarmingProduction), url.Values{"action": {"accept"}}).
		AssertRedirectBackWithErrors("phase")
	client.ActingAs(&gm).
		From(execURL).
		Patch(phaseURL(engine.PhaseFarmingProduction), url.Values{"action": {"rerun"}}).
		AssertRedirectBackWithErrors("phase")
	client.ActingAs(&gm).
		From(execURL).
		Patch(phaseURL(engine.PhaseFarmingProduction), url.Values{"action": {"unwind"}}).
		AssertRedirectBackWithErrors("phase")

	// Review screen redirects back to execution while phase is still pending.
	client.ActingAs(&gm).
		Get(phaseURL(engine.PhaseFarmingProduction)).
		AssertRedirect(execURL)

	// Accepting entire set before all phases complete is rejected.
	client.ActingAs(&gm).
		From(execURL).
		Post(execURL, nil).
		AssertRedirectBackWithErrors("execution")

	// Run Phase 1 -> enters review status, increments run_count, disables Unlock Turn.
	client.ActingAs(&gm).
		Patch(phaseURL(engine.PhaseFarmingProduction), url.Values{"action": {"run"}}).
		AssertRedirect(execURL)

	farmingRow, err := model.Query[models.TurnPhase]().
		WhereEq("turn_id", turn1.ID).
		WhereEq("phase_key", string(engine.PhaseFarmingProduction)).
		First(client.Context())
	if err != nil {
		t.Fatalf("load farming production phase: %v", err)
	}
	if farmingRow.Status != models.TurnPhaseStatusReview || farmingRow.RunCount != 1 {
		t.Fatalf("expected farming production phase review with run_count=1, got status=%s run_count=%d", farmingRow.Status, farmingRow.RunCount)
	}

	// Review page is now accessible.
	client.ActingAs(&gm).
		Get(phaseURL(engine.PhaseFarmingProduction)).
		AssertStatus(http.StatusOK).
		AssertInertia("Gamemaster/Turns/PhaseReview")

	// Rerun Phase 1 from Review page stays on Review page and increments run_count.
	client.ActingAs(&gm).
		Patch(phaseURL(engine.PhaseFarmingProduction), url.Values{
			"action":    {"rerun"},
			"return_to": {"review"},
		}).
		AssertRedirect(phaseURL(engine.PhaseFarmingProduction))

	client.Refresh(&farmingRow)
	if farmingRow.Status != models.TurnPhaseStatusReview || farmingRow.RunCount != 2 {
		t.Fatalf("expected farming production phase review with run_count=2 after rerun, got status=%s run_count=%d", farmingRow.Status, farmingRow.RunCount)
	}

	// Cannot unwind Phase 1 while it is still in review (only accepted phases can be unwound).
	client.ActingAs(&gm).
		From(execURL).
		Patch(phaseURL(engine.PhaseFarmingProduction), url.Values{"action": {"unwind"}}).
		AssertRedirectBackWithErrors("phase")

	// Accept Phase 1 -> unlocks Phase 2. Run & Accept Phase 2.
	client.ActingAs(&gm).
		Patch(phaseURL(engine.PhaseFarmingProduction), url.Values{"action": {"accept"}}).
		AssertRedirect(execURL)
	client.ActingAs(&gm).
		Patch(phaseURL(engine.PhaseMiningProduction), url.Values{"action": {"run"}}).
		AssertRedirect(execURL)
	client.ActingAs(&gm).
		Patch(phaseURL(engine.PhaseMiningProduction), url.Values{"action": {"accept"}}).
		AssertRedirect(execURL)

	// Unwind Phase 1: resets both Phase 1 and Phase 2 back to pending and moves turn back to locked.
	client.ActingAs(&gm).
		Patch(phaseURL(engine.PhaseFarmingProduction), url.Values{"action": {"unwind"}}).
		AssertRedirect(execURL)

	client.ActingAs(&gm).
		Get(execURL).
		AssertStatus(http.StatusOK).
		AssertProp("accepted_count", 0).
		AssertProp("all_phases_accepted", false).
		AssertProp("can_unlock_turn", true)

	// Run and Accept all 25 phases in sequence.
	for _, p := range phases {
		client.ActingAs(&gm).
			Patch(phaseURL(p.Key), url.Values{"action": {"run"}}).
			AssertRedirect(execURL)
		client.ActingAs(&gm).
			Patch(phaseURL(p.Key), url.Values{"action": {"accept"}}).
			AssertRedirect(execURL)
	}

	client.ActingAs(&gm).
		Get(execURL).
		AssertStatus(http.StatusOK).
		AssertProp("accepted_count", 25).
		AssertProp("all_phases_accepted", true).
		AssertProp("can_accept_set", true).
		AssertProp("can_unwind_set", true)

	client.Refresh(&turn1)
	if turn1.Status != models.TurnStatusReview {
		t.Fatalf("expected turn 1 in review after all phases accepted, got %s", turn1.Status)
	}

	// Unwind entire set resets all phases to pending and moves turn back to locked.
	client.ActingAs(&gm).
		Delete(execURL).
		AssertRedirect(execURL)

	client.ActingAs(&gm).
		Get(execURL).
		AssertStatus(http.StatusOK).
		AssertProp("accepted_count", 0).
		AssertProp("all_phases_accepted", false).
		AssertProp("can_accept_set", false).
		AssertProp("can_unlock_turn", true)

	client.Refresh(&turn1)
	if turn1.Status != models.TurnStatusLocked {
		t.Fatalf("expected turn 1 locked after full unwind, got %s", turn1.Status)
	}

	// Re-run and accept all 25 phases, then accept the entire set to close Turn 1 and open Turn 2.
	for _, p := range phases {
		client.ActingAs(&gm).
			Patch(phaseURL(p.Key), url.Values{"action": {"run"}}).
			AssertRedirect(execURL)
		client.ActingAs(&gm).
			Patch(phaseURL(p.Key), url.Values{"action": {"accept"}}).
			AssertRedirect(execURL)
	}

	client.ActingAs(&gm).
		Post(execURL, nil).
		AssertRedirect(execURL)

	client.Refresh(&turn1)
	if turn1.Status != models.TurnStatusReleased || turn1.ReleasedAt == nil {
		t.Fatalf("expected turn 1 released with released_at set, got status=%s released_at=%v", turn1.Status, turn1.ReleasedAt)
	}

	turn2, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("number", 2).
		First(client.Context())
	if err != nil {
		t.Fatalf("expected turn 2 to be created: %v", err)
	}
	if turn2.Status != models.TurnStatusOpen {
		t.Fatalf("expected turn 2 open, got %s", turn2.Status)
	}

	// Released turn rejects further phase edits or unwinding.
	client.ActingAs(&gm).
		From(execURL).
		Patch(phaseURL(engine.PhaseFarmingProduction), url.Values{"action": {"unwind"}}).
		AssertRedirectBackWithErrors("phase")

	client.ActingAs(&gm).
		From(execURL).
		Delete(execURL).
		AssertRedirectBackWithErrors("execution")
}
