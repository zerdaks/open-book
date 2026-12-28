package checks

# If a place's Theographic records link to several OpenBible places, its entry must name
# one of them.
#
# Wrong, since Babylon's records link to a217d18 and ab8fdbc, and a6d9af3 is Haran:
#
#   Babylon:
#     theographic_id: [recpqKANUDcRgN4HU, recO7At5WvGRe0Xsu]
#     openbible: a6d9af3
problem contains sprintf("%s: openbible must be one of %s", [name, concat(", ", ids)]) if {
	some name, entry in data.docs.decisions[_].places
	ids := linked_openbible_ids(entry)
	count(ids) > 1
	not object.get(entry, "openbible", "") in ids
}
