# Plan: names in indices and lists with non-standard word order

## Problem

gnfinder reads text as a flat stream of words and expects a genus to come
right before its epithet. Indices, checklists and keys often break this
order, so names in them are missed or only partly found:

- **Inverted order:** the epithet comes first, the genus second.

  ```text
  oleracea, Brassica 45
  rapa (Brassica) 12, 67
  ```

- **Genus header:** the genus is written once, followed by its epithets one
  per line, sometimes with dashes, indentation or infraspecific ranks.

  ```text
  Brassica
    napus, 12
    oleracea, 45
      var. capitata, 46
    rapa 67
  ```

In both cases the names are spelled correctly; the problem is layout, not
spelling. This is a different problem from the one in `PLAN_NGRAM.md` and
needs a different mechanism.

## Current behaviour

- Tokenization (`pkg/ent/token`, built on `gner`) treats newlines as
  spaces, apart from re-joining words hyphenated across lines. Line
  structure is not used by any heuristic.
- Tokens keep character offsets into the original text, so line structure
  can be recovered from the text without changing the tokenizer.
- Heuristics (`pkg/ent/heuristic`) and Bayes (`pkg/ent/nlp`) assume the
  genus comes first. In a genus-header list, the genus is usually found as
  a uninomial, and the lowercase epithets on the following lines are
  ignored.
- The abbreviation reconciliation already carries a genus forward through
  the document. Genus-header reading is similar in spirit.

## Existing building blocks: dictionaries

The hash dictionary (`pkg/io/dict`) already contains the word classes this
plan needs, and one `Lookup` returns all of them for a word at once:

| Dictionary | Use in this plan |
|------------|------------------|
| `InSpecies` | Known epithet. Main positive signal for epithet lines. |
| `InAmbigSpecies` | Epithet that is also a common word. Accept only with verification or strong context. |
| `NotInSpecies` | Word that should not be read as an epithet. Reject. |
| `CommonWords` | Ordinary word. Negative signal, both for epithets and for region detection. |
| `InGenera`, `InUninomials` | Known genus. Needed for genus headers and the genus part of inverted pairs. |
| `InAmbigGenera` | Ambiguous genus. Accept as a header only with supporting evidence. |
| `InAmbigGenusSp` | Known genus–epithet pairs for ambiguous genera. Confirms a reconstructed pair without a network call. |
| `Ranks` | `var.`, `subsp.`, `f.` lines that attach to the previous species. |

Because lookups for words outside the dictionary are false only on a
64-bit hash collision, these checks are effectively exact and cheap. They
can run on every line in a candidate region.

The dictionaries play two roles:

1. **Region detection.** The share of line-initial lowercase words found
   in `InSpecies` is a strong signal that a block of lines is an index or
   list. Prose rarely starts many consecutive lines with known epithets.
2. **Candidate filtering.** Inside a region, an epithet line is a
   candidate only if its first word passes the dictionary checks above.
   This keeps the number of reconstructed names, and so the number of
   verification calls, small.

## Approach

### 1. Detect index-like regions

Split the text into lines (using token offsets and the original text) and
score a sliding window of lines. Features:

- **Epithet density:** share of lines starting with a lowercase word in
  `InSpecies`/`InAmbigSpecies`.
- **Genus density:** share of lines starting with a word in `InGenera` or
  `InUninomials`.
- **Alphabetical order** of line-initial words within the window. Probably
  the strongest layout signal; OCR rarely produces it by accident.
- **Page references:** numbers at line ends, comma-number sequences
  (`rapa, 12, 45`).
- **Short lines** with little sentence punctuation.
- **Few common words** (`CommonWords`, stop words).
- **Indentation or leading dashes** (`— rapa`, `  rapa`).

A small classifier (Bayes, consistent with the rest of gnfinder) labels
windows as `index`, `list` or `prose`. Adjacent windows with the same
label are merged into regions.

OCR often interleaves two-column indices into one stream. The detector
should at least flag such regions; reconstructing the columns is out of
scope for now.

### 2. Read regions with layout grammars

Grammars run only inside detected regions, never in prose.

**Inverted pairs**

Pattern: lowercase epithet, optional `,` or `(`, capitalized genus,
optional `)`, optional page numbers.

- Epithet must be in `InSpecies` or `InAmbigSpecies`, and not in
  `NotInSpecies`.
