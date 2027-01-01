package checks_test

# Each case changes Genesis 11's real decisions or the mappings, or adds notes or relations, and
# the problem it must cause.
cases := {
	"border_places": {
		"borders": {"canaan-land-genesis-10-19": {
			"border_of": "[[canaan-land]]",
			"border_places": ["[[babylon]]", "[[haran-city]]", "[[ur-cty]]"],
		}},
		"problem": "canaan-land-genesis-10-19: [[ur-cty]] is not a place",
	},
	"ids_in_sources: wrong kind": {
		"decisions": [{"op": "replace", "path": "people/Lot/theographic_id", "value": "recgQtoCtBjbsPwAw"}],
		"problem": "Lot: theographic_id is not in the sources: recgQtoCtBjbsPwAw",
	},
	"ids_in_sources: skip": {
		"decisions": [{"op": "add", "path": "skip/recNobody", "value": "everywhere"}],
		"problem": "skip: recNobody is not in the sources",
	},
	"link_kinds": {
		"decisions": [{"op": "replace", "path": "events/Birth of Abraham/location", "value": ["[[shem|Shem]]"]}],
		"problem": "Birth of Abraham: location: [[shem|Shem]] is not one of the places",
	},
	"link_kinds: person": {
		"decisions": [{"op": "replace", "path": "people/Lot/father", "value": "[[ur-city|Ur (city)]]"}],
		"problem": "Lot: father: [[ur-city|Ur (city)]] is not one of the people",
	},
	"link_kinds: place": {
		"decisions": [{"op": "add", "path": "places/Ur (city)/located_in", "value": "[[shem|Shem]]"}],
		"problem": "Ur (city): located_in: [[shem|Shem]] is not one of the places",
	},
	"link_kinds: wrong name": {
		"decisions": [{"op": "replace", "path": "people/Shem/father", "value": "[[noah-son-of-lamech|Noah]]"}],
		"problem": "Shem: father: [[noah-son-of-lamech|Noah]] is not one of the people",
	},
	"link_names: note": {
		"events": {"abraham-goes-to-egypt": {"location": ["[[haran-city|Haran]]"]}},
		"problem": "vault/events/abraham-goes-to-egypt/location/0: [[haran-city|Haran]] has the wrong name",
	},
	"link_names: relations": {
		"relations": {"notes": {"lot": {"siblings": ["[[iscah]]"]}}},
		"problem": "docs/relations/notes/lot/siblings/0: [[iscah]] has the wrong name",
	},
	"link_names: verse in a chapter": {
		"bible": {"genesis": {"genesis-11": "- Verse 1: [[acts-2#^v6|Acts 2:7]] (24)"}},
		"problem": "vault/bible/genesis/genesis-11: [[acts-2#^v6|Acts 2:7]] has the wrong name",
	},
	"link_names: work": {
		"works": {"city-of-god": {"aliases": ["City of God", "De civitate Dei"]}},
		"claims": {"babylon-means-confusion": {"stated_in": "[[city-of-god|De civitate Dei]]"}},
		"problem": "vault/claims/babylon-means-confusion/stated_in: [[city-of-god|De civitate Dei]] has the wrong name",
	},
	"linked_names": {
		"decisions": [{"op": "replace", "path": "links/30", "value": [{"Sarai": "Sarai"}]}],
		"problem": "genesis-11: verse 30: Sarai has no entry",
	},
	"links_both_ways": {
		"decisions": [{"op": "remove", "path": "places/Babylon/said_to_be_the_same_as"}],
		"problem": "Shinar: said_to_be_the_same_as: [[babylon|Babylon]] does not link back",
	},
	"links_match_sources: missing": {
		"decisions": [{"op": "remove", "path": "events/Birth of Abraham/location"}],
		"problem": "Birth of Abraham: location: the sources give [[ur-city|Ur (city)]]",
	},
	"links_match_sources: wrong, despite leave_out": {
		"decisions": [
			{"op": "replace", "path": "events/Birth of Abraham/location", "value": ["[[babylon|Babylon]]"]},
			{"op": "add", "path": "events/Birth of Abraham/leave_out", "value": ["location"]},
		],
		"problem": "Birth of Abraham: location: no source gives [[babylon|Babylon]]",
	},
	"links_match_sources: missing father": {
		"decisions": [{"op": "remove", "path": "people/Lot/father"}],
		"problem": "Lot: father: the sources give [[haran-son-of-terah|Haran (son of Terah)]]",
	},
	"links_match_sources: wrong father": {
		"decisions": [{"op": "replace", "path": "people/Lot/father", "value": "[[abraham|Abraham]]"}],
		"problem": "Lot: father: no source gives [[abraham|Abraham]]",
	},
	"links_match_sources: missing sibling that only TIPNR gives": {
		"decisions": [{"op": "replace", "path": "people/Abraham/sibling", "value": ["[[haran-son-of-terah|Haran (son of Terah)]]", "[[nahor-son-of-terah|Nahor (son of Terah)]]"]}],
		"problem": "Abraham: sibling: the sources give [[sarah|Sarah]]",
	},
	"links_match_sources: wrong place": {
		"decisions": [{"op": "add", "path": "places/Ur (city)/located_in", "value": "[[shinar|Shinar]]"}],
		"problem": "Ur (city): located_in: no source gives [[shinar|Shinar]]",
	},
	"links_match_sources: no entry": {
		"decisions": [{"op": "remove", "path": "people/Noah (son of Lamech)"}],
		"problem": "Shem: father: the sources give recVMHzYdllgvTo09, which has no entry",
	},
	"no_loops": {
		"decisions": [
			{"op": "add", "path": "people/Terah (son of Nahor)/father", "value": "[[abraham|Abraham]]"},
			{"op": "add", "path": "people/Abraham/father", "value": "[[terah-son-of-nahor|Terah (son of Nahor)]]"},
		],
		"problem": "[[abraham|Abraham]] leads back to itself",
	},
	"no_loops: event": {
		"decisions": [{"op": "add", "path": "events/Birth of Shem/follows", "value": "[[birth-of-arphaxad|Birth of Arphaxad]]"}],
		"problem": "[[birth-of-shem|Birth of Shem]] leads back to itself",
	},
	"no_loops: period": {
		"decisions": [
			{"op": "add", "path": "periods/Lifetime of Shem/follows", "value": "[[lifetime-of-arphaxad|Lifetime of Arphaxad]]"},
			{"op": "add", "path": "periods/Lifetime of Arphaxad/follows", "value": "[[lifetime-of-shem|Lifetime of Shem]]"},
		],
		"problem": "[[lifetime-of-shem|Lifetime of Shem]] leads back to itself",
	},
	"openbible": {
		"decisions": [
			{"op": "replace", "path": "places/Haran (city)/theographic_id", "value": ["recyuzIRhPm1IFEu0", "recgQtoCtBjbsPwAw"]},
			{"op": "remove", "path": "places/Haran (city)/openbible"},
		],
		"problem": "Haran (city): openbible must be one of a6cf75c, a6d9af3",
	},
	"openbible: one link": {
		"decisions": [{"op": "remove", "path": "places/Shinar/openbible"}],
		"problem": "Shinar: openbible must be one of af725b1",
	},
	"qualifiers": {
		"decisions": [{"op": "add", "path": "places/Haran", "value": {}}],
		"problem": "Haran needs a qualifier: TIPNR has several with this name",
	},
	"repeated_words": {
		"decisions": [{"op": "remove", "path": "links/27/1"}],
		"problem": "genesis-11: verse 27: Terah is not linked or marked ~ every time",
	},
	"sites: wrong": {
		"decisions": [{"op": "replace", "path": "places/Ur (city)/site", "value": "mc9a69d"}],
		"problem": "Ur (city): site must be one of a78592e, aa01373, m08a591, m240af5",
	},
	"skipped_everywhere": {
		"decisions": [{"op": "add", "path": "skip/recH5aFqTzpwfDSRi", "value": "everywhere"}],
		"problem": "Lot: recH5aFqTzpwfDSRi has an entry, but is skipped everywhere",
	},
	"uncertain: in no other field": {
		"decisions": [{"op": "add", "path": "people/Lot/uncertain", "value": ["[[abraham|Abraham]]"]}],
		"problem": "Lot: uncertain: [[abraham|Abraham]] is not in any other field",
	},
	"uncertain: marked with ? in TIPNR": {
		"decisions": [{"op": "remove", "path": "people/Shem/uncertain"}],
		"problem": "Shem: mother: [[naamah-daughter-of-lamech|Naamah (daughter of Lamech)]] must be in uncertain: TIPNR marks it with ?",
	},
	"unique_file_names": {
		"decisions": [{"op": "add", "path": "places/Haran City", "value": {}}],
		"problem": "haran-city.md is made by more than one entry: Haran (city) in genesis-11's places, Haran City in genesis-11's places",
	},
	"unique_ids": {
		"decisions": [{"op": "replace", "path": "people/Lot/theographic_id", "value": "reccdFYIq50NyxNej"}],
		"problem": "ID reccdFYIq50NyxNej is used by more than one entry: Abraham, Lot",
	},
	"verse_links": {
		"decisions": [{"op": "add", "path": "events/Call of Abraham", "value": {"verses": ["[[genesis-11#^v50|Genesis 11:50]]"]}}],
		"problem": "Call of Abraham: genesis-11 has no verse 50",
	},
	"verse_links: wrong name": {
		"decisions": [{"op": "add", "path": "events/Call of Abraham", "value": {"verses": ["[[genesis-11#^v26|Genesis 11:27]]"]}}],
		"problem": "Call of Abraham: verses: the name of [[genesis-11#^v26|Genesis 11:27]] is not the verse it opens",
	},
	"verse_links: border": {
		"borders": {"ur-city-genesis-11-50": {"verses": ["[[genesis-11#^v50|Genesis 11:50]]"]}},
		"problem": "ur-city-genesis-11-50: genesis-11 has no verse 50",
	},
	"verse_links: border with a wrong name": {
		"borders": {"ur-city-genesis-11-28": {"verses": ["[[genesis-11#^v28|Genesis 12:28]]"]}},
		"problem": "ur-city-genesis-11-28: verses: the name of [[genesis-11#^v28|Genesis 12:28]] is not the verse it opens",
	},
	"verse_links: claim": {
		"claims": {"babylon-means-confusion": {"main_subject": ["[[genesis-11#^v50|Genesis 11:50]]"]}},
		"problem": "babylon-means-confusion: genesis-11 has no verse 50",
	},
	"verse_links: claim with a wrong name": {
		"claims": {"babylon-means-confusion": {"main_subject": ["[[genesis-11#^v9|Genesis 11:10]]"]}},
		"problem": "babylon-means-confusion: verses: the name of [[genesis-11#^v9|Genesis 11:10]] is not the verse it opens",
	},
	"verse_names: person": {
		"decisions": [{"op": "replace", "path": "links/27", "value": []}],
		"problem": "genesis-11: verse 27: Lot@Gen.11.27-2Pe is not linked or skipped",
	},
	"verse_names: place": {
		"decisions": [{"op": "remove", "path": "places/Ur (city)/tipnr_id"}],
		"problem": "genesis-11: verse 28: Ur@Gen.11.28-Neh is not linked or skipped",
	},
	"verse_names: place that only OpenBible finds": {
		"decisions": [{"op": "remove", "path": "skip/a32a4f8"}],
		"problem": "genesis-11: verse 28: a32a4f8 is not linked or skipped",
	},
	"verse_names: verse where OpenBible finds no place": {
		"decisions": [{"op": "remove", "path": "links/30"}],
		"problem": "genesis-11: verse 30: rechda7WMDuW1jBTq is not linked or skipped",
	},
	"verse_names: event": {
		"decisions": [{"op": "remove", "path": "events/Tower of Babel"}],
		"problem": "genesis-11: verse 1: the event recy4o2BxavybTuX6 has no entry",
	},
	"verse_words": {
		"decisions": [{"op": "replace", "path": "links/28", "value": [{"Haran": "Haran (son of Terah)"}, {"Terah": "Terah (son of Nahor)"}]}],
		"problem": "genesis-11: verse 28: its text does not have these words in this order: Haran, Terah",
	},
	"verse_words: no such verse": {
		"decisions": [{"op": "add", "path": "links/33", "value": [{"Lot": "Lot"}]}],
		"problem": "links: genesis-11 has no verse 33",
	},
	"wikidata": {
		"decisions": [{"op": "replace", "path": "places/Haran (city)/wikidata", "value": null}],
		"problem": "Haran (city) needs a wikidata: OpenBible gives Q199547",
	},
	"mapping_fields": {
		"mappings": [{"op": "add", "path": "event/loction", "value": []}],
		"problem": "event mapping: no such field: loction",
	},
}

