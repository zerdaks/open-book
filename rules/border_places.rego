package checks

# A border's region and places must each have a note in vault/places.
#
# Wrong, since Ur's note is ur-city.md:
#
#   border_places:
#     - "[[babylon]]"
#     - "[[haran-city]]"
#     - "[[ur-cty]]"
problem contains sprintf("%s: %s is not a place", [name, link]) if {
	some name, border in data.vault.borders
	some link in array.concat([border.border_of], border.border_places)
	not data.vault.places[trim(link, "[]")]
}
