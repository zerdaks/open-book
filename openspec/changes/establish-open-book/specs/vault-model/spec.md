# Spec Delta

## Purpose

Defines how the Open Book vault is organised and what its notes contain, so that it works fully in Obsidian on its own and can be read reliably by the reading site and the import agent.

## ADDED Requirements

### Requirement: Vault is a self-contained Obsidian folder
The vault SHALL live in the `vault/` folder of the repository and contain only notes and Obsidian settings, so that opening `vault/` in Obsidian shows no tooling, site or specification files.

#### Scenario: Opening the vault in Obsidian
- **WHEN** a user opens `vault/` as a vault in Obsidian
- **THEN** search, the graph view and backlinks include only Bible chapter notes and annotation notes

### Requirement: File and folder names have no spaces
Every file and folder name SHALL be a slug: lowercase, with words joined by hyphens and punctuation dropped. A note's readable name SHALL be kept in its front matter, not its file name.

#### Scenario: Book name with spaces
- **WHEN** the agent imports chapter 2 of Song of Songs
- **THEN** its note is at `vault/bible/song-of-songs/song-of-songs-2.md`

#### Scenario: Book name starting with a number
- **WHEN** the agent imports chapter 17 of 1 Samuel
- **THEN** its note is at `vault/bible/1-samuel/1-samuel-17.md`

### Requirement: Folder per note type
The vault SHALL hold scripture in `bible/<book>/` and annotation notes in one folder per type: `people/`, `places/`, `groups/`, `events/` and `periods/`. Cross-references SHALL NOT have notes of their own.

#### Scenario: Locating a chapter note
- **WHEN** Genesis 12 has been imported
- **THEN** its note is at `vault/bible/genesis/genesis-12.md`

#### Scenario: Locating an annotation note
- **WHEN** Abraham has been imported
- **THEN** his note is at `vault/people/abraham.md`

### Requirement: One chapter per note
Each chapter of scripture SHALL be exactly one note, named `<book>-<chapter>`.

#### Scenario: Chapter note name
- **WHEN** the agent imports the first chapter of Exodus
- **THEN** it creates one note named `exodus-1`

### Requirement: Each verse is an addressable block
Each verse in a chapter note SHALL be its own line, starting with its verse number and ending with a block ID of the form `^v<number>`, so that any note can link to a single verse with `[[<book>-<chapter>#^v<number>]]`.

#### Scenario: Linking to a verse
- **WHEN** a note links to `[[genesis-12#^v1]]`
- **THEN** Obsidian navigates to verse 1 of Genesis 12

#### Scenario: Block IDs hidden in reading view
- **WHEN** a chapter note is shown in Obsidian's reading view
- **THEN** the verse text appears without its block ID

### Requirement: Names are linked in the verse text
Each mention of a person, place or group in a verse SHALL be an Obsidian link to that entity's note, displaying the name exactly as the translation writes it. Names and titles of God and the Holy Spirit, and titles that can refer to God or to Jesus, SHALL NOT be linked. Jesus SHALL be linked as a person, by name.

#### Scenario: Divine name left unlinked
- **WHEN** Genesis 12:1 reads "Then the LORD said to Abram"
- **THEN** "the LORD" is plain text and "Abram" is a link

#### Scenario: Jesus linked by name only
- **WHEN** a verse reads "the Lord Jesus Christ"
- **THEN** it contains `the Lord [[jesus|Jesus Christ]]`

#### Scenario: Name differs from note name
- **WHEN** Genesis 12:1 mentions "Abram" and his note is `abraham`
- **THEN** the verse contains `[[abraham|Abram]]` and reads "Abram"

#### Scenario: Entity not yet imported
- **WHEN** a verse mentions an entity whose note does not exist yet
- **THEN** the link is still written, and Obsidian shows it as unresolved until the note is created

### Requirement: Cross-references at the foot of the chapter note
Cross-references SHALL be listed in a `## Cross-references` section at the end of the chapter note, grouped by the verse they start from, each pointing at a verse block in another chapter and displaying the verse's readable reference. A cross-reference SHALL be stored only in the chapter it starts from.

#### Scenario: Cross-reference listed once
- **WHEN** Genesis 12:1 cross-references Hebrews 11:8 with a score of 24
- **THEN** the Genesis 12 note lists `[[hebrews-11#^v8|Hebrews 11:8]] (24)` under verse 1, and the Hebrews 11 note does not list it back

### Requirement: Cross-references carry their score
Each cross-reference SHALL be followed by its score in brackets, as OpenBible.info publishes it, and a verse's cross-references SHALL be listed from the highest score to the lowest. None SHALL be left out for its score, so that readers can judge for themselves.

#### Scenario: Cross-reference readers voted down
- **WHEN** a cross-reference has a score of -2
- **THEN** it is listed after those with higher scores, followed by `(-2)`

### Requirement: Note names are plain and unique
Each annotation note SHALL be named by the slug of its common name. When two entities share a name, each SHALL be qualified by appending the slug of the shortest distinguishing description.

