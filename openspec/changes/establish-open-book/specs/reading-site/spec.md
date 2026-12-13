# Spec Delta

## Purpose

Defines the published reading site, which presents the vault's chapters with their annotations in context and adds the views Obsidian cannot provide, such as relationships, the genealogy tree and the timeline.

## ADDED Requirements

### Requirement: Site is built from the vault alone
The site SHALL be generated from the contents of `vault/` at build time, SHALL NOT contact external sources while building, SHALL contact one while running only when the reader opens a map, and SHALL run both locally and on a public host.

#### Scenario: Local preview
- **WHEN** the user starts the site locally
- **THEN** it serves the imported chapters from the repository with no network access needed

### Requirement: One page per chapter
The site SHALL render each imported chapter as one page, with links to the previous and next imported chapters.

#### Scenario: Navigating chapters
- **WHEN** a reader finishes Genesis 11 and Genesis 12 is imported
- **THEN** the Genesis 11 page links to Genesis 12

### Requirement: Linked names are subtle and toggleable
Linked names in the verse text SHALL be marked subtly enough that the passage reads as plain text, and the reader SHALL be able to switch the marking on and off for each annotation type.

#### Scenario: Hiding place links
- **WHEN** the reader switches off places
- **THEN** place names in the text appear as plain text while people and groups stay marked

### Requirement: Margin markers for events, periods and cross-references
Events, periods and cross-references SHALL appear as markers in the margin beside the verses they concern, and SHALL be covered by the same toggles as linked names.

#### Scenario: Event spanning verses
- **WHEN** an event lists Genesis 12:1–5 as its verses
- **THEN** a marker for the event appears in the margin beside those verses

### Requirement: Margin notes stay beside their verse
A verse's markers SHALL form one compact note, visibly distinct from the verse text. When a verse has more cross-references than fit, the note SHALL show those with the highest scores and the number of others, and SHALL open the full list on request, over the page so that nothing moves.

#### Scenario: Verse with many cross-references
- **WHEN** Genesis 12:2 has 26 cross-references and no event or period
- **THEN** its note shows the three with the highest scores and "+23", which opens a list of all 26

#### Scenario: Closing the full list
- **WHEN** the reader presses Esc or clicks outside the open list
- **THEN** the list closes

### Requirement: Cross-references show their score
The site SHALL show each cross-reference's score, including a negative one: in the verse's full list or, when the note already shows them all, after the reference. A chapter page that has cross-references SHALL say briefly what the score means.

#### Scenario: Judging a cross-reference
- **WHEN** Genesis 12:1 cross-references Hebrews 11:8 with a score of 24
- **THEN** the score 24 stands beside it in the verse's full list, and the page explains that the number is its relevance score from OpenBible.info's visitors' votes

### Requirement: Dates are shown as traditional chronology
Wherever the site shows a date from the vault, in an entry or a timeline, it SHALL label it as traditional chronology.

#### Scenario: Entry with dates
- **WHEN** a reader opens Abraham's entry
- **THEN** his dates of birth and death are labelled "traditional chronology"

### Requirement: Side panel keeps the reader in the text
Clicking a linked name or a margin marker SHALL open a side panel beside the passage without hiding the text. Clicking another name or marker SHALL replace the panel's content.

#### Scenario: Opening a person
- **WHEN** the reader clicks "Abram" in Genesis 12:1
- **THEN** a side panel shows Abraham's entry while the chapter remains readable

### Requirement: Views can be expanded
The genealogy tree and the timeline SHALL offer an expand control that shows them full-screen, returning to the side panel when closed.

#### Scenario: Expanding a tree
- **WHEN** the reader expands Abraham's genealogy tree
- **THEN** the tree fills the screen, and closing it returns to the passage with the panel open

### Requirement: Relationships are derived
The site SHALL derive every relationship the vault stores on one side only, including children, a group's members, events at a place, a person's events and the order of events and periods, and SHALL show them labelled in entries.

#### Scenario: Children of a person
- **WHEN** Isaac's and Ishmael's notes both name Abraham as father
- **THEN** Abraham's entry lists Isaac and Ishmael as children


### Requirement: Genealogy tree
A person's entry SHALL include a genealogy tree centred on that person, showing ancestors and descendants as far as the imported data reaches, and the reader SHALL be able to expand it up and down.

#### Scenario: Tree grows with imports
- **WHEN** a later chapter adds Abraham's grandchildren
- **THEN** his tree shows them after the next build

### Requirement: Timeline
Event and period entries SHALL include a timeline that places them among other imported events and periods, ordered by date where known and by `follows` otherwise.

#### Scenario: Event without a date
- **WHEN** an event has no date but follows a dated event
- **THEN** the timeline places it after that event

### Requirement: Appearances
Each person, place and group entry SHALL list the verses that mention it, with the verse text, derived from the links in chapter notes.

#### Scenario: Listing mentions
- **WHEN** three imported verses link to Haran
- **THEN** the Haran entry lists those three verses with their text

### Requirement: Entry pages
Each annotation SHALL also have its own page that can be linked to directly, showing the same content as its side panel, including any text its note holds.

#### Scenario: Sharing an entry
- **WHEN** a reader opens the address of Abraham's entry page
- **THEN** the page shows his entry without needing a chapter open

### Requirement: A place's map
The page of a place with coordinates SHALL offer a map that opens over the page and can be zoomed. The map SHALL show land, water and places in the Bible only, SHALL follow the site's light or dark setting, and SHALL say when the location is uncertain or is a region. The page SHALL show OpenBible.info's confidence in the location beside the map.

#### Scenario: Opening a map
- **WHEN** a reader opens the map on Bethel's page
- **THEN** it shows Bethel among the Bible's places near it and says its location is probable, and only then is the map service contacted

### Requirement: Credits page
The site SHALL include a credits page listing every source with its author, licence and link, and stating the licence of the published data.

#### Scenario: Viewing credits
- **WHEN** a reader opens the credits page
- **THEN** it lists every source named in `CREDITS.md`

### Requirement: Desktop screens are the target
The site SHALL be designed for desktop screens. Narrower screens SHALL NOT be a requirement.

#### Scenario: Viewing on a desktop browser
- **WHEN** a reader opens a chapter in a desktop browser
- **THEN** the text and the side panel are visible side by side

### Requirement: Light and dark follow the system by default
The site SHALL have a minimal, subdued look, and SHALL show a light or dark colour scheme according to the reader's system setting by default. Every page SHALL offer an unobtrusive control to choose light, dark or the system's setting, and the site SHALL remember the choice across pages and visits.

#### Scenario: Reading with the system in dark mode
- **WHEN** a reader whose system is set to dark mode opens a chapter
- **THEN** the page shows light text on a dark background, unless the reader has chosen light

#### Scenario: Choosing a scheme
- **WHEN** a reader whose system is set to light mode chooses dark and opens another page
- **THEN** that page also shows light text on a dark background

#### Scenario: Returning to the system's setting
- **WHEN** a reader who chose dark chooses the system's setting again
- **THEN** the page follows the system
