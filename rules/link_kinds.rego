package checks

# A link must lead to an entry of the right kind, such as a place for an event's location, and
# show the entry's name.
#
# Wrong, since Shem is a person:
#
#   Birth of Abraham:
#     location: ["[[shem|Shem]]"]
problem contains sprintf("%s: %s: %s is not one of the %s", [name, field, link, concat(" or ", kinds)]) if {
	some kind, fields in link_kinds
	some name, entry in data.docs.decisions[_][kind]
	some field, kinds in fields
	some link in as_list(entry[field])
	not leads_to(link, kinds)
}

leads_to(link, kinds) if {
	some kind in kinds_of[link]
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

# The kinds of entry with this link, such as "[[haran-city|Haran (city)]]".
kinds_of[link_to(name)] contains kind if {
	some kind in ["people", "places", "groups", "events", "periods"]
	some name, _ in data.docs.decisions[_][kind]
}
