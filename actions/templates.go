package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/model"

	"app/engine"
	"app/models"
)

const SupportedNationTemplateVersion = 1

var (
	ErrTemplateInvalid   = errors.New("invalid nation asset template payload")
	ErrTemplateNameTaken = errors.New("a nation asset template with that name already exists")
	ErrTemplateInUse     = errors.New("cannot delete a template that is referenced by a game, species, or nation")
	ErrTemplatesFrozen   = errors.New("template choices are frozen once the game is running or archived")
	ErrTemplateNotFound  = errors.New("selected nation asset template does not exist")
)

type TemplateError struct {
	Message string
}

func (e TemplateError) Error() string {
	return e.Message
}

func (e TemplateError) Unwrap() error {
	return ErrTemplateInvalid
}

type NationTemplatePayload struct {
	Version  int              `json:"version"`
	Ships    []TemplateShip   `json:"ships,omitempty"`
	Colonies []TemplateColony `json:"colonies,omitempty"`
}

type TemplateShip struct {
	No            int64                             `json:"no"`
	TechLevel     int64                             `json:"tech_level"`
	Population    TemplatePopulation                `json:"population,omitempty"`
	Inventory     map[string]TemplateInventoryEntry `json:"inventory,omitempty"`
	FarmingGroups []TemplateFarmingGroup            `json:"farming_groups,omitempty"`
}

type TemplateColony struct {
	No            int64                             `json:"no"`
	Kind          models.EntityKind                 `json:"kind"`
	TechLevel     int64                             `json:"tech_level"`
	Population    TemplatePopulation                `json:"population,omitempty"`
	Inventory     map[string]TemplateInventoryEntry `json:"inventory,omitempty"`
	FarmingGroups []TemplateFarmingGroup            `json:"farming_groups,omitempty"`
}

type TemplatePopulation struct {
	UEM int64 `json:"uem,omitempty"`
	USK int64 `json:"usk,omitempty"`
	PRO int64 `json:"pro,omitempty"`
	SLD int64 `json:"sld,omitempty"`
}

type TemplateInventoryEntry struct {
	QtyAssembled      int64 `json:"qty_assembled,omitempty"`
	QtyStored         int64 `json:"qty_stored,omitempty"`
	QtyStoredInternal int64 `json:"qty_stored_internal,omitempty"`
	QtyStoredExternal int64 `json:"qty_stored_external,omitempty"`
}

type TemplateFarmingGroup struct {
	No        int64                      `json:"no"`
	TechLevel int64                      `json:"tech_level,omitempty"`
	Qty       int64                      `json:"qty,omitempty"`
	QtyIdle   int64                      `json:"qty_idle,omitempty"`
	Units     []TemplateFarmingGroupUnit `json:"units,omitempty"`
}

func resolveTemplateFarmingGroup(fg TemplateFarmingGroup) (techLevel, qty, qtyIdle int64, err error) {
	if len(fg.Units) > 0 {
		if fg.TechLevel != 0 || fg.Qty != 0 {
			return 0, 0, 0, errors.New("cannot specify both top-level tech_level/qty and units")
		}
		if len(fg.Units) != 1 {
			return 0, 0, 0, errors.New("must contain units of a single tech level")
		}
		return fg.Units[0].TechLevel, fg.Units[0].Qty, fg.QtyIdle, nil
	}
	return fg.TechLevel, fg.Qty, fg.QtyIdle, nil
}

type TemplateFarmingGroupUnit struct {
	Qty       int64 `json:"qty"`
	TechLevel int64 `json:"tech_level"`
}

type NationTemplateSummary struct {
	Ships           int   `json:"ships"`
	Colonies        int   `json:"colonies"`
	PopulationUnits int64 `json:"population_units"`
	InventoryItems  int   `json:"inventory_items"`
	FarmingGroups   int   `json:"farming_groups"`
}

func ParseNationTemplatePayload(raw []byte) (NationTemplatePayload, error) {
	var payload NationTemplatePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return NationTemplatePayload{}, TemplateError{Message: fmt.Sprintf("Could not parse JSON: %v", err)}
	}

	if err := ValidateNationTemplatePayload(payload); err != nil {
		return NationTemplatePayload{}, err
	}

	return payload, nil
}

