package output

import (
	"sort"

	"github.com/gnames/gnfinder/pkg/ent/token"
)

const (
	// confirmWindow is a distance in tokens. A lone ambiguous genus is
	// confirmed by any known name of the genus that is closer than that.
	confirmWindow = 100

	// confirmRatio is the smallest number of known names of a genus per its
	// lone occurrence, that confirms all occurrences in the text. Ordinary
	// words are far below it: one `Indian frog` for hundreds of `Indian`.
	confirmRatio = 0.1
)

// genusUse describes how an ambiguous genus is used in a text.
type genusUse struct {
	// names are sorted token indices of known names of the genus.
	names []int
	// lone is the number of times the genus occurs alone.
	lone int
}

// confirmGenera finds lone ambiguous genera that are likely to be names,
// because the text has known names of the same genus: `Iris` and
// `Iris germanica`. Indices are positions of the names in tokens.
func confirmGenera(names []Name, indices []int, ts []token.TokenSN) {
	genera := make(map[string]*genusUse)
	for i := range names {
		g := ts[indices[i]]
		isLone := names[i].Decision == token.PossibleUninomial
		if !isLone && !confirmsGenus(g) {
			continue
		}
		use, ok := genera[g.Cleaned()]
		if !ok {
			use = &genusUse{}
			genera[g.Cleaned()] = use
		}
		if isLone {
			use.lone++
		} else {
			use.names = append(use.names, indices[i])
		}
	}

	for i := range names {
		if names[i].Decision != token.PossibleUninomial {
			continue
		}
		g := ts[indices[i]]
		names[i].IsConfirmed = g.Features().IsAbbrConfirmed ||
			genera[g.Cleaned()].confirms(indices[i])
	}
}

// confirmsGenus returns true if a name that starts with the token shows that
// its genus is used as a name. The name has to be in the dictionary or to have
// a rank. Other trinomials are often ordinary phrases:
// `Die plicae peritonei`, `La cuarta serie`.
func confirmsGenus(g token.TokenSN) bool {
	if !g.Decision().In(token.Binomial, token.Trinomial) {
		return false
	}
	return g.Features().GenSpInAmbigDict > 0 ||
		(g.Decision() == token.Trinomial && g.Indices().Rank > 0)
}

// confirms returns true if a lone genus with the given token index is
// confirmed by known names.
func (u *genusUse) confirms(index int) bool {
	if len(u.names) == 0 {
		return false
	}
	if float64(len(u.names)) >= confirmRatio*float64(u.lone) {
		return true
	}
	i := sort.SearchInts(u.names, index-confirmWindow+1)
	return i < len(u.names) && u.names[i] < index+confirmWindow
}
