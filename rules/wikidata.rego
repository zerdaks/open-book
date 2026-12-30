package checks

# If OpenBible gives a Wikidata ID for an entry's openbible, the entry's wikidata can't be ~.
# It can be a different ID, as Haran's is. An ID with a modifier doesn't count, since it is
# not the place's own.
#
# Wrong, since OpenBible gives Q199547 for a6d9af3:
#
#   Haran (city):
#     openbible: a6d9af3
#     wikidata: ~
problem contains sprintf("%s needs a wikidata: OpenBible gives %s", [name, given.id]) if {
	some name, entry in data.docs.decisions[_].places
	given := data.docs.briefs[_].brief.openbible.ancient_places[entry.openbible].linked_id.wikidata
	not given.modifier
	entry.wikidata == null
}
