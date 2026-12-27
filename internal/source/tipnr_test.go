package source

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The lines of tipnr.txt end in tabs, which these leave out.
const (
	tipnrNotes = "TIPNR - Translators Individualised Proper Names\n" +
		"$==========PERSON(s)\nUnifiedName=uStrong\tDescription\n– Significance\tUniqueName\n"

	tipnrDescriptions = "– Total\tAll names\tFewest names\tAll dStrongs\tAll refs\t9\n" +
		"@Briefest= High Priest\n@Brief= Moses' brother\n@Short= Aaron was a priest.\n@Article= Aaron = a priest. <BR>He\n@Ambiguity=https://docs.google.com/preview?tab=t.0#bookmark=id.5z\n"

	tipnrPerson = "$========== PERSON(s)\n" +
		"Aaron@Exo.4.14-Heb=H0175\tHigh Priest\tAmram@Exo.6.18-1Ch(a) + Jochebed@Exo.6.20-Num\t" +
		"Moses@Exo.2.10-Rev, Gazez@1Ch.2.46a(?)\tElisheba@Exo.6.23\tNadab@Exo.6.23-1Ch(f)\tTribe of Levi\t#A high priest\tMale\n" +
		"– Named\tAaron@Exo.4.14-Heb\tH0175\tAaron =ESV,NIV; (Mount )Carmel =KJV; Passover (lamb)\tExo.7.10a; Exo.7.10b; \n" +
		"– Greek\tAaron@Exo.4.14-Heb\tG0002\tAaron; [ ] =NIV\tLXX.Est.3.1; Num.13.8,16; Exo.1.13, Exo.1.19; Psa.52.0b; etc\n" +
		tipnrDescriptions

	// The entries that the others' family links lead to.
	tipnrFamily = "$========== PERSON(s)\nAmram@Exo.6.18-1Ch=H1\t\t\t\t\t\t\t\n" +
		"$========== PERSON(s)\nJochebed@Exo.6.20-Num=H1\t\t\t\t\t\t\t\n" +
		"$========== PERSON(s)\nMoses@Exo.2.10-Rev=H1\t\t\t\t\t\t\t\n" +
		"$========== PERSON(s)\nGazez@1Ch.2.46a=H1\t\t\t\t\t\t\t\n" +
		"$========== PERSON(s)\nElisheba@Exo.6.23=H1\t\t\t\t\t\t\t\n" +
		"$========== PERSON(s)\nNadab@Exo.6.23-1Ch=H1\t\t\t\t\t\t\t\n" +
		"$========== PERSON(s)\nTehinnah@1Ch.4.12=H1\t\t\t\t\t\t\t\n"

	tipnrPlacePerson = "$========== PLACE+PERSON\n" +
		"Ir-nahash@1Ch.4.12=H5904\tIr-nahash\tTehinnah@1Ch.4.12=H8468 + \t\thttps://maps\thttps://maps\tJudea\t#A location\tPlace\n"

	tipnrPlace = "$========== PLACE\n" +
		"Tekoa@2Sa.14.2-Amo=H8620\tTekoa_1\tWord sometimes translated as a place\t\thttps://maps\thttps://maps\t>\t#A place\tPlace\n"

	tipnrOther = "$========== OTHER\nAbib@Exo.13.4-Est=H0024G\tA month\t\t\t\t\t>\t#Name of a month\tTime\n" +
		"\nNotes\n– except when it is a note\n$\n©\n"
)

func TestReadTIPNR(t *testing.T) {
	entries, err := ReadTIPNR(tipnrFile(tipnrNotes + tipnrPerson + tipnrFamily + tipnrPlacePerson + tipnrPlace + tipnrOther))
	require.NoError(t, err)

	assert.Equal(t, []TIPNREntry{
		{
			ID:          "Aaron@Exo.4.14-Heb",
			Kind:        "PERSON(s)",
			Description: "High Priest",
			Summary:     "A high priest",
			Briefest:    "High Priest",
			Ambiguity:   "https://docs.google.com/preview?tab=t.0#bookmark=id.5z",
			Tribe:       "Tribe of Levi",
			Fathers:     []TIPNRLink{{ID: "Amram@Exo.6.18-1Ch", Mark: "a"}},
			Mothers:     []TIPNRLink{{ID: "Jochebed@Exo.6.20-Num"}},
			Siblings:    []TIPNRLink{{ID: "Moses@Exo.2.10-Rev"}, {ID: "Gazez@1Ch.2.46a", Mark: "?"}},
			Partners:    []TIPNRLink{{ID: "Elisheba@Exo.6.23"}},
			Offspring:   []TIPNRLink{{ID: "Nadab@Exo.6.23-1Ch", Mark: "f"}},
			Forms: []TIPNRForm{
				{
					Significance: "Named",
					Names:        []TIPNRName{{Name: "Aaron", Translations: "ESV,NIV"}, {Name: "Mount Carmel", Translations: "KJV"}, {Name: "Passover (lamb)"}},
					Verses:       []string{"Exo.7.10a", "Exo.7.10b"},
				},
				{
					Significance: "Greek", Names: []TIPNRName{{Name: "Aaron"}},
					Verses: []string{"LXX.Est.3.1", "Num.13.8", "Num.13.16", "Exo.1.13", "Exo.1.19", "Psa.52.1b"},
				},
			},
		},
		{ID: "Amram@Exo.6.18-1Ch", Kind: "PERSON(s)"},
		{ID: "Jochebed@Exo.6.20-Num", Kind: "PERSON(s)"},
		{ID: "Moses@Exo.2.10-Rev", Kind: "PERSON(s)"},
		{ID: "Gazez@1Ch.2.46a", Kind: "PERSON(s)"},
		{ID: "Elisheba@Exo.6.23", Kind: "PERSON(s)"},
		{ID: "Nadab@Exo.6.23-1Ch", Kind: "PERSON(s)"},
		{ID: "Tehinnah@1Ch.4.12", Kind: "PERSON(s)"},
		{
			ID: "Ir-nahash@1Ch.4.12", Kind: "PLACE+PERSON", OpenBibleName: "Ir-nahash", Summary: "A location",
			Fathers: []TIPNRLink{{ID: "Tehinnah@1Ch.4.12"}},
		},
		{ID: "Tekoa@2Sa.14.2-Amo", Kind: "PLACE", OpenBibleName: "Tekoa_1", Summary: "A place"},
		{ID: "Abib@Exo.13.4-Est", Kind: "OTHER", Description: "A month", Summary: "Name of a month"},
	}, entries)
}