func ValidateNationTemplatePayload(payload NationTemplatePayload) error {
	if payload.Version != SupportedNationTemplateVersion {
		return TemplateError{Message: fmt.Sprintf("Unsupported template version %d (expected %d).", payload.Version, SupportedNationTemplateVersion)}
	}
	if len(payload.Ships) == 0 && len(payload.Colonies) == 0 {
		return TemplateError{Message: "Template must include at least one ship or colony."}
	}

	seenShipNos := make(map[int64]struct{}, len(payload.Ships))
	for i, ship := range payload.Ships {
		label := fmt.Sprintf("ships[%d]", i)
		if ship.No < 1 {
			return TemplateError{Message: fmt.Sprintf("%s: no must be at least 1.", label)}
		}
		if _, dup := seenShipNos[ship.No]; dup {
			return TemplateError{Message: fmt.Sprintf("Duplicate ship number %d.", ship.No)}
		}
		seenShipNos[ship.No] = struct{}{}

		if err := validateTemplateEntity(label, models.EntityKindShip, ship.TechLevel, ship.Population, ship.Inventory, ship.FarmingGroups); err != nil {
			return err
		}
	}

	seenColonyNos := make(map[int64]struct{}, len(payload.Colonies))
	for i, colony := range payload.Colonies {
		label := fmt.Sprintf("colonies[%d]", i)
		if colony.No < 1 {
			return TemplateError{Message: fmt.Sprintf("%s: no must be at least 1.", label)}
		}
		if _, dup := seenColonyNos[colony.No]; dup {
			return TemplateError{Message: fmt.Sprintf("Duplicate colony number %d.", colony.No)}
		}
		seenColonyNos[colony.No] = struct{}{}

		if !isColonyKind(colony.Kind) {
			return TemplateError{Message: fmt.Sprintf("%s: invalid colony kind %q.", label, colony.Kind)}
		}

		if err := validateTemplateEntity(label, colony.Kind, colony.TechLevel, colony.Population, colony.Inventory, colony.FarmingGroups); err != nil {
			return err
		}
	}

	return nil
}

func SummarizeNationTemplate(payload NationTemplatePayload) NationTemplateSummary {
	summary := NationTemplateSummary{
		Ships:    len(payload.Ships),
		Colonies: len(payload.Colonies),
	}

	for _, s := range payload.Ships {
		summary.PopulationUnits += s.Population.UEM + s.Population.USK + s.Population.PRO + s.Population.SLD
		summary.InventoryItems += len(s.Inventory)
		summary.FarmingGroups += len(s.FarmingGroups)
	}
	for _, c := range payload.Colonies {
		summary.PopulationUnits += c.Population.UEM + c.Population.USK + c.Population.PRO + c.Population.SLD
		summary.InventoryItems += len(c.Inventory)
		summary.FarmingGroups += len(c.FarmingGroups)
	}

	return summary
}

func CreateNationAssetTemplate(
	ctx context.Context,
	uploader *models.User,
	name string,
	description *string,
	rawPayload string,
) (models.NationAssetTemplate, error) {
	trimmedName := strings.TrimSpace(name)

	payload, err := ParseNationTemplatePayload([]byte(rawPayload))
	if err != nil {
		return models.NationAssetTemplate{}, err
	}

	nameTaken, err := model.Query[models.NationAssetTemplate]().
		WhereEq("name", trimmedName).
		Exists(ctx)
	if err != nil {
		return models.NationAssetTemplate{}, fmt.Errorf("check template name: %w", err)
	}
	if nameTaken {
		return models.NationAssetTemplate{}, ErrTemplateNameTaken
	}

	canonicalJSON, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return models.NationAssetTemplate{}, fmt.Errorf("marshal template payload: %w", err)
	}

	var uploadedBy *int64
	if uploader != nil {
		id := uploader.ID
		uploadedBy = &id
	}

	var trimmedDesc *string
	if description != nil {
		d := strings.TrimSpace(*description)
		if d != "" {
			trimmedDesc = &d
		}
	}

	tmpl := models.NationAssetTemplate{
		Name:        trimmedName,
		Description: trimmedDesc,
		Payload:     string(canonicalJSON),
		UploadedBy:  uploadedBy,
	}
	if err := model.Create(ctx, &tmpl); err != nil {
		return models.NationAssetTemplate{}, fmt.Errorf("create nation asset template: %w", err)
	}

	return tmpl, nil
}

