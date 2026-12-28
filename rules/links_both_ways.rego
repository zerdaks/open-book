package checks

# Two places said to be the same must link to each other, and so must spouses and siblings.
#
# Wrong, since Babylon does not link back to Shinar:
#
#   Shinar:
#     said_to_be_the_same_as: ["[[babylon]]"]
#   Babylon:
problem contains sprintf("%s: %s: %s does not link back", [name, field, link]) if {
	some name, entry in data.docs.decisions[_][_]
	some field in ["said_to_be_the_same_as", "spouse", "sibling"]
	some link in entry[field]
	not links_back(link, field, name)
}

links_back(link, field, name) if {
	some other, entry in data.docs.decisions[_][_]
	file_name(other) == file_name(link)
	some back in entry[field]
	file_name(back) == file_name(name)
}
