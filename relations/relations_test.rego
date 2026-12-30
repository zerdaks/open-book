package relations_test

import data.relations

test_file if {
	verses := ["[[genesis-11#^v26|Genesis 11:26]]"]

	relations.file == {
		"notes": {"terah": {"children": ["[[abraham]]"]}, "abraham": {"ancestors": ["[[terah]]"]}},
		"events": ["[[birth-of-abraham]]", "[[a-death]]"],
		"periods": ["[[sojourn]]", "[[a-conquest]]"],
		"verses": {"genesis-11": {"v26": {"events": ["[[birth-of-abraham]]", "[[a-death]]"]}}},
	} with data.vault as {
		"people": {"abraham": {"father": "[[terah]]"}},
		"events": {
			"a-death": {"point_in_time": -1921, "verses": verses},
			"birth-of-abraham": {"point_in_time": -1996, "verses": verses},
		},
		"periods": {"a-conquest": {"start_time": -1451}, "sojourn": {"start_time": -1921}},
	}
}

# Noah and Ham have no note, so their names are in the links to them.
test_links_with_names if {
	relations.notes == {
		"noah": {"children": ["[[shem|Shem]]"]},
		"shem": {
			"siblings": ["[[ham-son-of-noah|Ham (son of Noah)]]"],
			"ancestors": ["[[noah|Noah (son of Lamech)]]"],
		},
	} with data.vault.people as {"shem": {
		"aliases": ["Shem", "Sem"],
		"father": "[[noah|Noah (son of Lamech)]]",
		"sibling": ["[[ham-son-of-noah|Ham (son of Noah)]]"],
	}}
}

test_children if {
	relations.notes.terah.children == ["[[haran]]", "[[abraham]]", "[[nahor]]", "[[sarah]]"] with data.vault.people as {
		"sarah": {"father": "[[terah]]"},
		"abraham": {"father": "[[terah]]", "date_of_birth": -1996},
		"nahor": {"mother": "[[terah]]"},
		"haran": {"father": "[[terah]]", "date_of_birth": -2056},
	}
}

test_children_of_both_parents if {
	{name: note.children | some name, note in relations.notes} == {
		"abraham": ["[[ishmael]]", "[[isaac]]"],
		"sarah": ["[[isaac]]"],
	} with data.vault.people as {
		"abraham": {},
		"isaac": {"father": "[[abraham]]", "mother": "[[sarah]]", "date_of_birth": -1896},
		"ishmael": {"father": "[[abraham]]", "date_of_birth": -1910},
	}
}

