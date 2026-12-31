package relations_test

import data.relations

test_two_events_at_one_verse if {
	verses := ["[[genesis-12#^v1|Genesis 12:1]]"]

	relations.verses == {"genesis-12": {"v1": {"events": ["[[journey]]", "[[a-call]]"]}}} with data.vault.events as {
		"a-call": {"point_in_time": -1920, "verses": verses},
		"journey": {"point_in_time": -1921, "verses": verses},
	}
}

test_event_in_two_chapters if {
	relations.verses == {
		"genesis-11": {"v31": {"events": ["[[journey]]"], "periods": ["[[sojourn]]"]}},
		"genesis-12": {
			"v1": {"events": ["[[journey]]"], "periods": ["[[sojourn]]"]},
			"v14": {"events": ["[[journey]]"]},
		},
	} with data.vault as {
		"events": {"journey": {"point_in_time": -1921, "time_period": "[[sojourn]]", "verses": [
			"[[genesis-11#^v31|Genesis 11:31–32]]",
			"[[genesis-12#^v1|Genesis 12:1–9]]",
			"[[genesis-12#^v14|Genesis 12:14]]",
		]}},
		"periods": {"sojourn": {"start_time": -1921}},
	}
}

# The flood's period has no note.
test_periods_beside_verses if {
	relations.verses == {"genesis-12": {
		"v2": {"events": ["[[altar]]", "[[flood]]", "[[journey]]"], "periods": ["[[sojourn]]", "[[a-lifetime]]"]},
		"v10": {"events": ["[[famine]]"]},
	}} with data.vault as {
		"events": {
			"altar": {"time_period": "[[sojourn]]", "verses": ["[[genesis-12#^v2|Genesis 12:2]]"]},
			"famine": {"time_period": "[[sojourn]]", "verses": ["[[genesis-12#^v10|Genesis 12:10]]"]},
			"flood": {"time_period": "[[no-note]]", "verses": ["[[genesis-12#^v2|Genesis 12:2]]"]},
			"journey": {"time_period": "[[a-lifetime]]", "verses": ["[[genesis-12#^v2|Genesis 12:2]]"]},
		},
		"periods": {"a-lifetime": {"start_time": -1900}, "sojourn": {"start_time": -1921}},
	}
}

test_claims_beside_verses if {
	relations.verses == {
		"genesis-10": {"v10": {"claims": ["[[babylon|Babylon means Confusion]]"]}},
		"genesis-11": {
			"v1": {"claims": ["[[tongues|One language]]"]},
			"v9": {"claims": ["[[babylon|Babylon means Confusion]]", "[[tongues|One language]]"]},
		},
	} with data.vault as {"claims": {
		"tongues": {"aliases": ["One language"], "main_subject": [
			"[[genesis-11#^v1|Genesis 11:1–4]]",
			"[[genesis-11#^v9|Genesis 11:9]]",
		]},
		"babylon": {
			"aliases": ["Babylon means Confusion"],
			"cites_work": ["[[genesis-11#^v9|Genesis 11:9]]"],
			"main_subject": ["[[genesis-10#^v10|Genesis 10:10]]"],
		},
	}}
}