- Genus must be in `InGenera`, `InUninomials` or `InAmbigGenera`.
- Reconstruct `Genus epithet`. For ambiguous genera, check the pair in
  `InAmbigGenusSp` first.

**Genus header**

- A line that starts with a known genus (optionally followed by an
  author, a family name or page numbers) sets the "current genus".
- Following lines that start with an epithet (optionally after a dash or
  indentation) are attached to the current genus.
- Lines starting with a rank (`Ranks`) attach to the previous species and
  produce trinomials.
- The current genus is dropped when:
  - a new genus header appears;
  - a line starts with a word that fails the epithet checks;
  - alphabetical order of the epithets is broken (a soft signal; OCR and
    synonym lists sometimes break it);
  - the region ends.

### 3. Verify reconstructed names

Verification is the main protection against false positives:

- Exact verification of the reconstructed name: strong evidence.
- Pair confirmed by `InAmbigGenusSp`: strong evidence without a network
  call.
- Epithet in `InSpecies`, name not verified: medium evidence; could be a
  combination missing from the index or a misreading of the layout.
- Epithet only in `InAmbigSpecies`, name not verified: reject.

The taxonomic profile check from `PLAN_NGRAM.md` applies here too. The
first-pass names (and the genus headers themselves) give the document's
profile, and reconstructed names that fit it gain weight.

Unverified reconstructed names can also be passed to the fuzzy-matching
checks of `PLAN_NGRAM.md`, which handles OCR errors inside indices.

## Shortcut: lone epithets through `/abbr_names`

A cheaper first step that needs no region classifier and no changes in
gnames. Lone epithets after a detected genus are sent to the existing
gnames `/abbr_names` endpoint as abbreviated names with a short genus
prefix (`Brassica` -> `Bra. napus`, `Bra. oleracea`, ...). Lists that do
not resolve give nothing, which is an acceptable failure mode; the ones
that do resolve give new names with group-level evidence.

### What the endpoint already provides

- **Prefixes of any length.** `Bra.` is a valid abbreviation; candidate
  genera are filtered by `HasPrefix(genus, prefix)`.
- **Prefix length does not change scores.** Evidence is measured against
  all genera with the same first letter (`FirstLetter`,
  `AbbrPrefixSize`). A 3-letter prefix only leaves fewer candidates, so
  one acceptance threshold works for any prefix length.
- **Genus hints.** `GenusHints` raises the rank of a genus without
  excluding other candidates. The last detected genus is sent as a hint.
- **Group scoring.** All epithets of a run go in one request, and
  `Tolerance` allows some of them to be unmatched. A list with a few
  junk lines still resolves; a run of prose words usually does not.

### Building runs

- A **run** is the lone lowercase tokens after the last genus (full or
  abbreviated) and up to the next capitalized genus.
- Each epithet of a run must be in `InSpecies` or `InAmbigSpecies`, not
  in `NotInSpecies`, and be at least 3 letters long. This needs a
  dictionary lookup on every lowercase token. Measured on the 1 MB
  `seashells_book.txt`: ~3.4 ms for 104k lookups (~33 ns each, no
  allocations), about +5% of a heuristic-only run (~65 ms) and +2% with
  Bayes (~174 ms). Lowercasing must avoid allocations
  (`strings.ToLower` on every token raises the cost to ~12 ms).
- A rank (`Ranks`) followed by an epithet attaches to the previous
  epithet and is sent as a trinomial.
- **Minimum size:** at least 3 epithets in a run, at least 2 of them in
  `InSpecies` (not only `InAmbigSpecies`). Runs of common epithets
  (`alba`, `minor`, `major`) occur in prose and match some genus with
  almost any prefix.
- The prefix is the first 3 letters of the last genus. A genus of 3
  letters or less is sent in full. See "OCR errors in the genus" for
  the retry with a 1-letter prefix.
- OCR errors inside a run: a damaged epithet fails the `InSpecies`
  check. A single such token between valid epithets does not break the
  run; it is sent with the others and `Tolerance` absorbs it if it does
  not match.

### Accepting results

If the returned genus differs from the last detected genus, the header
was usually missed or the list moved to another genus. Another genus
that only shares the prefix is then most likely wrong as well. So:

