package storage

// Canonical names of the on-disk project data layout. Every path the project
// owns lives under ProjectDirName at the project root; keep this list in sync
// with Initialize and use the constants instead of path literals so the
// layout can be renamed in one place.
const (
	ProjectDirName     = ".tasking"
	EntitiesDirName    = "entities"
	DocumentsDirName   = "documents"
	RegressionsDirName = "regressions"
	PlansDirName       = "plans"
	RunsDirName        = "runs"
	LogicDirName       = "logic"
	UXDirName          = "ux"
	PersonasDirName    = "personas"
	ScenariosDirName   = "scenarios"
	BaselinesDirName   = "baselines"
	ConfigFileName     = "config.yaml"
)
