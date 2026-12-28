package checks

# The words linked in a verse must be in its text, in the same order.
#
# Wrong, since Genesis 11:28 has Terah before Haran:
#
#   links:
#     28:
#       - Haran: Haran (son of Terah)
#       - Terah: Terah (son of Nahor)
problem contains sprintf("%s: verse %s: its text does not have these words in this order: %s", [chapter, verse.number, concat(", ", words)]) if {
	some chapter, file in data.docs.briefs
	some verse in file.brief.verses
	words := [word | some link in data.docs.decisions[chapter].links[verse.number]; some word, _ in link]
	not regex.match(concat(".*", [sprintf(`\b%s\b`, [word]) | some word in words]), verse.text)
}
