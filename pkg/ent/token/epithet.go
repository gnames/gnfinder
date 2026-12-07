package token

import (
	"strings"
	"unicode"

	"github.com/gnames/gnfinder/pkg/io/dict"
	"github.com/gnames/gnfinder/pkg/io/dict/hashdict"
)

// notCapNames are phrases that are listed as names in biodiversity
// databases, but in a capitalized form are almost never used as such.
var notCapNames = map[string]struct{}{
	"Histoire naturelle": {},
	"Rio grande":         {},
}

// isCapEpithet returns true if a capitalized token ts[iSp] is a specific
// epithet of the genus ts[0]. The epithet can be capitalized
// (`Galium Aparine`), be in all caps (`QUERCUS ALBA`), or have a mixed case
// because of OCR errors (`Quercus AlBA`).
//
// Two capitalized words in a row are often people, places or a genus with
// its author, so the rules are stricter than for low-case epithets: the
// genus has to be known, and an ambiguous genus has to make a known name
// with the epithet.
func isCapEpithet(ts []TokenSN, iSp int, d *dict.Dictionary) bool {
	g, sp := ts[0], ts[iSp]
	if g.Features().Abbr || sp.Features().Abbr {
		return false
	}

	epithet := strings.ToLower(sp.Cleaned())
	name := g.Cleaned() + " " + epithet
	if _, ok := notCapNames[name]; ok {
		return false
	}

	if startsName(ts[iSp:], d) {
		return false
	}

	switch g.Features().UninomialDict {
	case dict.InAmbigGenus:
		return d.InAmbigGeneraSp.Has(name)
	case dict.InGenus:
		// `Gattung` is 'genus' in German, the next word is a genus
		if g.Cleaned() == "Gattung" ||
			strings.HasSuffix(g.Cleaned(), "aceae") ||
			strings.HasSuffix(g.Cleaned(), "idae") {
			return false
		}
		// a list of genera, one per line
		if g.Line() != sp.Line() && d.InGenera.Has(sp.Cleaned()) {
			return false
		}
		f := d.Lookup(epithet)
		return (f.Has(hashdict.InSpecies) || f.Has(hashdict.InAmbigSpecies)) &&
			!looksLikeAuthor(ts[iSp:])
	default:
		return false
	}
}

// startsName returns true if the first token is a genus followed by its own
// low-case epithet. For example in `Carex Rosa canina` the word `Rosa` is
// not an epithet of `Carex`.
func startsName(ts []TokenSN, d *dict.Dictionary) bool {
	if len(ts) < 2 || !ts[0].Features().PotentialBinomialGenus {
		return false
	}
	sp := ts[1]
	if sp.Features().IsCapitalized || !sp.Features().StartsWithLetter {
		return false
	}
	if d.InAmbigGeneraSp.Has(ts[0].Cleaned() + " " + sp.Cleaned()) {
		return true
	}
	// Ambiguous epithets do not count, many of them are ordinary words:
	// `MEMECYLON STENOPHYLLUM sp. nov.`, `Catalpa Speciosa per lb.`
	return d.InGenera.Has(ts[0].Cleaned()) && d.InSpecies.Has(sp.Cleaned())
}

// looksLikeAuthor returns true if the first token is more likely an author of
// a genus than an epithet: `Diplocentrus Peters, 1861`,
// `Fowleria Jordan & Evermann`, `Nepeta Benth.`.
func looksLikeAuthor(ts []TokenSN) bool {
	raw := ts[0].Raw()
	last := raw[len(raw)-1]

	if last == '.' && len(raw) > 1 {
		// Latin epithets rarely end with other consonants, while abbreviated
		// authors usually do.
		prev := unicode.ToLower(raw[len(raw)-2])
		if unicode.IsLetter(prev) && !strings.ContainsRune("aeiouysmxr", prev) {
			return true
		}
	}

	if len(ts) < 2 {
		return false
	}
	next := ts[1].Raw()
	return string(next) == "&" || (last == ',' && isYear(next))
}

// isYear returns true if a word is a year from 1700 to 2099, ignoring
// punctuation around it.
func isYear(raw []rune) bool {
	s := strings.TrimFunc(string(raw), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(s) != 4 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s >= "1700" && s < "2100"
}
