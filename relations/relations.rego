package relations

notes[person].children := eldest(children) if some person, children in children_of

notes[person].siblings := eldest({note_of(link) | some link in note.sibling}) if {
	some person, note in data.vault.people
	note.sibling
}

notes[place].born_here := eldest(people) if some place, people in linked.people.place_of_birth

notes[place].died_here := eldest(people) if some place, people in linked.people.place_of_death

notes[place].places := by_name(places) if some place, places in linked.places.located_in

notes[group].members := eldest(people) if some group, people in linked.people.member_of

notes[group].subgroups := by_name(groups) if some group, groups in linked.groups.part_of

# Everyone whose father or mother is the person.
children_of[person] contains child if some child in linked.people.father[person]

children_of[person] contains child if some child in linked.people.mother[person]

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

# note_of returns "abraham" for "[[abraham]]".
note_of(link) := trim(link, "[]")

# eldest links to people in order of birth, then those with no date of birth, then those
# with no note yet.
eldest(people) := [sprintf("[[%s]]", [person]) | some [_, _, person] in sort([age(person) | some person in people])]

age(person) := [0, data.vault.people[person].date_of_birth, person]

age(person) := [1, 0, person] if {
	data.vault.people[person]
	not data.vault.people[person].date_of_birth
}

age(person) := [2, 0, person] if not data.vault.people[person]

by_name(names) := [sprintf("[[%s]]", [name]) | some name in sort(names)]
