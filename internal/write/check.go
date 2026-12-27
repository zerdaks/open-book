package write

import (
	"errors"
	"fmt"

	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/sources"
)

var (
	errNotInTIPNR             = errors.New("tipnr_id is not in TIPNR")
	errNotATIPNRPerson        = errors.New("tipnr_id is not a person in TIPNR")
	errNotInTheographicGroups = errors.New("theographic_id is not in Theographic's groups")
	errNotInTheographicPeople = errors.New("theographic_id is not in Theographic's people")
)

// check returns the first rule that the decisions break against the sources.
func check(allSources *sources.Sources, allDecisions *decisions.Decisions) error {
	rules := []func(*sources.Sources, *decisions.Decisions) error{
		groupTIPNRIDsAreReal,
		groupTheographicIDsAreReal,
		personTIPNRIDsAreReal,
		personTheographicIDsAreReal,
	}

	for _, rule := range rules {
		if err := rule(allSources, allDecisions); err != nil {
			return err
		}
	}

	return nil
}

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

// groupTheographicIDsAreReal checks that each theographic_id the agent gave a group is one of
// Theographic's groups, in case it made one up, mistyped it, or gave a person's or place's ID.
func groupTheographicIDsAreReal(allSources *sources.Sources, allDecisions *decisions.Decisions) error {
	for name, group := range allDecisions.Groups {
		for _, id := range group.TheographicID {
			if _, ok := allSources.TheographicGroups[id]; !ok {
				return fmt.Errorf("%s: %w: %q", name, errNotInTheographicGroups, id)
			}
		}
	}

	return nil
}

// personTIPNRIDsAreReal checks that each tipnr_id the agent gave a person is in TIPNR, and is a
// person there, in case it gave the ID of a place with the same name.
func personTIPNRIDsAreReal(allSources *sources.Sources, allDecisions *decisions.Decisions) error {
	for name, person := range allDecisions.People {
		id := person.TIPNRID

		// The agent can give only a theographic_id.
		if id == "" {
			continue
		}

		entry, ok := allSources.TIPNR[id]
		if !ok {
			return fmt.Errorf("%s: %w: %q", name, errNotInTIPNR, id)
		}

		// TIPNR has one entry for a person and a place that share a name, such as Eshtemoa.
		if entry.Kind != "PERSON(s)" && entry.Kind != "PLACE+PERSON" {
			return fmt.Errorf("%s: %w: %q", name, errNotATIPNRPerson, id)
		}
	}

	return nil
}

// personTheographicIDsAreReal checks that each theographic_id the agent gave a person is one of
// Theographic's people, in case it made one up, mistyped it, or gave a group's or place's ID.
func personTheographicIDsAreReal(allSources *sources.Sources, allDecisions *decisions.Decisions) error {
	for name, person := range allDecisions.People {
		for _, id := range person.TheographicID {
			if _, ok := allSources.TheographicPeople[id]; !ok {
				return fmt.Errorf("%s: %w: %q", name, errNotInTheographicPeople, id)
			}
		}
	}

	return nil
}
