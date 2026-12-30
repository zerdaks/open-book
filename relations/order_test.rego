package relations_test

import data.relations

# The first verse in early is the last in its list.
test_events_in_order if {
	early := ["[[exodus-2#^v1|Exodus 2:1]]", "[[genesis-11#^v9|Genesis 11:9]]"]
	late := ["[[genesis-11#^v10|Genesis 11:10]]"]

	relations.in_order.events == [
		"oldest",
		"span",
		"same-first",
		"same-a",
		"same-b",
		"ad",
		"no-year",
	] with data.vault.events as {
		"ad": {"point_in_time": 30, "verses": early},
		"no-year": {"verses": early},
		"same-b": {"point_in_time": -1921, "verses": late},
		"same-a": {"point_in_time": -1921, "verses": late},
		"same-first": {"point_in_time": -1921, "verses": early},
		"span": {"start_time": -2000, "end_time": -1900, "verses": late},
		"oldest": {"point_in_time": -2246, "verses": late},
	}
}

test_no_events if {
	relations.in_order.events == [] with data.vault as {}
}

test_periods_in_order if {
	relations.in_order.periods == ["oldest", "a", "b", "no-year"] with data.vault.periods as {
		"b": {"start_time": -1996, "end_time": -1821},
		"a": {"start_time": -1996, "end_time": -1800},
		"no-year": {},
		"oldest": {"start_time": -2446, "end_time": -1846},
	}
}

# The visit to Jesus has an earlier verse than the visit to Herod, which it follows.
test_events_after_the_one_they_follow if {
	relations.in_order.events == [
		"birth-of-jesus",
		"wise-men-visit-herod",
		"wise-men-visit-jesus",
		"flight-to-egypt",
		"undated-a",
		"undated-b",
	] with data.vault.events as {
		"birth-of-jesus": {"point_in_time": -4, "verses": ["[[luke-2#^v1|Luke 2:1]]"]},
		"flight-to-egypt": {"point_in_time": -3, "follows": "[[wise-men-visit-herod]]", "verses": ["[[matthew-2#^v1|Matthew 2:1]]"]},
		"undated-a": {"follows": "[[undated-b]]", "verses": ["[[genesis-1#^v1|Genesis 1:1]]"]},
		"undated-b": {"verses": ["[[genesis-2#^v1|Genesis 2:1]]"]},
		"wise-men-visit-herod": {"point_in_time": -4, "follows": "[[birth-of-jesus]]", "verses": ["[[matthew-2#^v1|Matthew 2:1]]"]},
		"wise-men-visit-jesus": {"point_in_time": -4, "follows": "[[wise-men-visit-herod]]", "verses": ["[[matthew-1#^v1|Matthew 1:1]]"]},
	}
}

test_event_after_one_followed_through_another if {
	relations.in_order.events == ["birth-of-jesus", "wise-men-visit-herod", "wise-men-visit-jesus"] with data.vault.events as {
		"birth-of-jesus": {"point_in_time": -4, "verses": ["[[luke-2#^v1|Luke 2:1]]"]},
		"wise-men-visit-herod": {"point_in_time": -4, "follows": "[[birth-of-jesus]]", "verses": ["[[matthew-2#^v1|Matthew 2:1]]"]},
		"wise-men-visit-jesus": {"point_in_time": -4, "follows": "[[wise-men-visit-herod]]", "verses": ["[[matthew-2#^v1|Matthew 2:1]]"]},
	}
}

test_undated_stay_last if {
	verses := ["[[genesis-11#^v1|Genesis 11:1]]"]
	want := ["dated", "later", "undated-a", "undated-b"]

	relations.in_order == {"events": want, "periods": want} with data.vault as {
		"events": {
			"dated": {"point_in_time": -1996, "follows": "[[undated-b]]", "verses": verses},
			"later": {"point_in_time": -1921, "verses": verses},
			"undated-a": {"follows": "[[undated-b]]", "verses": verses},
			"undated-b": {"verses": verses},
		},
		"periods": {
			"dated": {"start_time": -1996, "follows": "[[undated-b]]"},
			"later": {"start_time": -1921},
			"undated-a": {"follows": "[[undated-b]]"},
			"undated-b": {},
		},
	}
}

test_period_after_the_one_it_follows if {
	relations.in_order.periods == ["b", "a"] with data.vault.periods as {
		"a": {"start_time": -1491, "end_time": -1451, "follows": "[[b]]"},
		"b": {"start_time": -1491, "end_time": -1490},
	}
}
