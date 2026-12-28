package checks

# If OpenBible gives a place several sites, its entry must name one of them, unless
# leave_out has site.
#
# Wrong, since mc9a69d is Haran's site, not one of Ur's four:
#
#   Ur (city):
#     site: mc9a69d
problem contains sprintf("%s: site must be one of %s", [name, concat(", ", sites)]) if {
	some name, entry in data.docs.decisions[_].places
	sites := {site.id |
		some id in openbible_ids(entry)
		some site in data.docs.briefs[_].brief.openbible.ancient_places[id].sites
	}
	count(sites) > 1
	not object.get(entry, "site", "") in sites
	not "site" in object.get(entry, "leave_out", [])
}

openbible_ids(entry) := {entry.openbible}

# Without an openbible of its own, a place has the ones its Theographic records link to.
openbible_ids(entry) := ids if {
	not entry.openbible
	ids := {id |
		some record in as_list(entry.theographic_id)
		link := data.docs.briefs[_].brief.theographic.places[record].fields.openbible_uri
		id := trim_prefix(link, "https://www.openbible.info/geo/ancient/")
	}
}
