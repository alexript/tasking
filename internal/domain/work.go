package domain

type WorkSelectionMode string

const (
	WorkSelectionDefault   WorkSelectionMode = "default"
	WorkSelectionBugsFirst WorkSelectionMode = "bugs-first"
)

func (m WorkSelectionMode) Valid() bool {
	return m == WorkSelectionDefault || m == WorkSelectionBugsFirst
}
