package checks

# An event's verses must be in its chapter's brief. This doesn't check a chapter that has no brief.
#
# Wrong, since Genesis 11 has 32 verses:
#
#   Call of Abraham:
#     verses: ["[[genesis-11#^v50|Genesis 11:50]]"]
problem contains sprintf("%s: %s has no verse %s", [name, chapter, number]) if {
	some name, event in data.docs.decisions[_].events
	some link in event.verses
	[[_, chapter, first, last]] := regex.find_all_string_submatch_n(`^\[\[(.+)#\^v(\d+)(?:.*\D(\d+)|.*)\]\]$`, link, 1)
	verses := data.docs.briefs[chapter].brief.verses
	some number in [first, last]
	number != "" # last, if the text doesn't end in a number
	not number in {verse.number | some verse in verses}
}
