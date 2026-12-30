package checks

# No one can be their own ancestor, and nothing can be part of itself, inside itself or follow
# itself.
#
# Wrong, since Terah would be his own grandfather:
#
#   Terah (son of Nahor):
#     father: "[[abraham|Abraham]]"
#   Abraham:
#     father: "[[terah-son-of-nahor|Terah (son of Nahor)]]"
problem contains sprintf("%s leads back to itself", [entry]) if {
	some entry, above in leads_up_to
	entry in graph.reachable(leads_up_to, above)
}

leads_up_to[link_to(name)] contains link if {
	some kind in ["people", "places", "groups", "events", "periods"]
	some name, entry in data.docs.decisions[_][kind]
	some field in ["father", "mother", "located_in", "part_of", "follows"]
	some link in as_list(entry[field])
}