- **Accept** when the top candidate is the last detected genus.
- **Accept** when the top candidate is a close spelling variant of it
  (small edit distance), which covers OCR errors in the header genus
  (`Brassiea` -> `Brassica`). This is where the endpoint is better than
  plain verification.
- **Reject** any other winner. This loses some recall and avoids false
  positives that are hard to notice later.

### OCR errors in the genus

The prefix is a hard filter (`HasPrefix(genus, prefix)`), not a score.
An OCR error inside the prefix (`Bnassica` -> `Bna.`) removes the right
genus from the candidates, and no acceptance rule can bring it back.
The more letters the prefix has, the more likely this is.

Two passes handle it:

1. **3-letter prefix.** Most runs resolve here: few candidates, and the
   genus hint ranks the header genus first.
2. **1-letter prefix**, only for runs that did not resolve in pass 1
   (no candidates, or a winner rejected by the rules above). The same
   run is sent again with the first letter as prefix and the detected
   genus as hint. Evidence is measured against the first letter in
   both passes, so scores stay comparable; only the number of competing
   candidates grows. A winner is accepted only if it fuzzy-matches the
   detected genus (small edit distance), so `Bnassica` resolves to
   `Brassica` and unrelated `B*` genera are rejected.

The second request is made only for failed runs, so its cost scales
with the number of damaged or unknown headers, not with the number of
lists.

Not covered: OCR errors in the first letter (`B`/`R`, `C`/`G`, `E`/`F`,
`I`/`l`). Trying OCR-confusable first letters would be a third pass;
add it only if the annotated set shows such errors are common.

A simpler alternative is to verify `LastGenus epithet` for every epithet
of a run in one gnverifier batch. `/abbr_names` adds group-level scoring
(the main protection against prose) and tolerance to OCR errors in the
genus.

### Cost

- Local: the dictionary lookups above.
- Network: one `/abbr_names` request per run, since a request takes one
  abbreviation, plus a second request for each run that failed the
  first pass. Requests for different runs can go in parallel. If
  documents with many lists make this a bottleneck, a batch endpoint
  for several groups per request is the gnames-side change to make.

### Relation to the full approach

The shortcut covers the genus-header pattern without region detection:
the run gates and group scoring take the place of the classifier.
Inverted pairs are not covered. Output needs the same multiple spans as
the full approach (genus span separate from the epithet span), with
reconstruction type `genusHeader` and the `/abbr_names` score.

After it is built, measure how much index recall remains for the region
classifier and grammars, and decide whether they are still needed.

## Blind genus resolution: epithets to genera

A third layer after the two-pass lookup: resolve a run of epithets to
genera without any letters of the genus. It needs a new gnames endpoint,
but mostly reuses the `/abbr_names` scoring.

### Why it generalizes `/abbr_names`

`/abbr_names` scores a candidate genus with (`score.go`, `evidence`):

```text
evidence = log10(prefixSize / keyGenera) - log10(genusSize)
```

- `prefixSize`: size (distinct epithet stems) of all genera with the
  first letter of the prefix;
- `keyGenera`: number of genera with this epithet stem;
- `genusSize`: size of the candidate genus.

It measures how unlikely it is that the genus has the epithet by chance.
The prefix only defines the set of possible genera. With all genera as
that set, the same formula works when no genus letters are known.

### Algorithm

1. **Stem-only lookup.** `abbr_lookups` is keyed by first letter and
   stem (`c-elegans`). Blind resolution needs an index on the stem
   alone (or 26 key lookups per stem). This is a gnames change.
2. **Candidates from rare epithets.** Common epithets (`alba`, `minor`)
   belong to thousands of genera and are useless for finding
   candidates. Take the K rarest stems of the run (lowest `keyGenera`)
   and use the union of their genera as candidates.
3. **Score candidates against all epithets** of the run with the
   evidence formula. Common epithets add a little; large genera
   (*Carex*) are already penalized by `genusSize`. The document's
   TaxonStats can act as a prior for ties, like `DominantClass` in
   `/abbr_names`.
4. **Lists with several genera.** Greedy set cover: take the best genus,
   remove the epithets it explains, repeat while evidence stays above a
   threshold. In ordered lists, breaks in alphabetical order hint at
   genus boundaries.
5. **Output:** ranked genera per segment of the run, with the epithets
   each one covers and its evidence. gnfinder decides what to accept.

