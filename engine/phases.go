package engine

type PhaseKey string

const (
	PhaseCombat                  PhaseKey = "combat"
	PhaseSetup                   PhaseKey = "setup"
	PhaseDisassembly             PhaseKey = "disassembly"
	PhaseBuildChange             PhaseKey = "build_change"
	PhaseMiningChange            PhaseKey = "mining_change"
	PhaseTransfers               PhaseKey = "transfers"
	PhaseAssembly                PhaseKey = "assembly"
	PhaseMarketTrade             PhaseKey = "market_trade"
	PhasePassiveSurveyProbes     PhaseKey = "passive_survey_probes"
	PhaseSurvey                  PhaseKey = "survey"
	PhaseProbeSensorReports      PhaseKey = "probe_sensor_reports"
	PhaseEspionage               PhaseKey = "espionage"
	PhaseShipMovement            PhaseKey = "ship_movement"
	PhaseDraft                   PhaseKey = "draft"
	PhaseRation                  PhaseKey = "ration"
	PhasePay                     PhaseKey = "pay"
	PhaseRebellion               PhaseKey = "rebellion"
	PhaseRebelIncreases          PhaseKey = "rebel_increases"
	PhaseControl                 PhaseKey = "control"
	PhaseNaming                  PhaseKey = "naming"
	PhaseFarmingProduction       PhaseKey = "farming_production"
	PhaseMiningProduction        PhaseKey = "mining_production"
	PhaseManufacturingProduction PhaseKey = "manufacturing_production"
	PhasePopulationIncreases     PhaseKey = "population_increases"
	PhaseNewsServiceReports      PhaseKey = "news_service_reports"
)

type PhaseDefinition struct {
	Sequence      int      `json:"sequence"`
	Key           PhaseKey `json:"key"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	IsImplemented bool     `json:"is_implemented"`
}

var turnPhases = []PhaseDefinition{
	{Sequence: 1, Key: PhaseCombat, Name: "Combat Orders", Description: "Combat orders are executed."},
	{Sequence: 2, Key: PhaseSetup, Name: "Set Up Orders", Description: "Set up orders are executed."},
	{Sequence: 3, Key: PhaseDisassembly, Name: "Dis-assembly Orders", Description: "Dis-assembly orders are executed."},
	{Sequence: 4, Key: PhaseBuildChange, Name: "Build Change Orders", Description: "Build change orders are entered."},
	{Sequence: 5, Key: PhaseMiningChange, Name: "Mining Change Orders", Description: "Mining change orders are entered."},
	{Sequence: 6, Key: PhaseTransfers, Name: "Transfer Orders", Description: "Transfers orders are executed."},
	{Sequence: 7, Key: PhaseAssembly, Name: "Assembly Orders", Description: "Assembly orders are executed."},
	{Sequence: 8, Key: PhaseMarketTrade, Name: "Market & Trade Station Orders", Description: "Market and trade station orders are executed."},
	{Sequence: 9, Key: PhasePassiveSurveyProbes, Name: "Passive Survey Probes", Description: "Passive Survey Probes are compiled.", IsImplemented: true},
	{Sequence: 10, Key: PhaseSurvey, Name: "Survey Orders", Description: "Survey orders are executed."},
	{Sequence: 11, Key: PhaseProbeSensorReports, Name: "Probe & Sensor Reports", Description: "Probe and Sensor reports are compiled."},
	{Sequence: 12, Key: PhaseEspionage, Name: "Espionage Orders", Description: "Espionage orders are executed."},
	{Sequence: 13, Key: PhaseShipMovement, Name: "Ship Movement Orders", Description: "Ship movement orders are executed."},
	{Sequence: 14, Key: PhaseDraft, Name: "Draft Orders", Description: "Draft orders are executed."},
	{Sequence: 15, Key: PhaseRation, Name: "Ration Orders", Description: "Ration orders are executed."},
	{Sequence: 16, Key: PhasePay, Name: "Pay Orders", Description: "Pay orders are executed."},
	{Sequence: 17, Key: PhaseRebellion, Name: "Rebellion", Description: "Rebellion takes place."},
	{Sequence: 18, Key: PhaseRebelIncreases, Name: "Rebel Increases", Description: "Rebel increases take place."},
	{Sequence: 19, Key: PhaseControl, Name: "Control Orders", Description: "Control orders are executed."},
	{Sequence: 20, Key: PhaseNaming, Name: "Naming Orders", Description: "Naming orders are executed."},
	{Sequence: 21, Key: PhaseFarmingProduction, Name: "Farming Production", Description: "Farming production is calculated."},
	{Sequence: 22, Key: PhaseMiningProduction, Name: "Mining Production", Description: "Mining production is calculated."},
	{Sequence: 23, Key: PhaseManufacturingProduction, Name: "Manufacturing Production", Description: "Manufacturing production is calculated."},
	{Sequence: 24, Key: PhasePopulationIncreases, Name: "Population Increases", Description: "Population increases are calculated."},
	{Sequence: 25, Key: PhaseNewsServiceReports, Name: "News Service Reports", Description: "News service reports are compiled."},
}

func Phases() []PhaseDefinition {
	out := make([]PhaseDefinition, len(turnPhases))
	copy(out, turnPhases)
	return out
}

func PhaseByKey(key PhaseKey) (PhaseDefinition, bool) {
	for _, p := range turnPhases {
		if p.Key == key {
			return p, true
		}
	}
	return PhaseDefinition{}, false
}