func TestReadTIPNR_Refuses(t *testing.T) {
	replace := func(old, text string) string {
		require.Contains(t, tipnrPerson, old)

		return tipnrNotes + strings.Replace(tipnrPerson, old, text, 1)
	}

	for want, file := range map[string]string{
		"the entries are missing":  tipnrNotes,
		"unknown kind":             replace("PERSON(s)", "ANIMAL"),
		"fewer than eight columns": replace("\tTribe of Levi\t#A high priest\tMale", ""),
		"fewer than five columns":  replace("Aaron =ESV,NIV; (Mount )Carmel =KJV; Passover (lamb)\tExo.7.10a; Exo.7.10b; ", ""),
		"unknown line":             replace("@Brief=", "@Longest="),
	} {
		_, err := ReadTIPNR(tipnrFile(file))
		require.ErrorContains(t, err, "tipnr.txt: ", want)
		require.ErrorContains(t, err, want)
	}
}

func TestReadTIPNR_FamilyLinksAreToEntries(t *testing.T) {
	// Each column holds a family link; the father and mother share one.
	for name, columns := range map[string]string{
		"father":    "%s + \t\t\t",
		"mother":    " + %s\t\t\t",
		"sibling":   "\t%s\t\t",
		"partner":   "\t\t%s\t",
		"offspring": "\t\t\t%s",
	} {
		read := func(link string) error {
			_, err := ReadTIPNR(tipnrFile(tipnrNotes + "$========== PERSON(s)\n" +
				"Hodiah@1Ch.4.19=H1\t\t" + strings.Replace(columns, "%s", link, 1) + "\t\t\n" + tipnrFamily))

			return err
		}

		require.NoError(t, read("Moses@Exo.2.10-Rev"), name)
		require.NoError(t, read("Maacathites@2Sa.23.34-Jer"), "%s: known to lead to no entry", name)

		err := read("Miriam@Exo.15.20-Mic")
		require.ErrorIs(t, err, errNoTIPNREntry, name)
		require.EqualError(t, err, `tipnr.txt: Hodiah@1Ch.4.19: family link to an entry that is not in the file: "Miriam@Exo.15.20-Mic"`, name)
	}
}

func TestReadTIPNR_MarkedNamesAreListed(t *testing.T) {
	read := func(name string) error {
		_, err := ReadTIPNR(tipnrFile(tipnrNotes + tipnrPlace + "– Named\tTekoa@2Sa.14.2-Amo\tH8620\t" + name + "\t2Sa.14.2\n"))

		return err
	}

	require.NoError(t, read("Tekoa"))
	require.NoError(t, read("(Mount )Carmel"), "listed with its plain name")
	require.NoError(t, read("Passover (lamb)"), `listed with ""`)
	require.NoError(t, read("men of/ Tekoa"), "a phrase")
	require.NoError(t, read("(men of) Tekoa"), "a phrase")

	for _, name := range []string{"Tekoa (town)", "(Mount )Tekoa", "Tekoa/-hill", "Tekoa)"} {
		err := read("Tekoa =ESV; " + name + " =KJV")
		require.ErrorIs(t, err, errNameNotListed, name)
		require.EqualError(t, err, `tipnr.txt: Tekoa@2Sa.14.2-Amo: name with (, ) or / is not in inconsistencies.yaml: "`+name+`"`)
	}
}

func TestReadTIPNR_SplitsNames(t *testing.T) {
	tests := map[string][]TIPNRName{
		"Israelite,Israel =ESV,NIV; Israel =KJV": {
			{Name: "Israelite", Translations: "ESV,NIV"}, {Name: "Israel", Translations: "ESV,NIV"}, {Name: "Israel", Translations: "KJV"},
		},
		",Asia =ESV":                             {{Name: "Asia", Translations: "ESV"}},
		"(Sea of )Galilee,Kinnereth =NIV":        {{Name: "Sea of Galilee", Translations: "NIV"}, {Name: "Kinnereth", Translations: "NIV"}},
		"Zobah, in the vicinity of/ Hamath =NIV": {{Name: "Zobah, in the vicinity of/ Hamath", Translations: "NIV"}},
	}

	for names, want := range tests {
		entries, err := ReadTIPNR(tipnrFile(tipnrNotes + tipnrPlace + "– Named\tTekoa@2Sa.14.2-Amo\tH8620\t" + names + "\t2Sa.14.2\n"))
		require.NoError(t, err, names)
		assert.Equal(t, want, entries[0].Forms[0].Names, names)
	}
}

// tipnrFile ends each line as tipnr.txt does.
func tipnrFile(text string) []byte {
	return []byte(strings.ReplaceAll(text, "\n", "\r\n"))
}