#### Scenario: Unique name
- **WHEN** only one Abraham exists in the vault
- **THEN** his note is named `abraham`

#### Scenario: Shared name
- **WHEN** two people are named Zechariah
- **THEN** their notes carry qualifiers, such as `zechariah-son-of-jehoiada` and `zechariah-prophet`

### Requirement: Readable and alternative names are aliases
Each note SHALL list its readable name first in the `aliases` property, followed for annotation notes by their other names, so that Obsidian's link suggestions and search find the note under any of them and the site can show the readable name.

#### Scenario: Readable name of a chapter note
- **WHEN** the agent creates `genesis-12`
- **THEN** its `aliases` starts with `Genesis 12`

#### Scenario: Readable name of a qualified note
- **WHEN** the agent creates `zechariah-prophet`
- **THEN** its `aliases` starts with `Zechariah (prophet)`

#### Scenario: Searching by an alternative name
- **WHEN** the `abraham` note lists `Abraham` and `Abram` in `aliases`
- **THEN** searching or linking "Abram" in Obsidian offers the `abraham` note

### Requirement: Front matter uses Wikidata's vocabulary
Annotation note properties SHALL be named after Wikidata properties, using the property's English label in lowercase with spaces replaced by underscores. Every annotation note SHALL state its type in `instance_of`.

#### Scenario: Person note
- **WHEN** a person note records a father
- **THEN** the property is `father`, its value is a link to the father's note, and the note has `instance_of: person`

### Requirement: Relationships are stored on one side
Each relationship SHALL be stored in exactly one note, chosen so the smaller or later entity names the larger or earlier one, as the property table in `agent/schemas/notes.md` assigns: a person names its parents, groups and places of birth and death, and an event names its participants and places. The inverse, such as a person's children, a group's members or a place's events, SHALL NOT be stored.

#### Scenario: Parent stored on the child
- **WHEN** Isaac's note records `father: [[abraham]]`
- **THEN** Abraham's note does not list Isaac as a child

#### Scenario: Participant stored on the event
- **WHEN** an event lists Abraham as a `participant`
- **THEN** Abraham's note does not list the event

### Requirement: Spouses and siblings are recorded on both sides
Because marriage and siblinghood are symmetric, `spouse` and `sibling` SHALL each be recorded in both people's notes, and the two SHALL agree. Every sibling the sources name SHALL be recorded, whether or not the vault knows their parents.

#### Scenario: Spouses agree
- **WHEN** Abraham's note lists `spouse: [[sarah]]`
- **THEN** Sarah's note lists `spouse: [[abraham]]`

#### Scenario: Siblings whose parents are unknown
- **WHEN** the sources name Chelub and Shuhah as brothers but not their father
- **THEN** each one's note lists the other as `sibling`

### Requirement: Journeys are events made of events
A journey SHALL be an event note. Each leg SHALL be its own event note with `part_of` linking to the journey and `follows` linking to the previous leg.

#### Scenario: Ordered legs
- **WHEN** a journey has three legs
- **THEN** each leg is `part_of` the journey, the second `follows` the first, and the third `follows` the second

### Requirement: Dates use Wikidata's time properties
Events and periods SHALL record time with `point_in_time` for a single moment, or `start_time` and `end_time` for a span. A person SHALL record when they were born and died with `date_of_birth` and `date_of_death`, and where with `place_of_birth` and `place_of_death`.

#### Scenario: Event with a span
- **WHEN** an event lasted several years
- **THEN** its note records `start_time` and `end_time` instead of `point_in_time`

### Requirement: Dates are labelled as traditional chronology
Every note that records a date SHALL also record `chronology: traditional`, because the dates come from Theographic Bible Metadata, which follows a traditional chronology that puts creation in 4004 BC, and many of them are disputed. A note without a date SHALL NOT record it.

#### Scenario: Person with a date of birth
- **WHEN** Abraham's note records `date_of_birth`
- **THEN** it also records `chronology: traditional`

#### Scenario: Dated note without the label
- **WHEN** an event's note records `point_in_time` without `chronology`
- **THEN** `openbook check` reports it

### Requirement: Every annotation note records its sources
Each annotation note SHALL list the sources its facts came from, and SHALL record a certainty where the sources disagree or an identification is uncertain. Where a matching Wikidata item exists, the note SHALL record its Wikidata ID. A place with coordinates SHALL record OpenBible.info's confidence in them, and a place SHALL record the kinds OpenBible.info gives it, such as region.

#### Scenario: Uncertain place identification
- **WHEN** the modern location of a place is disputed
- **THEN** the place note records its sources and a certainty below "certain"

### Requirement: Vault contains no personal notes
The vault SHALL contain only imported and curated reference content, so that everything in it can be published.

#### Scenario: Publishing the whole vault
- **WHEN** the site is built
- **THEN** no note needs to be filtered out as private
