package checks

# Two entries with the same file name would overwrite each other's note.
problem contains sprintf("%s.md is made by more than one entry: %s", [file, concat(", ", entries)]) if {
    some file, entries in made_by
    count(entries) > 1
}

made_by[file_name(name)] contains sprintf("%s in %s's %s", [name, chapter, kind]) if {
    some kind in ["people", "places", "groups", "events", "periods"]
    some name, _ in data.docs.decisions[chapter][kind]
}

# "Haran (city)" makes "haran-city".
file_name(name) := trim(regex.replace(regex.replace(lower(name), `['’]`, ""), `[^a-z0-9]+`, "-"), "-")
