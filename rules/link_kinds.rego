package checks

# A link must lead to an entry of the right kind, such as a place for an event's location.
#
# Wrong, since Shem is a person:
#
#   Birth of Abraham:
#     location: ["[[shem]]"]
problem contains sprintf("%s: %s: %s is not one of the %s", [name, field, link, concat(" or ", kinds)]) if {
	some kind, fields in link_kinds
	some name, entry in data.docs.decisions[_][kind]
	some field, kinds in fields
	some link in as_list(entry[field])
	not leads_to(link, kinds)
}

leads_to(link, kinds) if {
	some kind in kinds_of[file_name(link)]
	kind in kinds
}

link_kinds := {
	"people": {
		"father": ["people"],
		"mother": ["people"],
		"spouse": ["people"],
		"sibling": ["people"],
		"place_of_birth": ["places"],
		"place_of_death": ["places"],
		"member_of": ["groups"],
	},
	"places": {
		"located_in": ["places"],
		"said_to_be_the_same_as": ["places"],
	},
	"groups": {"part_of": ["groups"]},
	"events": {
		"location": ["places"],
		"participant": ["people", "groups"],
		"part_of": ["events"],
		"time_period": ["periods"],
		"follows": ["events"],
	},
	"periods": {
		"participant": ["people", "groups"],
		"follows": ["periods"],
	},
}

# The kinds of entry with this file name, such as "haran-city".
kinds_of[file_name(name)] contains kind if {
	some kind in ["people", "places", "groups", "events", "periods"]
	some name, _ in data.docs.decisions[_][kind]
}
