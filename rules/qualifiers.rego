package checks

# A name that TIPNR gives to several people or places needs a qualifier, such as
# "Haran (city)".
#
# Wrong, since TIPNR has several called Haran:
#
#   places:
#     Haran:
problem contains sprintf("%s needs a qualifier: TIPNR has several with this name", [name]) if {
	some name, _ in data.docs.decisions[_][_]
	count(tipnr_ids_by_name[name]) > 1
}

tipnr_ids_by_name[name] contains id if {
	# Not tribes, which have no entries of their own.
	some kind in ["people", "places", "others"]
	some id in all_ids.tipnr[kind]
	name := split(id, "@")[0]
}
