package checks

# A mapping's fields must be in its note's schema, or just write leaves them out of the notes
# without an error.
#
# Wrong, since an event's note has no "loction":
#
#   loction:
#     - decisions.events.{name}.location
problem contains sprintf("%s mapping: no such field: %s", [kind, field]) if {
	some kind, fields in data.internal.write.mappings
	some field, _ in fields
	not data.internal.model[kind].schema.properties[field]
}
