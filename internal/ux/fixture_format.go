package ux

import (
	"fmt"
	"strconv"
	"strings"
)

// CopyFixture returns a deep copy of the fixture so editors can keep an
// original snapshot separate from the working copy.
func CopyFixture(fixture Fixture) Fixture {
	entities := make([]FixtureEntity, len(fixture.Entities))
	for index, entity := range fixture.Entities {
		entity.DependsOn = append([]string(nil), entity.DependsOn...)
		entities[index] = entity
	}
	fixture.Entities = entities
	return fixture
}

// FormatFixtureEntityLabel renders a fixture entity for a single-line list
// item: the kind, the id, and the first title line, followed by the priority,
// the declared state, and the dependency count when they differ from the
// defaults.
func FormatFixtureEntityLabel(entity FixtureEntity) string {
	title := strings.SplitN(strings.ReplaceAll(entity.Title, "\r\n", "\n"), "\n", 2)[0]
	label := entity.Kind + " " + entity.ID + " · " + strings.TrimSpace(title)
	if entity.Priority != 0 {
		label += " · p" + strconv.Itoa(entity.Priority)
	}
	if entity.State != "" {
		label += " · " + entity.State
	}
	if len(entity.DependsOn) > 0 {
		label += " · deps " + strconv.Itoa(len(entity.DependsOn))
	}
	return label
}

// CompareFixtures returns the compatibility reasons between two fixtures: a
// decreased fixture version plus entities that were removed or modified.
// Adding entities and editing the goal, title, or max_steps stay compatible.
func CompareFixtures(old, next Fixture) []string {
	var reasons []string
	if next.Version < old.Version {
		reasons = append(reasons, fmt.Sprintf("fixture version decreased from %d to %d", old.Version, next.Version))
	}
	return append(reasons, compareFixtureEntities(old.Entities, next.Entities)...)
}
