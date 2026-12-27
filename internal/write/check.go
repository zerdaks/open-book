package write

import (
	"errors"
	"fmt"

	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/sources"
)

var errNotInTIPNR = errors.New("tipnr_id is not in TIPNR")

// groupTIPNRIDsAreReal checks that each tipnr_id the agent gave a group is in TIPNR, in case
// it made one up or mistyped it.
func groupTIPNRIDsAreReal(allSources *sources.Sources, allDecisions *decisions.Decisions) error {
	// Tribes have no ID in TIPNR, so the agent gives the tribe's name instead, such as
	// "Tribe of Levi". TIPNR lists that name with each person in the tribe.
	tribes := map[string]bool{}
	for _, entry := range allSources.TIPNR {
		tribes[entry.Tribe] = true
	}

	for name, group := range allDecisions.Groups {
		id := group.TIPNRID

		// TIPNR does not have every group, such as the Apostles, so the agent can give no ID.
		if id == "" {
			continue
		}

		// The agent gave an ID that TIPNR does not have.
		if _, ok := allSources.TIPNR[id]; !ok && !tribes[id] {
			return fmt.Errorf("%s: %w: %q", name, errNotInTIPNR, id)
		}
	}

	return nil
}
