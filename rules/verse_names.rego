package checks

# Every person, group and place the sources find in a verse must be linked or skipped there.
# This can't tell if only one of a land and its people is linked, since TIPNR gives both the
# same ID, as with Egypt and the Egyptians in Genesis 12:14.
#
# Wrong, since the sources also find Lot in Genesis 11:27:
#
#   links:
#     27:
#       - Terah: Terah (son of Nahor)
#       - Haran: Haran (son of Terah)
problem contains sprintf("%s: verse %s: %s is not linked or skipped", [chapter, verse.number, id]) if {
	some chapter, file in data.docs.briefs
	data.docs.decisions[chapter]
	some verse in file.brief.verses
	some id in found_in(verse)
	not id in linked_in(chapter, verse)
	not skipped(chapter, verse, id)
}

# Every event the sources find in a verse must have an entry, or be skipped there.
problem contains sprintf("%s: verse %s: the event %s has no entry", [chapter, verse.number, id]) if {
	some chapter, file in data.docs.briefs
	data.docs.decisions[chapter]
	some verse in file.brief.verses
	some id in verse.events
	not id in entry_ids
	not skipped(chapter, verse, id)
}

found_in(verse) := union({
	{id | some id in verse.names.theographic},
	{name.id | some name in verse.names.tipnr},
	{id | some id in verse.places.theographic},
	{id | some id in verse.places.openbible},
})

linked_in(chapter, verse) := {id |
	some words in data.docs.decisions[chapter].links[verse.number]
	some name in words
	some id in ids_by_name[name]
}

ids_by_name[name] contains id if {
	some kind in ["people", "places", "groups", "events", "periods"]
	some name, entry in data.docs.decisions[_][kind]
	some field in ["theographic_id", "tipnr_id", "openbible"]
	some id in as_list(entry[field])
}

entry_ids contains id if some id in ids_by_name[_]

skipped(_, _, id) if data.docs.decisions[_].skip[id] == "everywhere"

skipped(chapter, verse, id) if to_number(verse.number) in data.docs.decisions[chapter].skip[id]
