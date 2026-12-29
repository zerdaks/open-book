package checks

# No one can be their own ancestor, or the site's build never finishes. Nothing can be
# part of itself, inside itself or follow itself, either.
#
# Wrong, since Terah would be his own grandfather:
#
#   Terah (son of Nahor):
#     father: "[[abraham]]"
#   Abraham:
#     father: "[[terah-son-of-nahor]]"
problem contains sprintf("%s leads back to itself", [entry]) if {
	some entry, above in leads_up_to
	entry in graph.reachable(leads_up_to, above)
}

leads_up_to[file_name(name)] contains trim(link, "[]") if {
	some kind in ["people", "places", "groups", "events", "periods"]
	some name, entry in data.docs.decisions[_][kind]
	some field in ["father", "mother", "located_in", "part_of", "follows"]
	some link in as_list(entry[field])
}
