package graph

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/vault"
)

func fixture(t *testing.T) *Graph {
	t.Helper()

	notes, err := vault.ReadVault(os.DirFS("../vault/testdata/vault"))
	require.NoError(t, err)

	g, err := New(notes)
	require.NoError(t, err)

	return g
}

// build makes a graph of notes given as paths and front matter or bodies.
func build(t *testing.T, files map[string]string) *Graph {
	t.Helper()

	fsys := fstest.MapFS{}
	for path, contents := range files {
		fsys[path] = &fstest.MapFile{Data: []byte("---\n" + contents)}
	}

	notes, err := vault.ReadVault(fsys)
	require.NoError(t, err)

	g, err := New(notes)
	require.NoError(t, err)

	return g
}

func TestRelationships(t *testing.T) {
	g := fixture(t)

	assert.Equal(t, []string{"abraham", "haran-son-of-terah"}, g.Children("terah"))
	assert.Equal(t, []string{"isaac"}, g.Children("abraham"))
	assert.Equal(t, []string{"isaac"}, g.Children("sarah"), "a mother's too")
	assert.Empty(t, g.Children("isaac"))
	assert.Equal(t, []string{"abraham"}, g.Members("hebrews"))
	assert.Equal(t, []string{"haran-city"}, g.LinkedBy("paddan-aram", "located_in"), "a place with no note")
	assert.Equal(t, []string{"abrahams-journey-to-canaan"}, g.LinkedBy("patriarchal-age", "time_period"))
}

func TestSiblings(t *testing.T) {
	g := build(t, map[string]string{
		"people/abraham.md": "father: \"[[terah]]\"\nsibling:\n  - \"[[sarah]]\"\n---\n",
		"people/nahor.md":   "father: \"[[terah]]\"\ndate_of_birth: -2000\n---\n",
		"people/sarah.md":   "sibling:\n  - \"[[abraham]]\"\n---\n",
		"people/lot.md":     "father: \"[[haran]]\"\n---\n",
	})

	assert.Equal(t, []string{"nahor", "sarah"}, g.Siblings("abraham"), "a shared father, and stored")
	assert.Equal(t, []string{"abraham"}, g.Siblings("nahor"))
	assert.Empty(t, g.Siblings("lot"))
}

func TestEvents(t *testing.T) {
	g := fixture(t)

	assert.Equal(t, []string{"journey-from-ur-to-haran"}, g.Events("terah"))
	assert.Equal(t, []string{"journey-from-ur-to-haran", "journey-from-haran-to-canaan"}, g.Events("haran-city"))
}

func TestAppearances(t *testing.T) {
	g := build(t, map[string]string{
		"bible/exodus/exodus-2.md":     "---\n\n1 [[levi|Levi]] ^v1\n",
		"bible/genesis/genesis-34.md":  "---\n\n1 [[levi|Levi]] and [[levi|Levi]] ^v1\n\n2 No one. ^v2\n\n3 [[levi|Levi]] ^v3\n",
		"bible/genesis/genesis-4.md":   "---\n\n1 [[levi|Levi]] ^v1\n\n## Cross-references\n\n- Verse 1: [[levi|Levi]] (1)\n",
		"bible/1-samuel/1-samuel-1.md": "---\n\n1 [[samuel|Samuel]] ^v1\n",
		"people/levi.md":               "---\n\n[[levi|Levi]]\n",
	})

	type at struct {
		chapter string
		verse   int
	}

	got := make([]at, 0, len(g.Appearances("levi")))
	for _, a := range g.Appearances("levi") {
		got = append(got, at{a.Chapter, a.Verse.Number})
	}

	assert.Equal(t, []at{{"genesis-4", 1}, {"genesis-34", 1}, {"genesis-34", 3}, {"exodus-2", 1}}, got)
	assert.Equal(t, "[[levi|Levi]] and [[levi|Levi]]", g.Appearances("levi")[1].Verse.Text)
	assert.Empty(t, g.Appearances("nobody"))
}

func TestTimeline(t *testing.T) {
	const event = "instance_of: event\n"

	g := build(t, map[string]string{
		"events/flood.md":     event + "start_time: -2348\nend_time: -2347\n---\n",
		"events/after.md":     event + "follows: \"[[flood]]\"\n---\n",
		"events/later.md":     event + "follows: \"[[after]]\"\n---\n",
		"events/before.md":    event + "---\n",
		"events/birth.md":     event + "point_in_time: -2346\nfollows: \"[[before]]\"\n---\n",
		"events/same-year.md": event + "point_in_time: -2346\nverses:\n  - \"[[genesis-11#^v10|Genesis 11:10]]\"\n---\n",
		"events/a-undated.md": event + "verses:\n  - \"[[exodus-1#^v1|Exodus 1:1]]\"\n---\n",
		"events/b-undated.md": event + "verses:\n  - \"[[genesis-1#^v1|Genesis 1:1]]\"\n---\n",
		"events/circle-1.md":  event + "follows: \"[[circle-2]]\"\n---\n",
		"events/circle-2.md":  event + "follows: \"[[circle-1]]\"\n---\n",
		"periods/lifetime.md": "instance_of: period\nstart_time: -2400\n---\n",
	})

	assert.Equal(t, []string{
		"flood", "after", "later", // undated, after the one followed
		"same-year", "birth", // one year, by verse
		"b-undated", "a-undated", "before", // following nothing, by verse
		"circle-1", "circle-2", // a loop
	}, g.Timeline("event"))
	assert.Equal(t, []string{"lifetime"}, g.Timeline("period"))

	for name, want := range map[string]int{"flood": -2348, "birth": -2346, "lifetime": -2400} {
		year, ok := g.Year(name)
		assert.True(t, ok, name)
		assert.Equal(t, want, year, name)
	}

	for _, name := range []string{"after", "later", "before", "a-undated", "circle-1", "nowhere"} {
		_, ok := g.Year(name)
		assert.False(t, ok, name)
	}

	for _, name := range []string{"flood", "after", "later", "birth"} {
		assert.False(t, g.Undated(name), name)
	}

	for _, name := range []string{"before", "a-undated", "b-undated", "circle-1", "circle-2"} {
		assert.True(t, g.Undated(name), name)
	}
}

// a region's border notes come in Bible order, whatever their names.
func TestBorders(t *testing.T) {
	g := build(t, map[string]string{
		"borders/canaan-numbers-34-2.md":  "border_of: \"[[canaan]]\"\nverses:\n  - \"[[numbers-34#^v2|Numbers 34:2]]\"\n---\n",
		"borders/canaan-genesis-10-19.md": "border_of: \"[[canaan]]\"\nverses:\n  - \"[[genesis-10#^v19|Genesis 10:19]]\"\n---\n",
		"borders/canaan-exodus-23-31.md":  "border_of: \"[[canaan]]\"\nverses:\n  - \"[[exodus-23#^v31|Exodus 23:31]]\"\n---\n",
		"borders/judah-joshua-15-1.md":    "border_of: \"[[judah]]\"\nverses:\n  - \"[[joshua-15#^v1|Joshua 15:1]]\"\n---\n",
	})

	assert.Equal(t, []string{"canaan-genesis-10-19", "canaan-exodus-23-31", "canaan-numbers-34-2"}, g.Borders("canaan"))
	assert.Empty(t, g.Borders("egypt"))
}