failed contains name if {
	some name, test in cases
	not causes_problem(test)
}

failed contains "link_names: a work's first name is right" if {
	works := {"city-of-god": {"aliases": ["City of God", "De civitate Dei"]}}
	not data.checks.named_right("[[city-of-god|City of God]]", []) with data.vault.works as works
}

failed contains "link_names: a claim's first name is right" if {
	claims := {"babylon": {"aliases": ["Babylon means Confusion"]}}
	not data.checks.named_right("[[babylon|Babylon means Confusion]]", []) with data.vault.claims as claims
}

causes_problem(test) if {
	decisions := json.patch(data.testdata.decisions, object.get(test, "decisions", []))
	mappings := json.patch(data.internal.write.mappings, object.get(test, "mappings", []))
	test.problem in data.checks.problem with data.docs.decisions as {"genesis-11": decisions}
		with data.docs.briefs as data.testdata.briefs
		with data.internal.write.mappings as mappings
		with data.docs.relations as object.get(test, "relations", {})
		with data.vault.bible as object.get(test, "bible", {})
		with data.vault.borders as object.get(test, "borders", {})
		with data.vault.claims as object.get(test, "claims", {})
		with data.vault.events as object.get(test, "events", {})
		with data.vault.places as data.testdata.places
		with data.vault.works as object.get(test, "works", {})
}
