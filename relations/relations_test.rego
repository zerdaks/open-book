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

test_children_of_both_parents if {
	relations.notes == {
		"abraham": {"children": ["[[ishmael]]", "[[isaac]]"]},
		"sarah": {"children": ["[[isaac]]"]},
	} with data.vault.people as {
		"abraham": {},
		"isaac": {"father": "[[abraham]]", "mother": "[[sarah]]", "date_of_birth": -1896},
		"ishmael": {"father": "[[abraham]]", "date_of_birth": -1910},
	}
}
