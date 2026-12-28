package checks

# Every ID in the decisions must be in its source, for that kind of entry.
#
# Wrong, since Theographic has no such person:
#
#   Lot:
#     theographic_id: recH5aFqTzpwfDSRx
problem contains sprintf("%s: %s is not in the sources: %s", [name, field, id]) if {
	some kind, fields in source_ids
	some name, entry in data.docs.decisions[_][kind]
	some field, lists in fields
	some id in as_list(entry[field])
	not in_any(id, lists)
}

problem contains sprintf("skip: %s is not in the sources", [id]) if {
	some id, _ in data.docs.decisions[_].skip
	every fields in source_ids {
		every lists in fields {
			not in_any(id, lists)
		}
	}
}

in_any(id, lists) if {
	some list in lists
	id in list
}

source_ids := {
	"people": {"theographic_id": [all_ids.theographic.people], "tipnr_id": [all_ids.tipnr.people]},
	"places": {
		"theographic_id": [all_ids.theographic.places],
		"tipnr_id": [all_ids.tipnr.places],
		"openbible": [all_ids.openbible.places],
		"site": [all_ids.openbible.sites],
	},
	# TIPNR lists some groups under their land or their founder.
	"groups": {
		"theographic_id": [all_ids.theographic.groups],
		"tipnr_id": [all_ids.tipnr.people, all_ids.tipnr.places, all_ids.tipnr.others, all_ids.tipnr.tribes],
	},
	"events": {"theographic_id": [all_ids.theographic.events]},
	"periods": {"theographic_id": [all_ids.theographic.events]},
}

all_ids := data.docs.briefs["source-ids"]