func DeleteNationAssetTemplate(ctx context.Context, tmpl *models.NationAssetTemplate) error {
	inGames, err := model.Query[models.Game]().
		WhereEq("default_nation_asset_template_id", tmpl.ID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check template usage in games: %w", err)
	}
	if inGames {
		return ErrTemplateInUse
	}

	inSpecies, err := model.Query[models.Species]().
		WhereEq("nation_asset_template_id", tmpl.ID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check template usage in species: %w", err)
	}
	if inSpecies {
		return ErrTemplateInUse
	}

	inNations, err := model.Query[models.Nation]().
		WhereEq("nation_asset_template_id", tmpl.ID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check template usage in nations: %w", err)
	}
	if inNations {
		return ErrTemplateInUse
	}

	if err := model.Delete(ctx, tmpl); err != nil {
		return fmt.Errorf("delete nation asset template: %w", err)
	}

	return nil
}

func MaterializeNationAssets(
	ctx context.Context,
	game *models.Game,
	nation *models.Nation,
	tmpl *models.NationAssetTemplate,
	itemTypes map[string]models.ItemType,
) error {
	payload, err := ParseNationTemplatePayload([]byte(tmpl.Payload))
	if err != nil {
		return fmt.Errorf("parse template %q for nation %d: %w", tmpl.Name, nation.Number, err)
	}

	ships := append([]TemplateShip(nil), payload.Ships...)
	sort.Slice(ships, func(i, j int) bool { return ships[i].No < ships[j].No })

	for _, ship := range ships {
		if err := materializeEntity(
			ctx,
			game.ID,
			nation,
			models.EntityKindShip,
			fmt.Sprintf("Ship %d", ship.No),
			ship.TechLevel,
			ship.Population,
			ship.Inventory,
			ship.FarmingGroups,
			itemTypes,
		); err != nil {
			return err
		}
	}

	colonies := append([]TemplateColony(nil), payload.Colonies...)
	sort.Slice(colonies, func(i, j int) bool { return colonies[i].No < colonies[j].No })

	for _, colony := range colonies {
		if err := materializeEntity(
			ctx,
			game.ID,
			nation,
			colony.Kind,
			colonyDefaultName(colony.Kind, colony.No),
			colony.TechLevel,
			colony.Population,
			colony.Inventory,
			colony.FarmingGroups,
			itemTypes,
		); err != nil {
			return err
		}
	}

	return nil
}

