package checks

# "Haran (city)" makes "haran-city".
file_name(name) := trim(regex.replace(regex.replace(lower(name), `['’]`, ""), `[^a-z0-9]+`, "-"), "-")

# link_to("Haran (city)") is "[[haran-city|Haran (city)]]".
link_to(name) := sprintf("[[%s|%s]]", [file_name(name), name])

as_list(value) := value if is_array(value)

as_list(value) := [value] if is_string(value)
