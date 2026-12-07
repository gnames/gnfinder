package gnfinder

import (
	"context"
	"log/slog"
	"maps"
	"strconv"
	"time"

	"github.com/gnames/gnabbr"
	"github.com/gnames/gnabbr/pkg/doc"
	"github.com/gnames/gnfinder/pkg/ent/output"
	"github.com/gnames/gnfinder/pkg/ent/verifier"
	vlib "github.com/gnames/gnlib/ent/verifier"
)

// verify verifies names of the output and reconciles names with an
// abbreviated genus (`C. nigra`):
//
//  1. All names are verified; verification gives taxonomic statistics
//     of the text.
//  2. Names with a capitalized epithet (`Nepeta Bentham`) that are not
//     confirmed are replaced by their genus.
//  3. gnabbr finds genera of abbreviated names, using full names of the
//     text as hints and the statistics.
//  4. Expanded names (`Carex nigra`) are verified. An expansion is kept
//     only if it has an exact or fuzzy match; otherwise the name stays
//     as it was.
//
// Offsets of names must be in runes, and names must not be collapsed to
// unique ones yet: gnabbr groups names by their positions.
func verify(o *output.Output, vf verifier.Verifier, ga gnabbr.GNabbr) {
	verified, st, dur := vf.Verify(o.UniqueNameStrings())
	dur += fallbackToGenus(o, vf, verified)
	o.MergeVerification(verified, st, dur)
	if ga == nil || len(o.Names) == 0 {
		return
	}

	start := time.Now()
	d := doc.Document{
		Names:      make([]doc.Name, len(o.Names)),
		TaxonStats: st,
	}
	for i, n := range o.Names {
		d.Names[i] = doc.Name{
			ID:       strconv.Itoa(i),
			Verbatim: n.Verbatim,
			Name:     n.Name,
			Start:    n.OffsetStart,
		}
	}

	res, err := ga.Resolve(context.Background(), d)
	if err != nil {
		slog.Warn("Cannot reconcile abbreviated names", "error", err)
		o.NameVerifSec += float32(time.Since(start).Seconds())
		return
	}
	o.AbbrNamesNum = res.AbbrNamesNum

	// expanded maps indexes of names to their expansions.
	expanded := make(map[int]string)
	var newNames []string
	for _, g := range res.Reconciled {
		for _, n := range g.Names {
			i, err := strconv.Atoi(n.ID)
			if err != nil || i < 0 || i >= len(o.Names) {
				continue
			}
			expanded[i] = n.Name
			if _, ok := verified[n.Name]; !ok {
				newNames = append(newNames, n.Name)
			}
		}
	}
	if len(newNames) > 0 {
		// Statistics stay those of the first verification: expanded names
		// barely change them.
		newVerified, _, _ := vf.Verify(newNames)
		for k, v := range newVerified {
			verified[k] = v
		}
	}

	for i, name := range expanded {
		v, ok := verified[name]
		if !ok || !isConfirmed(v) {
			continue
		}
		o.Names[i].AbbrName = o.Names[i].Name
		o.Names[i].Name = name
		o.Names[i].Verification = &v
		o.AbbrExpandedNum++
	}
	o.NameVerifSec += float32(time.Since(start).Seconds())
}

// fallbackToGenus replaces names with a capitalized epithet by their genus,
// if verification did not confirm them. Results for the genera are added to
// verified. It returns the time spent on additional verification.
func fallbackToGenus(
	o *output.Output,
	vf verifier.Verifier,
	verified map[string]vlib.Name,
) float32 {
	var newNames []string
	for i := range o.Names {
		fb := o.Names[i].Fallback
		if fb == nil {
			continue
		}
		v, ok := verified[o.Names[i].Name]
		// without an answer from the verifier there is no reason to reject
		if !ok || v.Error != "" || isCapConfirmed(v) {
			continue
		}
		o.Names[i] = *fb
		if _, ok := verified[fb.Name]; !ok {
			newNames = append(newNames, fb.Name)
		}
	}
	if len(newNames) == 0 {
		return 0
	}
	res, _, dur := vf.Verify(newNames)
	maps.Copy(verified, res)
	return dur
}

// isCapConfirmed is true when verification supports a name with a
// capitalized epithet: the matched name has to include the epithet. An exact
// match can be a match to the genus only (`Dendrobium hybrid`), it does not
// confirm the name. A partial match of a trinomial to its species does.
func isCapConfirmed(v vlib.Name) bool {
	res := v.BestResult
	if res == nil && len(v.Results) > 0 {
		res = v.Results[0]
	}
	if res == nil {
		return isConfirmed(v)
	}
	return res.MatchedCardinality > 1
}

// isConfirmed is true when verification supports an expanded name. A
// partial match (genus only) does not: the abbreviation might be a
// stray capital letter.
func isConfirmed(v vlib.Name) bool {
	return v.MatchType == vlib.Exact || v.MatchType == vlib.Fuzzy
}
