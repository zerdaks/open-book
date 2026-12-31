package relations

# The verses that name each note, in Bible order.
notes[name].mentions := [link | some [_, link] in sort([[verse_place(link), link] | some link in links])] if {
	some name, links in named_in
}

# A verse is a line that ends in its ID, such as "9 And [[abraham|Abram]] journeyed on. ^v9".
# Other lines, such as cross-references, are left out.
named_in[name] contains sprintf("[[%s#^v%s|%s:%s]]", [chapter, number, title, number]) if {
	some chapter, text in data.vault.bible[_]
	[[_, title]] := regex.find_all_string_submatch_n(`(?m)^  - (.+)$`, text, 1) # such as "Genesis 11"
	some line in split(text, "\n")
	[[_, number]] := regex.find_all_string_submatch_n(` \^v(\d+)$`, line, 1)
	some [_, name] in regex.find_all_string_submatch_n(`\[\[([^\]|]+)`, line, -1)
}