# Nahor and Lot's daughter have no note. Isaac's line goes through his father, not his mother.
test_ancestors if {
	{name: note.ancestors | some name, note in relations.notes} == {
		"abraham": ["[[nahor]]", "[[terah]]"],
		"isaac": ["[[nahor]]", "[[terah]]", "[[abraham]]"],
		"moab": ["[[daughter-of-lot]]"],
		"ruth": ["[[daughter-of-lot]]", "[[moab]]"],
		"terah": ["[[nahor]]"],
	} with data.vault.people as {
		"abraham": {"father": "[[terah]]"},
		"isaac": {"father": "[[abraham]]", "mother": "[[sarah]]"},
		"lot": {},
		"moab": {"mother": "[[daughter-of-lot]]"},
		"ruth": {"mother": "[[moab]]"},
		"sarah": {},
		"terah": {"father": "[[nahor]]"},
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

# Border c is placed by its earliest verse, and a comes before e by file name.
test_borders if {
	relations.notes == {
		"canaan": {"borders": ["[[d]]", "[[c]]", "[[b]]", "[[a]]", "[[e]]"]},
		"judah": {"borders": ["[[f]]"]},
	} with data.vault.borders as {
		"a": {"border_of": "[[canaan]]", "verses": ["[[numbers-34#^v2|Numbers 34:2]]"]},
		"b": {"border_of": "[[canaan]]", "verses": ["[[genesis-10#^v19|Genesis 10:19]]"]},
		"c": {"border_of": "[[canaan]]", "verses": ["[[joshua-1#^v4|Joshua 1:4]]", "[[genesis-10#^v5|Genesis 10:5]]"]},
		"d": {"border_of": "[[canaan]]", "verses": ["[[genesis-9#^v20|Genesis 9:20]]"]},
		"e": {"border_of": "[[canaan]]", "verses": ["[[numbers-34#^v2|Numbers 34:2]]"]},
		"f": {"border_of": "[[judah]]", "verses": ["[[genesis-1#^v1|Genesis 1:1]]"]},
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

# Sarah has only a period, and the flood is at Ararat.
test_events_of_a_person_or_group if {
	verses := ["[[genesis-11#^v26|Genesis 11:26]]"]

	relations.notes == {
		"abraham": {"events": ["[[birth-of-abraham]]", "[[abraham-enters-canaan]]"]},
		"ararat": {"events": ["[[flood]]"]},
		"hebrews": {"events": ["[[exodus]]"]},
		"sarah": {"periods": ["[[lifetime-of-sarah]]"]},
		"terah": {"events": ["[[birth-of-abraham]]"]},
	} with data.vault as {
		"events": {
			"abraham-enters-canaan": {"point_in_time": -1921, "participant": ["[[abraham]]"], "verses": verses},
			"birth-of-abraham": {"point_in_time": -1996, "participant": ["[[terah]]", "[[abraham]]"], "verses": verses},
			"exodus": {"point_in_time": -1491, "participant": ["[[hebrews]]"], "verses": verses},
			"flood": {"point_in_time": -2348, "location": ["[[ararat]]"], "verses": verses},
		},
		"periods": {"lifetime-of-sarah": {"participant": ["[[sarah]]"]}},
	}
}

test_events_at_a_place if {
	relations.notes == {
		"canaan-land": {"events": ["[[enters-canaan]]"]},
		"haran-city": {"events": ["[[enters-canaan]]", "[[death-of-terah]]", "[[a-late-event]]"]},
	} with data.vault.events as {
		"death-of-terah": {
			"point_in_time": -1921,
			"location": ["[[haran-city]]"],
			"verses": ["[[genesis-11#^v32|Genesis 11:32]]"],
		},
		"enters-canaan": {
			"point_in_time": -1921,
			"location": ["[[canaan-land]]", "[[haran-city]]"],
			"verses": ["[[genesis-11#^v31|Genesis 11:31]]"],
		},
		"a-late-event": {
			"point_in_time": -1900,
			"location": ["[[haran-city]]"],
			"verses": ["[[genesis-11#^v1|Genesis 11:1]]"],
		},
	}
}

test_events_in_a_period if {
	verses := ["[[genesis-11#^v24|Genesis 11:24]]"]

	relations.notes == {"lifetime-of-terah": {"events": ["[[birth-of-terah]]", "[[a-death-of-terah]]"]}} with data.vault.events as {
		"birth-of-terah": {"point_in_time": -2126, "time_period": "[[lifetime-of-terah]]", "verses": verses},
		"a-death-of-terah": {"point_in_time": -1921, "time_period": "[[lifetime-of-terah]]", "verses": verses},
		"tower-of-babel": {"point_in_time": -2246, "verses": verses},
	}
}

# Sarah has only an event.
test_periods if {
	relations.notes == {
		"abraham": {"periods": ["[[lifetime-of-abraham]]", "[[a-sojourn]]"]},
		"hebrews": {"periods": ["[[a-sojourn]]"]},
		"sarah": {"events": ["[[birth-of-sarah]]"]},
	} with data.vault as {
		"events": {"birth-of-sarah": {"participant": ["[[sarah]]"]}},
		"periods": {
			"a-sojourn": {"start_time": -1921, "end_time": -1491, "participant": ["[[abraham]]", "[[hebrews]]"]},
			"lifetime-of-abraham": {"start_time": -1996, "end_time": -1821, "participant": ["[[abraham]]"]},
		},
	}
}

# The frogs are part of the plagues, not of the exodus too.
test_parts if {
	verses := ["[[exodus-7#^v14|Exodus 7:14]]"]

	relations.notes == {
		"exodus": {"parts": ["[[plagues]]", "[[a-sea-parted]]"]},
		"plagues": {"parts": ["[[frogs]]"]},
	} with data.vault.events as {
		"exodus": {"point_in_time": -1491, "verses": verses},
		"a-sea-parted": {"point_in_time": -1490, "part_of": "[[exodus]]", "verses": verses},
		"plagues": {"point_in_time": -1491, "part_of": "[[exodus]]", "verses": verses},
		"frogs": {"point_in_time": -1491, "part_of": "[[plagues]]", "verses": verses},
	}
}

test_events_followed_by if {
	verses := ["[[genesis-11#^v18|Genesis 11:18]]"]

	relations.notes == {
		"birth-of-peleg": {"followed_by": ["[[birth-of-reu]]", "[[a-death]]"]},
		"birth-of-reu": {"followed_by": ["[[birth-of-serug]]"]},
	} with data.vault.events as {
		"birth-of-peleg": {"point_in_time": -2247, "verses": verses},
		"birth-of-reu": {"point_in_time": -2217, "follows": "[[birth-of-peleg]]", "verses": verses},
		"a-death": {"point_in_time": -2008, "follows": "[[birth-of-peleg]]", "verses": verses},
		"birth-of-serug": {"point_in_time": -2185, "follows": "[[birth-of-reu]]", "verses": verses},
	}
}

test_periods_followed_by if {
	relations.notes == {"sojourn": {"followed_by": ["[[wilderness]]", "[[a-conquest]]"]}} with data.vault.periods as {
		"sojourn": {"start_time": -1921, "end_time": -1491},
		"wilderness": {"start_time": -1491, "end_time": -1451, "follows": "[[sojourn]]"},
		"a-conquest": {"start_time": -1451, "end_time": -1444, "follows": "[[sojourn]]"},
	}
}
