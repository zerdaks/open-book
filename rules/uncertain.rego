package checks

# A link in a person's uncertain must also be in another of their fields. If the entry has
# a link that TIPNR marks with ?, it must be in uncertain.
#
# Wrong, since TIPNR marks Naamah with ?:
#
#   Shem:
#     mother: "[[naamah-daughter-of-lamech|Naamah (daughter of Lamech)]]"
problem contains sprintf("%s: uncertain: %s is not in any other field", [name, link]) if {
	some name, entry in data.docs.decisions[_].people
	some link in entry.uncertain
	not in_other_field(link, entry)
}

problem contains sprintf("%s: %s: %s must be in uncertain: TIPNR marks it with ?", [name, field, link]) if {
	some name, entry in data.docs.decisions[_].people
	record := data.docs.briefs[_].brief.tipnr[entry.tipnr_id]
	some field, kinds in link_kinds.people
	some source_field in source_fields[field]
	some linked in record[source_field]
	linked.mark == "?"
	some kind in kinds
	some link in links_to[[kind, linked.id]]
	link in as_list(entry[field])
	not link in object.get(entry, "uncertain", [])
}

in_other_field(link, entry) if {
	some field, _ in link_kinds.people
	link in as_list(entry[field])
}
