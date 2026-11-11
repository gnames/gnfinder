# Plan: vernacular names

## Problem

Most people know organisms by their vernacular names, not scientific
ones. Detecting vernacular names in BHL texts, and linking them to taxa,
would make the literature much more accessible to lay readers and is
important for BHL outreach.

Vernacular names are even more prone to false positives than scientific
names. Many are ordinary words, and many map to several taxa.

This plan depends on two shared components from `ROADMAP.md`: the
taxonomic profile and the false-positive detector. It should start after
both are reliable.

## How vernacular names differ from scientific names

For scientific names, the hard part is detection; once found, a name
mostly identifies its taxon. For vernacular names it is the opposite.
Detection is dictionary lookup and is easy. Two decisions after it are
hard:

1. **Is it an organism at all?** `swift`, `rail`, `kite`, `crane`, `seal`,
   `bear`, `jack`, `swallow` are mostly ordinary words. This is the
   false-positive detector's job.
2. **Which organism is it?** `robin` is *Erithacus rubecula* in Britain
   and *Turdus migratorius* in North America. `oak` is a genus, `beetle` an
   order. This is entity linking; the taxonomic profile and geography do
   most of the work.

## Data sources

- **iNaturalist** first. Its names are associated with languages and
  places, which helps geographic disambiguation, and its observation
  counts give popularity priors.
- **GBIF, Catalogue of Life, Wikidata, ITIS** for wider coverage.
- **Licensing.** Check the licence of the iNaturalist vernacular data
  before shipping a derived dictionary.
- **gnames / gnverifier.** Check how much vernacular data is already held
  there. Vernacular-to-scientific resolution could live there, like
  verification of scientific names.

## Risk levels

Pre-compute a risk level for each vernacular name, as the ambiguous-name
dictionaries do now. Risk can be estimated from how often the string
occurs in general text compared with biodiversity text.

| Level | Examples | Requirement |
|-------|----------|-------------|
| Low | `ruby-throated hummingbird`, `red-eyed vireo` | Light checks |
| Medium | `chickadee`, `armadillo` | Detector score |
| High | `swift`, `rail`, `bear`, `robin` | Detector and profile support |
| Group words | `birds`, `beetles`, `trees` | Skip, or report separately as higher-taxon mentions |

## Candidate generation

- **Phrase matching.** Vernacular names are often several words long.
  Match over tokens with a trie or Aho–Corasick automaton, not single-word
  hash lookups.
- **Normalization.** Plural, possessive, capitalization and hyphenation
  variants: `Red Fox`, `red foxes`, `fox's`, `blue-jay`.
- **Language.** Use gnfinder's language detection (`pkg/ent/lang`) to load
  only names in the document's language.
- **Scope.** Start with English and simple plurals. Languages with
  compounds or heavy inflection (German, Russian) need more work later.
- **Longest match wins.** `American robin` takes precedence over `robin`.

## Signals

### Vernacular–scientific pairs

BHL texts often give both names: `American robin (Turdus migratorius)`,
`Turdus migratorius, the American robin`.

- **Certain linking** of that mention.
- **Document-level linking.** Later mentions of `robin` in the same
  document link to the same taxon, as the abbreviation reconciliation
  does for genera.
- **Training and linking data.** Mined across BHL, these pairs give a
  large set of vernacular-to-taxon mappings and labelled contexts. Mining
  can start early with the current pipeline (see Order of work).

### Taxonomic profile

- From verified scientific names in the document, as in `PLAN_NGRAM.md`.
- **Bootstrapping** for texts written for lay readers, which may have no
  scientific names: build the profile from low-risk vernacular names
  first (`blue jay`, `ruby-throated hummingbird` → birds), then use it to
  decide high-risk ones (`robin`, `swift`, `kite`).

### Geography

- Place associations of iNaturalist names.
- Place names detected in the document and BHL item metadata (place of
  publication, subject geography).
- Separates, for example, the British and American robin.

### Popularity priors

iNaturalist observation counts give a default when other evidence is
weak: an unqualified `robin` in an American text is almost always
*Turdus migratorius*.

### Context

The shared false-positive detector decides whether a mention refers to an
organism (`swift` the bird vs. `swift` the adjective; `bear` the animal
vs. `bear` the verb). Training data needs negatives from the ordinary
uses of high-risk names.

### Layout

Field guides and checklists are often lists. The line and region model
(`PLAN_INDEX.md`) helps there; vernacular and scientific names often sit
on the same line.

## Output

A separate category, never mixed silently into scientific names:

- matched text, spans and normalized form;
- language;
- linked taxon or taxa, with confidence;
- a list of candidate taxa when ambiguous, instead of a forced single
  choice;
- risk level and the evidence used (pair, profile, geography, prior);
- links to taxon pages, which make the result useful for BHL readers.

Opt-in (a config option and CLI flag). The gazetteer is loaded only when
vernacular detection is enabled, possibly one language at a time, to keep
memory use and start-up time low for everyone else.

## Training and evaluation data

- Vernacular–scientific pairs mined from BHL.
- Texts for lay readers: popular nature writing, field guides,
  horticultural texts.
- Negatives: ordinary uses of high-risk names in general text.
- Texts from different regions, to test geographic disambiguation.

Measure separately:

- detection precision and recall per risk level;
- linking accuracy (correct taxon), with and without pair, profile and
  geography evidence;
- share of ambiguous mentions left as multiple candidates.

## Order of work

1. **Early, independent of other plans:** mine vernacular–scientific
   pairs from BHL using the current pipeline.
2. Collect and normalize vernacular data (iNaturalist first); check
   licensing and what gnames already holds.
3. Compute risk levels for English names.
4. Build the phrase matcher with normalization (English).
5. Linking with pairs and document-level reconciliation.
6. Add the taxonomic profile, including bootstrapping from low-risk
   names.
7. Add the shared false-positive detector for high-risk names.
8. Add geography and popularity priors.
9. Output fields and opt-in flag.
10. Other languages.
