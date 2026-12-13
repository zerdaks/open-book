# Spec Delta

## Purpose

Defines how a chapter enters the vault: an agent gathers what the chapter needs from open sources and writes it as notes that follow the vault model, for a human to review and accept as one change.

## ADDED Requirements

### Requirement: Import is requested one chapter at a time
The import SHALL take a single chapter as input and produce that chapter's note together with every annotation note and cross-reference the chapter needs.

#### Scenario: Importing a chapter
- **WHEN** the user asks the agent to import Genesis 11
- **THEN** the agent creates or updates the Genesis 11 note and the notes for the people, places, groups, events and periods it involves

### Requirement: The agent works from a brief of the sources
Before writing a chapter, the agent SHALL gather what the sources say about it into a brief with `openbook import`, and SHALL make its decisions from that brief. Gathering SHALL look up the chapter's records in each source without choosing between them, so the brief is the same on every run.

#### Scenario: Gathering Genesis 12
- **WHEN** the agent runs `openbook import genesis-12`
- **THEN** the brief lists each verse of Genesis 12 with the names the sources record in it, each source's identification of them and the verse's cross-references, and the vault is unchanged

### Requirement: Notes are written from the sources and the agent's decisions
The agent SHALL record its decisions for a chapter in that chapter's decisions file and SHALL NOT write vault content itself. `openbook write` SHALL write the chapter's notes from the sources and the decisions, taking every value from the sources through fixed formatting rules, and SHALL list the family facts that only one source gives and the facts those notes leave blank. The agent's only prose SHALL be the report.

#### Scenario: Writing Genesis 12
- **WHEN** the agent has recorded its decisions for Genesis 12 and runs `openbook write genesis-12`
- **THEN** the chapter note's verse text is the BSB's word for word, each link's display text is the verse's own word, and every note value comes from a source

#### Scenario: Nothing written by hand
- **WHEN** `openbook write genesis-12` is run again after an import
- **THEN** the vault is unchanged

### Requirement: Import follows the written conventions
The agent SHALL follow the conventions document in `agent/`, which states the vault model and the import rules, so that every chapter comes out in the same shape.

#### Scenario: Consistent output across chapters
- **WHEN** two chapters are imported weeks apart
- **THEN** their notes follow the same structure, property names and naming rules

### Requirement: Facts come only from the sources
Every imported fact SHALL come from a named source: Theographic Bible Metadata, OpenBible.info geocoding, OpenBible.info cross-references or STEPBible TIPNR as primary sources, or Wikipedia and Wikidata as supplementary ones. Verse text SHALL come from the Berean Standard Bible. The agent SHALL NOT add facts or text from its own knowledge.

#### Scenario: Fact missing from all sources
- **WHEN** no source states a fact the chapter would need
- **THEN** the agent leaves it out and lists it as a gap in its report

### Requirement: Data is read at import time and stored in the repository
The import SHALL read what a chapter needs from the downloaded sources at import time and write the results into the vault, so that building or viewing the site never contacts a source.

#### Scenario: Building after an import
- **WHEN** the site is built after Genesis 11 was imported
- **THEN** the build reads only the repository

### Requirement: Existing notes are reused
Before creating an annotation note, the agent SHALL look for an existing note for the same entity, by name, alias or source identifier, and SHALL update it instead of creating a duplicate.

#### Scenario: Entity seen in an earlier chapter
- **WHEN** Abraham's note exists from Genesis 11 and Genesis 12 is imported
- **THEN** no second Abraham note is created

### Requirement: Links to unimported content stay unresolved
When a chapter refers to an entity or verse outside what has been imported, the agent SHALL still write the link and SHALL NOT create placeholder notes.

#### Scenario: Cross-reference to an unimported chapter
- **WHEN** Genesis 12 cross-references Hebrews 11 before Hebrews 11 is imported
- **THEN** the link is written, no Hebrews 11 note is created, and the link resolves once Hebrews 11 is imported

### Requirement: Re-running a chapter preserves curation
Re-importing a chapter SHALL bring its notes up to date with the current conventions and sources without undoing corrections the user accepted in an earlier review.

#### Scenario: Correction survives a re-run
- **WHEN** the user corrected a place's identification and the chapter is imported again
- **THEN** the corrected identification remains

### Requirement: Conflicts and gaps are reported, not resolved
The agent SHALL report every conflict between sources and every gap, stating what each source says, and SHALL NOT choose between conflicting sources on its own.

#### Scenario: Sources disagree on who a name refers to
- **WHEN** two sources identify the Zechariah in a verse as different people
- **THEN** the report lists the verse, both identifications and their sources, and the user decides

### Requirement: Each chapter is reviewed as one change
All changes from importing one chapter SHALL be presented together as a single change for the user to review, correct and accept. Only accepted changes become part of the vault.

#### Scenario: Reviewing an import
- **WHEN** the agent finishes importing a chapter
- **THEN** the user sees every created and changed note for that chapter in one change, alongside its decisions file and the conflict-and-gap report

### Requirement: Sources are attributed
Every source used SHALL be credited in `CREDITS.md` with its name, author, licence and link, and the published data SHALL carry the share-alike licence its sources require.

#### Scenario: First use of a source
- **WHEN** an import uses a source for the first time
- **THEN** `CREDITS.md` includes that source
