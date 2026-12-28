package checks

# Someone with an entry can't be skipped everywhere, or verse_names would never ask for their
# links.
#
# Wrong, since Lot has an entry:
#
#   people:
#     Lot:
#       theographic_id: recH5aFqTzpwfDSRi
#   skip:
#     recH5aFqTzpwfDSRi: everywhere
problem contains sprintf("%s: %s has an entry, but is skipped everywhere", [concat(", ", names), id]) if {
	some [_, id], names in used_by
	data.docs.decisions[_].skip[id] == "everywhere"
}
