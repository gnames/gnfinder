package heuristic

import (
	"sort"
	"strings"

	"github.com/gnames/gnfinder/pkg/ent/token"
	"github.com/gnames/gnfinder/pkg/io/dict"
)

// abbrWindow is the largest distance in tokens between a lone ambiguous genus
// and a name with an abbreviated genus that confirms it. In a whole book
// almost any genus gets a match by chance: `Paris` (the city) is confirmed by
// `P. nigra` a hundred pages away.
const abbrWindow = 100

// abbrName is a name with an abbreviated genus.
type abbrName struct {
	// index of the abbreviated genus in the tokens.
	index int
	// genus is the abbreviated genus without the period.
	genus string
	// epithet is in low case.
	epithet string
	// isCap is true if the epithet is capitalized in the text.
	isCap bool
}

// confirmByAbbr marks lone ambiguous genera that are confirmed by names with
// an abbreviated genus nearby. For example `Iris` is confirmed by
// `I. germanica`, because `Iris germanica` is a known name.
func confirmByAbbr(ts []token.TokenSN, d *dict.Dictionary) {
	abbrs := abbrNames(ts)
	if len(abbrs) == 0 {
		return
	}
	for i, t := range ts {
		if t.Decision() == token.PossibleUninomial &&
			t.Features().UninomialDict == dict.InAmbigGenus {
			t.Features().IsAbbrConfirmed = hasAbbr(i, t.Cleaned(), abbrs, d)
		}
	}
}

// abbrNames collects names with abbreviated genera, sorted by their index, and
// grouped by the first byte of the genus.
func abbrNames(ts []token.TokenSN) map[byte][]abbrName {
	res := make(map[byte][]abbrName)
	for i := 0; i < len(ts)-1; i++ {
		g, sp := ts[i].Features(), ts[i+1].Features()
		if !g.IsCapitalized || !g.Abbr || !sp.StartsWithLetter {
			continue
		}
		genus := strings.TrimSuffix(ts[i].Cleaned(), ".")
		epithet := strings.ToLower(ts[i+1].Cleaned())
		if genus == "" || len(epithet) < 3 {
			continue
		}
		res[genus[0]] = append(res[genus[0]], abbrName{
			index: i, genus: genus, epithet: epithet, isCap: sp.IsCapitalized,
		})
	}
	return res
}

func hasAbbr(
	index int,
	genus string,
	abbrs map[byte][]abbrName,
	d *dict.Dictionary,
) bool {
	as := abbrs[genus[0]]
	start := sort.Search(len(as), func(i int) bool {
		return as[i].index >= index-abbrWindow
	})
	for _, v := range as[start:] {
		if v.index > index+abbrWindow {
			break
		}
		// `M. Melo` is a person, it does not confirm `Melo` as `Melo melo`
		if v.isCap && v.epithet == strings.ToLower(genus) {
			continue
		}
		if strings.HasPrefix(genus, v.genus) &&
			d.InAmbigGeneraSp.Has(genus+" "+v.epithet) {
			return true
		}
	}
	return false
}
