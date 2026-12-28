package checks

# A map's fields must be in its note's schema. If one is misspelled, such as "loction"
# in event.yaml, just write leaves it out of the notes without an error.
problem contains sprintf("%s map: no such field: %s", [kind, field]) if {
    some kind, fields in data.internal.write.maps
    some field, _ in fields
    not data.internal.model[kind].schema.properties[field]
}
