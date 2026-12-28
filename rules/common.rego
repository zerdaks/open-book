package checks

# "Haran (city)" makes "haran-city".
file_name(name) := trim(regex.replace(regex.replace(lower(name), `['’]`, ""), `[^a-z0-9]+`, "-"), "-")

as_list(value) := value if is_array(value)

as_list(value) := [value] if is_string(value)
