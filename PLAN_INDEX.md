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
2. Add line splitting based on token offsets and the original text.
3. Implement region features, using the existing dictionaries, and train
   the region classifier. Measure it on its own.
4. Implement the inverted-pair grammar (simpler, no state).
5. Implement the genus-header grammar, including rank lines.
6. Add verification and `InAmbigGenusSp` checks for reconstructed names.
7. Design the output schema changes together with `PLAN_NGRAM.md`.
8. Add the opt-in flag, tune thresholds, decide on enabling by default.
