package checks

# If a verse links a word, it must link every use of that word there, or mark it ~.
#
# Wrong, since Genesis 11:27 has Terah twice:
#
#   links:
#     27:
#       - Terah: Terah (son of Nahor)
#       - Abram: Abraham
problem contains sprintf("%s: verse %s: %s is not linked or marked ~ every time", [chapter, verse.number, word]) if {
	some chapter, file in data.docs.briefs
	some verse in file.brief.verses
	listed := [word | some link in data.docs.decisions[chapter].links[verse.number]; some word, _ in link]
	some word in listed

	# Counted in longer words too, such as the Moreh in Oak of Moreh.
	uses(word, verse.text) > uses(word, concat(", ", listed))
}

uses(word, text) := count(regex.find_n(sprintf(`\b%s\b`, [word]), text, -1))
