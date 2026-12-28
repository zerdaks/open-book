package checks

# An entry's links must be the ones its sources give. A field in leave_out can lack some
# of them, but never have one that no source gives.
#
# Wrong, since Theographic says Abraham was born in Ur:
#
#   Birth of Abraham:
#     location: ["[[babylon]]"]
problem contains sprintf("%s: %s: the sources give %s", [name, field, link]) if {
	some [chapter, kind, name, field], links in compared
	some link in (links.given - links.written)
	not field in object.get(data.docs.decisions[chapter][kind][name], "leave_out", [])
}

problem contains sprintf("%s: %s: no source gives %s", [name, field, link]) if {
	some [_, _, name, field], links in compared
	some link in (links.written - links.given)
}

compared[[chapter, kind, name, field]] := {"written": written, "given": given} if {
	some kind, fields in link_kinds
	some name, entry in data.docs.decisions[chapter][kind]
	records := [data.docs.briefs[_].brief.theographic[_][id].fields | some id in as_list(entry.theographic_id)]
	count(records) > 0
	some field, kinds in fields
	source_fields[field]
	written := {link | some link in as_list(object.get(entry, field, []))}
	given := {link |
		some record in records
		some source_field in source_fields[field]
		some id in as_list(record[source_field])
		some linked_kind in kinds
		some link in links_to[[linked_kind, id]]
	}
}

# What Theographic calls each field.
source_fields := {
	"location": ["locations"],
	"participant": ["participants", "groups"],
	"part_of": ["part_of"],
	"time_period": ["part_of"],
	"follows": ["predecessor"],
}

links_to[[kind, id]] contains sprintf("[[%s]]", [file_name(name)]) if {
	some kind in ["people", "places", "groups", "events", "periods"]
	some name, entry in data.docs.decisions[_][kind]
	some id in as_list(entry.theographic_id)
}
