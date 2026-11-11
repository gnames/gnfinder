# Roadmap: name-finding improvements

This document ties together the plans for improving gnfinder:

| Plan | Topic |
|------|-------|
| `PLAN.md` | Context-aware false-positive detection |
| `PLAN_NGRAM.md` | Second pass for misspelled and unknown names |
| `PLAN_INDEX.md` | Names in indices and lists with non-standard word order |
| `PLAN_AUTHORS.md` | Authorship of found names, and author mentions |
| `PLAN_CASE.md` | Names with non-standard capitalization |
| `PLAN_VERNACULAR.md` | Vernacular names and linking them to taxa |
| `PLAN_FP_CORPUS.md` | Labeled BHL corpus of ambiguous names used as words |

## Central idea

All plans share one shape: a **generator** proposes candidates, and
**checks** decide which candidates are names. Each generator is held back
on recall by fear of false positives.

A fast, good-quality false-positive detector shared by all generators
changes this. Generators can be tuned for recall, and the shared detector
handles precision. The detector is therefore the core of the roadmap, not
one feature among several. `PLAN.md` is its starting point, but its scope
widens from ambiguous dictionary words to every candidate from every
generator.

## Architecture

```text
            text
              │
   ┌──────────┴───────────┐
   │ tokens, lines,        │  shared preprocessing
   │ regions, case         │
   └──────────┬───────────┘
              │
 ┌────────────┼─────────────┬──────────────┬─────────────┬────────────┐
 │ first pass │ index       │ n-gram +     │ case        │ vernacular │
 │ (current)  │ grammars    │ fuzzy lookup │ variants    │ gazetteer  │
 └────────────┴──────┬──────┴──────────────┴─────────────┴────────────┘
                     │                                    generators
                     │ candidates (common interface)
              ┌──────┴───────┐
              │ stage 1:     │  local, fast: dictionaries,
              │ local filter │  context, morphology
              └──────┬───────┘
                     │ survivors
              ┌──────┴───────┐
              │ stage 2:     │  verification (with authorship),
              │ verification │  taxonomic profile, document style
              └──────┬───────┘
                     │
              ┌──────┴───────┐
              │ final score  │  calibrated odds
              └──────┬───────┘
                     │
                  output      names, spans, provenance, flags
```

Authorship detection (`PLAN_AUTHORS.md`) runs on candidates after stage 1
and feeds its result into stage 2 verification.

Vernacular names (`PLAN_VERNACULAR.md`) follow the same path, but stage 2
is linking to taxa rather than verification of a scientific name.

## Shared components

These are built once and used by several plans.

### Candidate interface

Every generator produces candidates with the same structure:

- normalized name and verbatim text;
- one or more spans (a reconstructed index name can have the genus and
  epithet in different places);
- generator name (`firstPass`, `index`, `ngram`, `fuzzy`, `case`,
  `vernacular`);
- generator-specific features (edit distance and error type, region
  score, case mode, n-gram score);
- context (words before and after, line, region).

### Shared false-positive detector

- Works on any candidate, not only ambiguous names.
- One shared context model; generator-specific priors, or the generator as
  a feature.
- Trained on negatives from every generator, since each produces
  different false positives:

  | Generator | Typical false positives |
  |-----------|-------------------------|
  | First pass | Ambiguous words (`America`, `La`, `Maria`) |
  | N-gram / fuzzy | Latin-looking words: anatomical, medical, chemical terms |
  | Index | Ordinary lowercase words read as epithets |
  | Case | People and place names (`Santa Rosa`, `Costa Rica`) |
  | Authorship | Start of the next sentence read as an author |
  | Vernacular | Ordinary words (`swift`, `bear`, `rail`, `kite`) |

- Odds are calibrated per generator, so one threshold means the same thing
  whichever generator produced a candidate.

**Limits.** The detector only rejects; it cannot recover names that no
generator proposes. It does not judge spans (authorship ends, index
reconstruction). In indices, tables and lists, context words are weak
(page numbers, other names), so layout, dictionaries and verification
carry those cases.

### Two-stage checking

- **Stage 1 (local).** Dictionaries, context, morphology. Fast, offline,
  prunes most candidates.
- **Stage 2 (remote).** Verification, taxonomic profile, document style.
  Runs only on survivors, so network calls scale with real names, not
  with candidates.

### Line and region model

Line splitting from token offsets and the original text, line-level
features (case, page references, alphabetical order, indentation), and
region labels (`prose`, `index`, `list`, `heading`). Used by
`PLAN_INDEX.md` and `PLAN_CASE.md`, and as features for the detector.

### Token case feature

Replace the boolean `IsCapitalized` with `lower`, `Capitalized`,
`ALLCAPS`, `MiXed` (`PLAN_CASE.md`). Used by the case generator, the
region model and the detector.

### Document-level features

Computed after a first scan of the document:

- **Taxonomic profile** from verified first-pass names
  (`PLAN_NGRAM.md`).
- **Document style**, for example whether capitalized epithets verify
  (`PLAN_CASE.md`).
- **Vernacular–scientific pairs** and document-level vernacular linking
  (`PLAN_VERNACULAR.md`). In texts without scientific names, the profile
  is bootstrapped from low-risk vernacular names.

### Dictionaries

The existing hash dictionary (`pkg/io/dict`) is used throughout. New
entries planned:

- author words and abbreviations (`PLAN_AUTHORS.md`);
- a local fuzzy index over known genera (`PLAN_NGRAM.md`), possibly a
  separate structure;
- a vernacular phrase gazetteer with risk levels
  (`PLAN_VERNACULAR.md`). Multiword phrase matching needs a trie or
  Aho–Corasick automaton, so this is a separate structure, loaded only
  when vernacular detection is enabled.

### Output schema

Designed once, for all plans:

- verbatim text, normalized name, multiple spans;
- generator (provenance) and flags (`allCaps`, `titleCase`,
  `capitalizedEpithet`, `cultivar`, `inverted`, `genusHeader`,
  `fuzzy`);
- authorship (verbatim, normalized, verification outcome);
- calibrated odds;
- vernacular names as a separate category: language, linked taxa with
  confidence, candidate list when ambiguous, evidence used.

This is a schema change for downstream users (for example BHL name
indexing) and should be agreed on early. New generators are opt-in until
measured.

### Evaluation corpus

One shared annotated corpus, with every candidate from every loose
generator labelled as name or not:

- modern literature, including headings and tables;
- older BHL literature (OCR errors, capitalized epithets, indices);
- non-English text;
- horticultural and non-scientific text;
- texts for lay readers (popular nature writing, field guides) for
  vernacular names;
- line-level region labels and authorship spans.

**Annotation help.** Use an LLM offline to label candidates in context,
spot-check a sample by hand, and train the fast local models on the
result. gnfinder stays fast and offline; the expensive model is used only
to produce labels.

Report precision and recall per generator, and keep the current pipeline
as a baseline for every change.

## Phases

### Phase 0: foundations

- Evaluation corpus and labelling workflow, baseline measurements of the
  current pipeline.
- Candidate interface.
- Token case feature (no behaviour change).
- Output schema design.
- Start mining vernacular–scientific pairs from BHL with the current
  pipeline (`PLAN_VERNACULAR.md`). Independent of everything else; the
  data is needed later for training and linking.

### Phase 1: shared false-positive detector

- `PLAN.md`, widened to any candidate.
- Context, dictionary and morphology features; calibrated odds.
- Applied first to the current first pass, which may then be loosened for
  more recall.

### Phase 2: two-stage pipeline and document features

- Stage 1 / stage 2 split.
- Taxonomic profile and document style.
- Verification with authorship (`PLAN_AUTHORS.md`, Part 1, steps 1–7):
  improves verification and profile precision for later phases.

### Phase 3: generators, in increasing order of risk

1. **All-caps names** (`PLAN_CASE.md`, Case 1). Low risk, small change.
2. **Index and list reading** (`PLAN_INDEX.md`), with the line and region
   model. Names are spelled correctly, so reconstructed names verify
   reliably.
3. **Misspelled and unknown names** (`PLAN_NGRAM.md`): fuzzy dictionary
   lookup, then the n-gram model.
4. **Title-case lines** (`PLAN_CASE.md`, Case 2), reusing the line model.
5. **Historically capitalized epithets** (`PLAN_CASE.md`, Case 3),
   reusing the epithet n-gram model, profile and document style.

### Phase 4: extensions

- Authorship in index regions (`PLAN_AUTHORS.md`).
- Cultivar epithets (`PLAN_CASE.md`).
- Standalone author detection (`PLAN_AUTHORS.md`, Part 2).
- Author identity linking, as a separate service or in gnverifier, using
  offline snapshots (IPNI, Bionomia, Wikidata).

### Phase 5: vernacular names

`PLAN_VERNACULAR.md`. Depends most of all on the shared components: the
detector (is it an organism?), the taxonomic profile (which one?), the
line and region model (field guides are often lists) and the output
schema.

1. Vernacular data collection (iNaturalist first), licensing check, risk
   levels.
2. Phrase matcher with normalization, English first.
3. Linking through vernacular–scientific pairs and document-level
   reconciliation.
4. Taxonomic profile, including bootstrapping from low-risk names.
5. Detector for high-risk names; geography and popularity priors.
6. Other languages.

## Dependencies

```text
Phase 0 ──► Phase 1 ──► Phase 2 ──► Phase 3 ──► Phase 4 ──► Phase 5

case feature ─────────────► all-caps, title case, capitalized epithets
line/region model ────────► index reading, title case, vernacular lists
taxonomic profile ────────► n-gram pass, capitalized epithets, vernacular
epithet n-gram model ─────► capitalized epithets
authorship verification ──► authorship in indices, author mentions
shared detector ──────────► all generators, vernacular most of all
BHL pair mining ──────────► vernacular linking and training
```

## Open decisions

- **Detector model.** Start with naive Bayes for consistency with the rest
  of gnfinder. Move to logistic regression if precision levels off because
  of correlated features; both stay dependency-free in Go.
- **Output schema.** Exact field names, and how multiple spans fit
  existing formats (CSV, TSV, JSON).
- **Defaults.** Which generators become default after measurement, and
  with which thresholds.
- **Fuzzy index.** Part of the hash dictionary or a separate structure;
  depends on memory footprint and load time.
- **Verification load.** Acceptable number of verification calls per
  document for each generator.
- **Vernacular resolution.** In gnfinder with a local gazetteer, or in
  gnames/gnverifier as a vernacular-to-scientific service.
- **Vernacular data licensing**, especially for iNaturalist.