### What it adds

- **Missed or unreadable genus headers,** including OCR errors in the
  first letter (`B`/`R`, `C`/`G`), which neither pass of the shortcut
  handles. The resolved genus is compared with a genus detected nearby
  (fuzzy match, first letter included), or accepted on its own when the
  evidence is strong.
- **Lists without a header in the text:** table columns, or a genus
  given on a previous page.
- **Cross-check:** when the shortcut and blind resolution agree, the
  result is very reliable.

### Risks

- **Significance.** Against all genera, chance matches are more likely.
  Short runs of common epithets will fit some genus. Run gates must be
  stricter than in the shortcut: require at least two rare epithets
  (low `keyGenera`), not just two `InSpecies` hits.
- **Query cost.** Stem-only lookups of common stems return large result
  sets. Cap genera per stem, or skip stems above a `keyGenera` limit as
  candidate sources (they can still be scored against).
- Requests should be made only for runs that the shortcut did not
  resolve, so the cost scales with failures, not with all lists.

### Evaluation without new annotation

Take binomials already verified in real documents, group them as they
appear in lists, remove the genera and measure how often the resolver
recovers them, by run length and epithet rarity. This gives the
minimum-run thresholds and the K for candidate generation directly.

## Main risk

Reading lowercase words as epithets is very error-prone in prose. The
quality of this feature therefore depends on region detection. Two rules
limit the damage:

- Grammars never run outside detected regions.
- Inside regions, a candidate needs both a dictionary hit and either
  verification or an `InAmbigGenusSp` confirmation, unless the epithet is
  unambiguous (`InSpecies` only) and the region score is high.

## Output

A reconstructed name is often not a continuous string in the text: the
genus may be on a header line several lines above the epithet. The output
needs:

- **Multiple spans.** Keep `offsetStart`/`offsetEnd` for the main span
  (the epithet line, or the whole inverted pair), and add the genus span
  separately when it is elsewhere.
- **Reconstruction type:** `inverted` or `genusHeader`.
- **Verbatim text** of the spans as found, plus the reconstructed name.
- **Region label** and score, so users can filter by confidence.

This is a schema change. It should be designed together with the
provenance fields of `PLAN_NGRAM.md` (which pass found a name) and agreed
on early with downstream users such as BHL name indexing.

The feature is opt-in at first (a config option and CLI flag).

## Training and evaluation data

- Index and checklist pages from BHL-style OCR text, covering both
  patterns, plus two-column OCR layouts.
- Prose pages with many lowercase Latin-looking words as negatives, to
  measure false region detection.
- Annotations at two levels:
  - lines labelled as index/list/prose, for the region detector;
  - names with their spans, for end-to-end precision and recall.

Measure separately:

- region detection precision and recall (per line);
- name recall within index regions;
- false positives caused by grammars running on misdetected prose.

## Relation to other plans

All plans share the same shape: generate candidates, then check them with
dictionaries, verification, taxonomic profile and context.

- `PLAN.md`: context-aware false-positive detection. Comes first.
- `PLAN_INDEX.md` (this plan): new candidates from layout. Names are
  spelled correctly, so reconstructed names verify reliably. This may give
  more recall for less risk than the n-gram pass, so it can come before
  or alongside it.
- `PLAN_NGRAM.md`: new candidates from misspellings. Its fuzzy checks can
  also be applied to unverified reconstructed names from indices.

## Order of work

1. Build an annotated set of index, checklist and prose pages.
2. Implement the `/abbr_names` shortcut (lone epithet runs, gates,
   acceptance rule) behind an opt-in flag. Measure precision and recall
   on the annotated set, and decide whether the steps below are needed.
3. Prototype blind genus resolution offline on verified binomials with
   genera removed. If recovery is good, add the stem-only index and
   endpoint to gnames and use it for runs the shortcut did not resolve.
4. Add line splitting based on token offsets and the original text.
5. Implement region features, using the existing dictionaries, and train
   the region classifier. Measure it on its own.
6. Implement the inverted-pair grammar (simpler, no state).
7. Implement the genus-header grammar, including rank lines.
8. Add verification and `InAmbigGenusSp` checks for reconstructed names.
9. Design the output schema changes together with `PLAN_NGRAM.md`.
10. Add the opt-in flag, tune thresholds, decide on enabling by default.
