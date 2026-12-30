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

test_siblings if {
	relations.notes == {"james": {"siblings": [
		"[[born-5-bc]]",
		"[[born-5-bc-too]]",
		"[[born-ad-30]]",
		"[[no-date]]",
		"[[a-no-note]]",
		"[[no-note]]",
	]}} with data.vault.people as {
		"james": {"sibling": [
			"[[no-note]]",
			"[[no-date]]",
			"[[born-ad-30]]",
			"[[born-5-bc-too]]",
			"[[born-5-bc]]",
			"[[a-no-note]]",
		]},
		"no-date": {},
		"born-ad-30": {"date_of_birth": 30},
		"born-5-bc": {"date_of_birth": -5},
		"born-5-bc-too": {"date_of_birth": -5},
	}
}

test_born_here_and_died_here if {
	relations.notes == {
		"ur-city": {
			"born_here": ["[[nahor]]", "[[abraham]]", "[[haran]]"],
			"died_here": ["[[haran]]"],
		},
		"haran-city": {"died_here": ["[[terah]]", "[[nahor]]"]},
	} with data.vault.people as {
		"abraham": {"place_of_birth": "[[ur-city]]", "date_of_birth": -1996},
		"haran": {"place_of_birth": "[[ur-city]]", "place_of_death": "[[ur-city]]"}, # no date of birth
		"nahor": {"place_of_birth": "[[ur-city]]", "place_of_death": "[[haran-city]]", "date_of_birth": -2000},
		"terah": {"place_of_death": "[[haran-city]]", "date_of_birth": -2126},
	}
}

# Hebron is only in Judah's list, not in Canaan's too.
test_places if {
	relations.notes == {
		"canaan-land": {"places": ["[[bethel]]", "[[judah]]"]},
		"judah": {"places": ["[[hebron]]"]},
	} with data.vault.places as {
		"canaan-land": {},
		"judah": {"located_in": "[[canaan-land]]"},
		"bethel": {"located_in": "[[canaan-land]]"},
		"hebron": {"located_in": "[[judah]]"},
	}
}

# Gershon is a member of the Levites, not of the Hebrews too.
test_members if {
	relations.notes == {
		"hebrews": {
			"members": ["[[abraham]]", "[[isaac]]", "[[aaron]]"],
			"subgroups": ["[[levites]]"],
		},
		"levites": {"members": ["[[gershon]]"]},
		"semites": {"members": ["[[abraham]]"]},
	} with data.vault as {
		"people": {
			"aaron": {"member_of": ["[[hebrews]]"]}, # no date of birth
			"isaac": {"member_of": ["[[hebrews]]"], "date_of_birth": -1896},
			"abraham": {"member_of": ["[[semites]]", "[[hebrews]]"], "date_of_birth": -1996},
			"gershon": {"member_of": ["[[levites]]"]},
			"pharaoh": {},
		},
		"groups": {"hebrews": {}, "levites": {"part_of": "[[hebrews]]"}},
	}
}

# The Kohathites are part of the Levites, not of the Hebrews too.
test_subgroups if {
	relations.notes == {
		"hebrews": {"subgroups": ["[[benjamites]]", "[[levites]]"]},
		"levites": {"subgroups": ["[[kohathites]]"]},
	} with data.vault.groups as {
		"hebrews": {},
		"levites": {"part_of": "[[hebrews]]"},
		"benjamites": {"part_of": "[[hebrews]]"},
		"kohathites": {"part_of": "[[levites]]"},
	}
}
