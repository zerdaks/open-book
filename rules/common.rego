package checks

# "Haran (city)" makes "haran-city".
file_name(name) := trim(regex.replace(regex.replace(lower(name), `['’]`, ""), `[^a-z0-9]+`, "-"), "-")

# link_to("Haran (city)") is "[[haran-city|Haran (city)]]".
link_to(name) := sprintf("[[%s|%s]]", [file_name(name), name])

# names_verse is whether a verse link's name starts with the verse it opens, such as
# "[[genesis-10#^v19|Genesis 10:19–20]]".
names_verse(link) if {
	[[_, chapter, verse, shown_chapter, shown_verse]] := regex.find_all_string_submatch_n(`^\[\[(.+)#\^v(\d+)\|(.+?):(\d+)(?:–.+)?\]\]$`, link, 1)
	file_name(shown_chapter) == chapter
	shown_verse == verse
}

as_list(value) := value if is_array(value)

as_list(value) := [value] if is_string(value)
