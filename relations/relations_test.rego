package relations_test

import data.relations

test_children if {
	relations.notes.terah.children == ["[[haran]]", "[[abraham]]", "[[nahor]]", "[[sarah]]"] with data.vault.people as {
		"sarah": {"father": "[[terah]]"},
		"abraham": {"father": "[[terah]]", "date_of_birth": -1996},
		"nahor": {"mother": "[[terah]]"},
		"haran": {"father": "[[terah]]", "date_of_birth": -2056},
	}
}
