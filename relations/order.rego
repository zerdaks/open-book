package relations

# The events and the periods in order: by year, then first verse, then file name, with those
# with no year last. But in the same year, one comes after the one it follows.
#
# So it is moved up to just before the first of those that follow it, directly or through
# others.
in_order[kind] := [name | some [_, _, name] in sort([[position, steps, name] |
	some name, _ in data.vault[kind]
	position := min({by_date[kind][other] | some other in graph.reachable(followers[kind], {name})})
	steps := count(graph.reachable(followed[kind], {name})) # how many it comes after
])] if some kind in ["events", "periods"]

# Each one's position by date alone.
by_date[kind][name] := position if {
	some kind in ["events", "periods"]
	rows := sort([[year(note) == 0, year(note), first_verse(note), file] | some file, note in data.vault[kind]])
	some position, [_, _, _, name] in rows
}

# year is 0 if there is none.
year(note) := object.get(note, "point_in_time", object.get(note, "start_time", 0))

# The one that each follows, if it is in the same year.
followed[kind][name] := {other |
	other := note_of(note.follows)
	year(data.vault[kind][other]) == year(note)
	year(note) != 0
} if {
	some kind in ["events", "periods"]
	some name, note in data.vault[kind]
}

followers[kind][name] := {other | some other, before in followed[kind]; name in before} if {
	some kind in ["events", "periods"]
	some name, _ in data.vault[kind]
}

# first_verse is [0, 11, 26] for Genesis 11:26, and [] for a period, which has no verses.
first_verse(note) := min({verse_place(link) | some link in note.verses}) if note.verses

first_verse(note) := [] if not note.verses

# "[[genesis-11#^v26|Genesis 11:26–27]]" is [0, 11, 26].
verse_place(link) := [position, to_number(chapter), to_number(verse)] if {
	[_, book, chapter, verse] := regex.find_all_string_submatch_n(`^\[\[(.+)-(\d+)#\^v(\d+)`, link, 1)[0]
	books[position] == book
}
