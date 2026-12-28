package checks

# Entries of one type must have different IDs, or both would get that one record's facts.
# A group and a place can share one, since TIPNR lists some groups under their land.
#
# Wrong, since both have the same ID:
#
#   Nahor (son of Serug):
#     theographic_id: recyVuQvM4Ue7gOd4
#   Nahor (son of Terah):
#     theographic_id: recyVuQvM4Ue7gOd4
problem contains sprintf("ID %s is used by more than one entry: %s", [id, concat(", ", names)]) if {
	some [_, id], names in used_by
	count(names) > 1
}

used_by[[source, id]] contains name if {
	# Theographic lists periods as events.
	some kind, source in {"people": "people", "places": "places", "groups": "groups", "events": "events", "periods": "events"}
	some name, entry in data.docs.decisions[_][kind]
	some field in ["theographic_id", "tipnr_id", "openbible", "wikidata"]
	some id in as_list(entry[field])
}
