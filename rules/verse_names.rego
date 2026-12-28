package checks

# Every person and place the sources find in a verse must be linked or skipped there.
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
	some id in found_in(verse, file.brief)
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

found_in(verse, brief) := {id | some id in verse.names.theographic} | ({id | some id in verse.places.theographic} | {name.id |
	some name in verse.names.tipnr
	not place_without_entry(name.id, brief)
})

# A place's entry can leave out its tipnr_id. Its Theographic ID is compared anyway.
place_without_entry(id, brief) if {
	brief.tipnr[id].kind == "PLACE"
	not id in entry_ids
}

linked_in(chapter, verse) := {id |
	some words in data.docs.decisions[chapter].links[verse.number]
	some name in words
	some id in ids_by_name[name]
}

ids_by_name[name] contains id if {
	some kind in ["people", "places", "groups", "events", "periods"]
	some name, entry in data.docs.decisions[_][kind]
	some field in ["theographic_id", "tipnr_id"]
	some id in as_list(entry[field])
}

entry_ids contains id if some id in ids_by_name[_]

skipped(_, _, id) if data.docs.decisions[_].skip[id] == "everywhere"

skipped(chapter, verse, id) if to_number(verse.number) in data.docs.decisions[chapter].skip[id]
