package checks

# If a place's Theographic records link to any OpenBible place, its entry must name one of
# them, unless leave_out has openbible, as when the link is to the wrong place.
#
# Wrong, since Babylon's records link to a217d18 and ab8fdbc, and a6d9af3 is Haran:
#
#   Babylon:
#     theographic_id: [recpqKANUDcRgN4HU, recO7At5WvGRe0Xsu]
#     openbible: a6d9af3
problem contains sprintf("%s: openbible must be one of %s", [name, concat(", ", ids)]) if {
	some name, entry in data.docs.decisions[_].places
	ids := linked_openbible_ids(entry)
	count(ids) > 0
	not object.get(entry, "openbible", "") in ids
	not "openbible" in object.get(entry, "leave_out", [])
}

# The OpenBible places that a place's Theographic records link to.
linked_openbible_ids(entry) := {id |
	some record in as_list(entry.theographic_id)
	link := data.docs.briefs[_].brief.theographic.places[record].fields.openbible_uri
	id := trim_prefix(link, "https://www.openbible.info/geo/ancient/")
}
