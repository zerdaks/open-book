package relations

# A person's children: everyone whose father or mother they are, eldest first.
notes[parent].children := [sprintf("[[%s]]", [child]) | some child in eldest(children)] if {
	some parent, children in children_of
}

children_of[trim(person[field], "[]")] contains child if {
	some child, person in data.vault.people
	some field in ["father", "mother"]
}

# eldest puts people in order of birth, and those with no date of birth last.
eldest(people) := [person | some [_, _, person] in sort([age(person) | some person in people])]

age(person) := [0, data.vault.people[person].date_of_birth, person]

age(person) := [1, 0, person] if not data.vault.people[person].date_of_birth
