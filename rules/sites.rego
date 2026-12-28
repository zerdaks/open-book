package checks

# A place's site must be one that OpenBible gives it. If OpenBible gives several, the entry
# must name one, unless leave_out has site.
#
# Wrong, since mc9a69d is Haran's site, not one of Ur's four:
#
#   Ur (city):
#     site: mc9a69d
problem contains sprintf("%s: site must be one of %s", [name, concat(", ", sites)]) if {
	some name, entry in data.docs.decisions[_].places
	sites := sites_of(entry)
	count(sites) > 0
	entry.site
	not entry.site in sites
}

problem contains sprintf("%s: site must be one of %s", [name, concat(", ", sites)]) if {
	some name, entry in data.docs.decisions[_].places
	sites := sites_of(entry)
	count(sites) > 1
	not entry.site
	not "site" in object.get(entry, "leave_out", [])
}

sites_of(entry) := {site.id |
	some id in openbible_ids(entry)
	some site in data.docs.briefs[_].brief.openbible.ancient_places[id].sites
}

openbible_ids(entry) := {entry.openbible}

# Without an openbible of its own, a place has the ones its Theographic records link to.
openbible_ids(entry) := linked_openbible_ids(entry) if not entry.openbible
