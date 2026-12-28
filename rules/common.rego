package checks

# "Haran (city)" makes "haran-city".
file_name(name) := trim(regex.replace(regex.replace(lower(name), `['’]`, ""), `[^a-z0-9]+`, "-"), "-")

as_list(value) := value if is_array(value)

as_list(value) := [value] if is_string(value)

# The OpenBible places that a place's Theographic records link to.
linked_openbible_ids(entry) := {id |
	some record in as_list(entry.theographic_id)
	link := data.docs.briefs[_].brief.theographic.places[record].fields.openbible_uri
	id := trim_prefix(link, "https://www.openbible.info/geo/ancient/")
}
