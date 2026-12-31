#!/usr/bin/env bash
# Download the source files into tmp/sources.
set -ex # print each command, and stop at the first that fails

mkdir -p tmp/sources
cd tmp/sources

stepbible=https://raw.githubusercontent.com/STEPBible/STEPBible-Data/master/Proper%20Nouns
theographic=https://raw.githubusercontent.com/robertrouse/theographic-bible-metadata/master/json
geocoding=https://raw.githubusercontent.com/openbibleinfo/Bible-Geocoding-Data/main/data

tipnr=TIPNR%20-%20Translators%20Individualised%20Proper%20Names%20with%20all%20References%20-%20STEPBible.org%20CC%20BY.txt

curl -fsSL -o bsb.txt https://bereanbible.com/bsb.txt
curl -fsSL -o tipnr.txt $stepbible/$tipnr
curl -fsSL -o theographic-people.json $theographic/people.json
curl -fsSL -o theographic-people-groups.json $theographic/peopleGroups.json
curl -fsSL -o theographic-places.json $theographic/places.json
curl -fsSL -o theographic-events.json $theographic/events.json
curl -fsSL -o theographic-verses.json $theographic/verses.json
curl -fsSL -o cross-references.zip https://a.openbible.info/data/cross-references.zip
curl -fsSL -o geocoding-ancient.jsonl $geocoding/ancient.jsonl
curl -fsSL -o geocoding-modern.jsonl $geocoding/modern.jsonl
