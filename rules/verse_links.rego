package checks

# An event's, a border's or a claim's verses must be in their chapter's brief. This doesn't
# check a chapter that has no brief.
#
# Wrong, since Genesis 11 has 32 verses:
#
#   Call of Abraham:
#     verses: ["[[genesis-11#^v50|Genesis 11:50]]"]
problem contains sprintf("%s: %s has no verse %s", [name, chapter, number]) if {
	some name, links in verse_links
	some link in links
	[[_, chapter, first, last]] := regex.find_all_string_submatch_n(`^\[\[(.+)#\^v(\d+)(?:.*\D(\d+)|.*)\]\]$`, link, 1)
	verses := data.docs.briefs[chapter].brief.verses
	some number in [first, last]
	number != "" # last, if the text doesn't end in a number
	not number in {verse.number | some verse in verses}
}

# A link's name must start with the verse it opens.
#
# Wrong, since it opens verse 26:
#
#   Call of Abraham:
#     verses: ["[[genesis-11#^v26|Genesis 11:27]]"]
problem contains sprintf("%s: verses: the name of %s is not the verse it opens", [name, link]) if {
	some name, links in verse_links
	some link in links
	not names_verse(link)
}

verse_links[name] contains link if {
	some name, event in data.docs.decisions[_].events
	some link in event.verses
}

verse_links[name] contains link if {
	some name, border in data.vault.borders
	some link in border.verses
}

verse_links[name] contains link if {
	some name, claim in data.vault.claims
	some link in claim.main_subject
}
