package relations

# What docs/relations.json holds: each note's lists, every event and period in order, and
# what stands beside each verse.
file := {
	"notes": notes,
	"events": links(in_order.events),
	"periods": links(in_order.periods),
	"verses": verses,
}

notes[person].children := eldest(children) if some person, children in children_of

notes[person].siblings := eldest({note_of(link) | some link in note.sibling}) if {
	some person, note in data.vault.people
	note.sibling
}

notes[person].ancestors := links(array.reverse(line)) if {
	some person in object.keys(data.vault.people)
	some path in graph.reachable_paths(parent, {person})
	line := array.slice(path, 1, count(path)) # without the person
	line != []
}

notes[place].born_here := eldest(people) if some place, people in linked.people.place_of_birth

notes[place].died_here := eldest(people) if some place, people in linked.people.place_of_death

notes[place].places := by_name(places) if some place, places in linked.places.located_in

notes[place].borders := links([name | some [_, name] in sort(rows)]) if {
	some place, borders in linked.borders.border_of
	rows := [[first_verse(data.vault.borders[name]), name] | some name in borders]
}

notes[group].members := eldest(people) if some group, people in linked.people.member_of

notes[group].subgroups := by_name(groups) if some group, groups in linked.groups.part_of

notes[name].events := earliest("events", events) if some name, events in events_of

notes[name].periods := earliest("periods", periods) if some name, periods in linked.periods.participant

notes[event].parts := earliest("events", events) if some event, events in linked.events.part_of

notes[event].followed_by := earliest("events", events) if some event, events in linked.events.follows

notes[period].followed_by := earliest("periods", periods) if some period, periods in linked.periods.follows

# Everyone whose father or mother is the person.
children_of[person] contains child if some child in linked.people.father[person]

children_of[person] contains child if some child in linked.people.mother[person]

# Each person's father, or their mother if they have no father. Someone with neither, or with
# no note yet, needs an empty entry, or OPA's walk leaves them out.
parent[person] := [note_of(note.father)] if some person, note in data.vault.people

parent[person] := [note_of(note.mother)] if {
	some person, note in data.vault.people
	not note.father
}

parent[person] := [] if {
	some person in (object.keys(data.vault.people) | object.keys(children_of))
	not data.vault.people[person].father
	not data.vault.people[person].mother
}

# The events that a person or group took part in, that happened at a place, or that belong to
# a period.
events_of[name] contains event if some event in linked.events.participant[name]

events_of[name] contains event if some event in linked.events.location[name]

events_of[name] contains event if some event in linked.events.time_period[name]

# linked holds the notes that link to each note, by their kind and the property. So
# linked.people.father.abraham is everyone whose father is Abraham.
linked[kind][property][note_of(link)] contains name if {
	some kind, notes in data.vault
	some name, note in notes
	some property, value in note
	some link in links_in(value)
}

links_in(value) := [link | some link in value; startswith(link, "[[")] if is_array(value)

links_in(value) := [value] if startswith(value, "[[")

# note_of returns "abraham" for "[[abraham|Abraham]]" or "[[abraham]]".
note_of(link) := split(trim(link, "[]"), "|")[0]

# eldest links to people in order of birth, then those with no date of birth, then those
# with no note yet.
eldest(people) := links([person | some [_, _, person] in sort([age(person) | some person in people])])

age(person) := [0, data.vault.people[person].date_of_birth, person]

age(person) := [1, 0, person] if {
	data.vault.people[person]
	not data.vault.people[person].date_of_birth
}

age(person) := [2, 0, person] if not data.vault.people[person]

by_name(names) := links(sort(names))

# earliest links to events or periods in their order.
earliest(kind, names) := links([name | some name in in_order[kind]; name in names])

# links returns ["[[haran-city|Haran (city)]]"] for ["haran-city"].
links(names) := [link_to(name) | some name in names]

link_to(name) := sprintf("[[%s|%s]]", [name, shown_name[name]])

# A border has no name to show.
link_to(name) := sprintf("[[%s]]", [name]) if not shown_name[name]

# Each note's name, such as "Haran (city)" for "haran-city".
shown_name[name] := note.aliases[0] if some name, note in data.vault[_]

# The name of someone or something with no note yet is in the links to it.
shown_name[note_of(link)] := shown if {
	some link in links_in(data.vault[_][_][_])
	not contains(link, "#") # a link to a verse
	[_, shown] := split(trim(link, "[]"), "|")
}
