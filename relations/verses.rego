package relations

# What stands beside each verse, by chapter and verse, such as "genesis-11" and "v10".
verses[chapter][verse].events := earliest("events", events) if {
	some chapter, by_number in events_at
	some number, events in by_number
	verse := sprintf("v%d", [number])
}

verses[chapter][verse].periods := earliest("periods", periods) if {
	some chapter, by_number in periods_at
	some number, periods in by_number
	verse := sprintf("v%d", [number])
}

verses[chapter][verse].claims := by_name(claims) if {
	some chapter, by_number in claims_at
	some number, claims in by_number
	verse := sprintf("v%d", [number])
}

# The events with verses that start at each verse. Verses are numbers here, so that 2 comes
# before 10.
events_at[chapter][number] contains event if {
	some event, note in data.vault.events
	some link in note.verses
	[chapter, number] := start_of(link)
}

# The claims that quote or are about each verse.
claims_at[chapter][number] contains claim if {
	some claim, note in data.vault.claims
	some property in ["cites_work", "main_subject"]
	some link in note[property]
	[chapter, number] := start_of(link)
}

# "[[genesis-11#^v26|Genesis 11:26–27]]" starts at ["genesis-11", 26].
start_of(link) := [chapter, to_number(verse)] if {
	[[_, chapter, verse]] := regex.find_all_string_submatch_n(`^\[\[(.+)#\^v(\d+)`, link, 1)
}

# A period stands once in each chapter, at the first verse where one of its events starts.
periods_at[chapter][number] contains period if {
	some chapter, by_number in events_at
	some period, events in linked.events.time_period
	data.vault.periods[period]
	number := min({at | some at, starting in by_number; starting & events != set()})
}