func materializeEntity(
	ctx context.Context,
	gameID int64,
	nation *models.Nation,
	kind models.EntityKind,
	name string,
	techLevel int64,
	pop TemplatePopulation,
	inventory map[string]TemplateInventoryEntry,
	farmingGroups []TemplateFarmingGroup,
	itemTypes map[string]models.ItemType,
) error {
	entity := models.Entity{
		GameID:      gameID,
		Kind:        kind,
		TechLevel:   techLevel,
		CreatedTurn: 0,
	}
	if err := model.Create(ctx, &entity); err != nil {
		return fmt.Errorf("create entity %s: %w", name, err)
	}

	state := models.EntityState{
		EntityID:           entity.ID,
		StartTurn:          0,
		NationID:           nation.ID,
		PlanetID:           nation.HomePlanetID,
		Ring:               entity.DefaultRing(),
		SenioritySinceTurn: 0,
		IsActive:           true,
	}
	if err := model.Create(ctx, &state); err != nil {
		return fmt.Errorf("create entity state for %s: %w", name, err)
	}

	entityName := models.EntityName{
		NationID: nation.ID,
		EntityID: entity.ID,
		Name:     name,
	}
	if err := model.Create(ctx, &entityName); err != nil {
		return fmt.Errorf("create entity name for %s: %w", name, err)
	}

	popEntries := []struct {
		popType models.PopulationType
		qty     int64
	}{
		{models.PopulationUnemployable, pop.UEM},
		{models.PopulationUnskilled, pop.USK},
		{models.PopulationProfessional, pop.PRO},
		{models.PopulationSoldier, pop.SLD},
	}
	for _, entry := range popEntries {
		if entry.qty <= 0 {
			continue
		}
		row := models.EntityPopulation{
			EntityID:  entity.ID,
			NationID:  nation.ID,
			PopType:   entry.popType,
			StartTurn: 0,
			Quantity:  entry.qty,
		}
		if err := model.Create(ctx, &row); err != nil {
			return fmt.Errorf("create entity population %s for %s: %w", entry.popType, name, err)
		}
	}

	invKeys := make([]string, 0, len(inventory))
	for k := range inventory {
		invKeys = append(invKeys, k)
	}
	sort.Strings(invKeys)

	for _, key := range invKeys {
		entry := inventory[key]
		code, tl, err := parseInventoryKey(key)
		if err != nil {
			return err
		}
		itemType, ok := itemTypes[code]
		if !ok {
			return fmt.Errorf("item type %q not found in game %d", code, gameID)
		}

		storedInternal := entry.QtyStoredInternal
		if storedInternal == 0 {
			storedInternal = entry.QtyStored
		}
		if storedInternal == 0 && entry.QtyStoredExternal == 0 && entry.QtyAssembled == 0 {
			continue
		}

		row := models.EntityInventory{
			EntityID:               entity.ID,
			ItemTypeID:             itemType.ID,
			TechLevel:              tl,
			StartTurn:              0,
			StoredInternalQuantity: storedInternal,
			StoredExternalQuantity: entry.QtyStoredExternal,
			AssembledQuantity:      entry.QtyAssembled,
		}
		if err := model.Create(ctx, &row); err != nil {
			return fmt.Errorf("create entity inventory %s for %s: %w", key, name, err)
		}
	}

	groups := append([]TemplateFarmingGroup(nil), farmingGroups...)
	sort.Slice(groups, func(i, j int) bool { return groups[i].No < groups[j].No })

	for _, fg := range groups {
		tl, qty, qtyIdle, err := resolveTemplateFarmingGroup(fg)
		if err != nil {
			return fmt.Errorf("resolve farming group %d for %s: %w", fg.No, name, err)
		}

		group := models.FarmingGroup{
			EntityID:  entity.ID,
			StartTurn: 0,
			TechLevel: tl,
		}
		if err := model.Create(ctx, &group); err != nil {
			return fmt.Errorf("create farming group %d (TL-%d) for %s: %w", fg.No, tl, name, err)
		}

		state := models.FarmingGroupState{
			FarmingGroupID: group.ID,
			StartTurn:      0,
			Quantity:       qty,
			QuantityIdle:   qtyIdle,
		}
		if err := model.Create(ctx, &state); err != nil {
			return fmt.Errorf("create farming group %d state for %s: %w", fg.No, name, err)
		}
	}

	return nil
}

