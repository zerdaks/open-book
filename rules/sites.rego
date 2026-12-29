package checks

# If OpenBible gives sites for an entry's openbible, the entry's site must be one of them.
#
# Wrong, since mc9a69d is Haran's site, not one of Ur's four:
#
#   Ur (city):
#     openbible: a6cf75c
#     site: mc9a69d
problem contains sprintf("%s: site must be one of %s", [name, concat(", ", sites)]) if {
	some name, entry in data.docs.decisions[_].places
	sites := {site.id | some site in data.docs.briefs[_].brief.openbible.ancient_places[entry.openbible].sites}
	count(sites) > 0
	entry.site
	not entry.site in sites
}
