package checks

# Every name a verse links to must have an entry, in any chapter's decisions. ~ is allowed,
# since it leaves the words plain.
#
# Wrong, since her entry is Sarah:
#
#   links:
#     30:
#       - Sarai: Sarai
problem contains sprintf("%s: verse %s: %s has no entry", [chapter, number, name]) if {
	some chapter, decisions in data.docs.decisions
	some number, links in decisions.links
	some link in links
	some name in link
	name != null
	not name in entry_names
}

entry_names contains name if {
	some kind in ["people", "places", "groups", "events", "periods"]
	some name, _ in data.docs.decisions[_][kind]
}