func validateTemplateEntity(
	label string,
	kind models.EntityKind,
	techLevel int64,
	pop TemplatePopulation,
	inventory map[string]TemplateInventoryEntry,
	farmingGroups []TemplateFarmingGroup,
) error {
	if techLevel < 1 || techLevel > 10 {
		return TemplateError{Message: fmt.Sprintf("%s: tech_level %d must be between 1 and 10.", label, techLevel)}
	}
	if pop.UEM < 0 || pop.USK < 0 || pop.PRO < 0 || pop.SLD < 0 {
		return TemplateError{Message: fmt.Sprintf("%s: population quantities cannot be negative.", label)}
	}

	assembledFarmsByTL := make(map[int64]int64)
	for key, entry := range inventory {
		code, tl, err := parseInventoryKey(key)
		if err != nil {
			return TemplateError{Message: fmt.Sprintf("%s: inventory key %q: %s", label, key, err.Error())}
		}
		spec, ok := LookupCanonicalItem(code)
		if !ok {
			return TemplateError{Message: fmt.Sprintf("%s: unknown item code %q in inventory.", label, code)}
		}
		if spec.HasTechLevel && (tl < 1 || tl > 10) {
			return TemplateError{Message: fmt.Sprintf("%s: item %q requires a tech level suffix between 1 and 10 (e.g., %s-10).", label, key, code)}
		}
		if !spec.HasTechLevel && tl != 0 {
			return TemplateError{Message: fmt.Sprintf("%s: item %q does not use a tech level.", label, key)}
		}

		if entry.QtyAssembled < 0 || entry.QtyStored < 0 || entry.QtyStoredInternal < 0 || entry.QtyStoredExternal < 0 {
			return TemplateError{Message: fmt.Sprintf("%s: inventory %q quantities cannot be negative.", label, key)}
		}
		if entry.QtyStored > 0 && entry.QtyStoredInternal > 0 {
			return TemplateError{Message: fmt.Sprintf("%s: inventory %q cannot specify both qty_stored and qty_stored_internal.", label, key)}
		}
		if entry.QtyStoredExternal > 0 && kind != models.EntityKindOpenSurfaceColony {
			return TemplateError{Message: fmt.Sprintf("%s: inventory %q specifies qty_stored_external, which is only allowed on open_surface_colony entities.", label, key)}
		}

		if code == "FARM" {
			assembledFarmsByTL[tl] += entry.QtyAssembled
		}
	}

	seenGroupNos := make(map[int64]struct{}, len(farmingGroups))
	seenGroupTLs := make(map[int64]struct{}, len(farmingGroups))
	groupedFarmsByTL := make(map[int64]int64)
	for i, fg := range farmingGroups {
		if fg.No < 1 {
			return TemplateError{Message: fmt.Sprintf("%s: farming_groups[%d]: no must be at least 1.", label, i)}
		}
		if _, dup := seenGroupNos[fg.No]; dup {
			return TemplateError{Message: fmt.Sprintf("%s: duplicate farming group number %d.", label, fg.No)}
		}
		seenGroupNos[fg.No] = struct{}{}

		tl, qty, qtyIdle, err := resolveTemplateFarmingGroup(fg)
		if err != nil {
			return TemplateError{Message: fmt.Sprintf("%s: farming group %d %s.", label, fg.No, err.Error())}
		}
		if tl < 1 || tl > 10 {
			return TemplateError{Message: fmt.Sprintf("%s: farming group %d tech_level %d must be between 1 and 10.", label, fg.No, tl)}
		}
		if qty <= 0 {
			return TemplateError{Message: fmt.Sprintf("%s: farming group %d qty must be positive.", label, fg.No)}
		}
		if qtyIdle < 0 || qtyIdle > qty {
			return TemplateError{Message: fmt.Sprintf("%s: farming group %d qty_idle %d must be between 0 and %d.", label, fg.No, qtyIdle, qty)}
		}
		if _, dup := seenGroupTLs[tl]; dup {
			return TemplateError{Message: fmt.Sprintf("%s: cannot have multiple farming groups at tech level %d.", label, tl)}
		}
		seenGroupTLs[tl] = struct{}{}

		if !engine.FarmTechLevelAllowedOnEntityKind(kind, tl) {
			return TemplateError{Message: fmt.Sprintf("%s: FARM-%d units are not allowed on %s entities.", label, tl, kind)}
		}

		groupedFarmsByTL[tl] += qty
	}

	for tl, grouped := range groupedFarmsByTL {
		if grouped > assembledFarmsByTL[tl] {
			return TemplateError{Message: fmt.Sprintf("%s: farming groups assign %d TL-%d farm units, but only %d FARM-%d units are assembled.", label, grouped, tl, assembledFarmsByTL[tl], tl)}
		}
	}

	return nil
}

func parseInventoryKey(key string) (string, int64, error) {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return "", 0, errors.New("inventory key cannot be empty")
	}

	parts := strings.Split(trimmed, "-")
	if len(parts) == 1 {
		return parts[0], 0, nil
	}
	if len(parts) == 2 {
		tl, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return "", 0, fmt.Errorf("invalid tech level suffix %q", parts[1])
		}
		return parts[0], tl, nil
	}

	return "", 0, fmt.Errorf("invalid item code format %q", key)
}

func isColonyKind(kind models.EntityKind) bool {
	switch kind {
	case models.EntityKindOpenSurfaceColony,
		models.EntityKindEnclosedSurfaceColony,
		models.EntityKindEnclosedOrbitalColony:
		return true
	default:
		return false
	}
}

func colonyDefaultName(kind models.EntityKind, no int64) string {
	switch kind {
	case models.EntityKindOpenSurfaceColony:
		return fmt.Sprintf("Open Surface Colony %d", no)
	case models.EntityKindEnclosedSurfaceColony:
		return fmt.Sprintf("Enclosed Surface Colony %d", no)
	case models.EntityKindEnclosedOrbitalColony:
		return fmt.Sprintf("Enclosed Orbital Colony %d", no)
	default:
		return fmt.Sprintf("Colony %d", no)
	}
}
