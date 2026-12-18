# Verified Go context

`ownscout context` is the core local context engine. It ranks declarations
rather than generating an answer. Start with a question or identifier, inspect
the first few excerpts, then use `ownscout context expand` to read a full
declaration. No model or service is needed. `ownscout collect` is the literal
search packet collector built on the same verified-span pipeline. See the
[worked example](../README.md#ask-about-a-go-checkout).

## What is searched

- Supply a Git working-tree root with a commit. `bfd` discovers visible,
  non-ignored regular `.go` files up to 1 MiB. It does not follow symlinks.
  Test files are opt-in (`--tests`). Only saved changes on disk are visible.
- The Go parser reads top-level declarations and attached comments. Grouped
  declarations use the first name. Malformed files appear in `index.skipped`;
  `index.files` counts successfully parsed files. An unsuccessful read is an
  error. Build tags are not evaluated.
- A BM25 ranker matches terms in identifiers, comments, strings and code.
  It boosts declaration names and passes a fraction of the score to direct
  callers and callees. These links are syntax hints, **not type-checked**:
  they cover local functions and package selectors in a root module. Shadowed
  names, nested modules, methods and indirect calls may be missed or ambiguous.
  Queries with no useful vocabulary overlap can miss the answer entirely.
- The strongest declaration goes first. For slots two and three, prefer
  distinct files with more matching lines according to case-insensitive
  literal `bgrep` searches. Remaining declarations follow score order.
  `matched` and `via` describe the declaration, not necessarily the visible
  window. `omitted` counts ranked declarations outside the response.

## Response shape

The JSON response is a verified slice, not a raw search dump:

- `context_id` identifies the query or expansion against the current commit.
- `lead` is a deterministic one-sentence summary of the top verified match. It
  is not a generated semantic answer; ranking relevance remains the reader's
  judgement.
- `index` reports parsed files, reused parses and skipped malformed files.
- `results` are ranked excerpts with a stable `id` (`E1`, `E2`, ...), `path`,
  `symbol`, line range, matching terms, optional call `via`, excerpt `text`,
  `content_hash`, `freshness` (`current`), and an expand `ref`.
- `relations` lists directed call hints (`from`, `from_id`, `to`, `to_id`,
  `kind`, `basis`) among the returned declarations. These are syntax hints,
  not type-checked facts.
- `uncertainty` states the limits that apply to this response, such as lexical
  ranking, truncated previews, skipped files and omitted declarations.
- `omitted` counts ranked declarations outside the response.
- `next` lists concrete follow-up commands, starting with the expand handle.
- `packet` appears with `--json --with-packet` and is reusable packet-v1
  evidence for exactly the displayed excerpts.

Human output shows the same `id`, hash, freshness, relations, uncertainty
and next actions.

## What can be reused

`--budget-bytes` limits the **whole serialized response**, including metadata,
escaping, optional packet and final newline. It is not a token estimate.
Defaults: 4,096 bytes and six declarations for `context`, 65,536 bytes for
`expand`. The maximum is 1 MiB. Preview windows start at up to 12 lines,
shrink to fit, and never split a line. Expansion returns the full declaration
or fails. Use `--json --with-packet` to export packet-v1 evidence for exactly
the excerpts you received.

The engine hashes the selected file again before extracting an excerpt,
verifies normalized excerpt hashes against disk, and checks HEAD before
emitting results. These checks are not an atomic snapshot. Recheck before
using old evidence. References bind a path and physical declaration range
to the raw file digest. They are portable to a matching checkout, require
no saved session, and do not authenticate the sender.

Exit `0` means verified results, `1` means no matches or a stale/unavailable
reference, and `2` means usage, tool, read, verification or budget failure.
Failures use the standard OwnScout result shape on stdout with no partial
result; success emits the context schema with `--json` or the human excerpt
format without it. Rerun `context` on stale references; increase the budget if
the first result cannot fit.

`--cache` opts into a per-checkout metadata file under the OS user cache
(`$XDG_CACHE_HOME/ownscout/go-v1` on Linux, normally `~/.cache/ownscout/go-v1`).
It contains paths, names, calls, hashes and terms derived from code, including
comments and string literals. Treat it as private. Each run discovers and
hashes files, reuses unchanged parses, rebuilds links and rankings, and runs
Blood search. It avoids repeat parsing, **not** all filesystem reads.
An updated snapshot replaces the prior one by rename. Deleting the cache is
safe. `index.reused` is the count of reused parses.

## A reproducible outside check

`make context-eval` builds `ownscout` and replays a pinned slice of this
repository's history. It needs Python 3, Git history, Go and Blood. The
script clones locally into a temporary directory. It never builds or
executes historical code. To inspect individual predictions or run the
second repository (provide a local clone of [Cobra](https://github.com/spf13/cobra)):

```bash
python3 tools/eval-context.py --details
python3 tools/eval-context.py --source /path/to/cobra \
  --revision 27be41434d8149d6d08273b751ec070ad9bf6479 --max-cases 25
```

The query is a non-merge commit title. Only the parent checkout is searched.
An eligible parent has at least ten non-test Go files, and the change touches
at least one of those existing files. A hit means **any** such file appears
in the first one or three results. The baseline counts matching lines per file
with `bgrep` using title words of at least three characters minus common words.
The engine's budget is 8,192 bytes. Scope mismatches fail the replay; the
minimum target is a 60% top-three hit rate.

| History | Changes | Blood first | Context first | Blood top 3 | Context top 3 |
|---|---:|---:|---:|---:|---:|
| OwnScout `862b76f` (tuning) | 37 | 15 | 22 | 36 | 36 |
| Cobra `27be414` (held out) | 25 | 11 | 13 | 21 | 21 |

Before file-level Blood ranking, declaration ranking alone found 28 of 37
in OwnScout's top three. The hybrid was tuned on those cases, then applied
unchanged to Cobra. The latter improved first place by two cases and tied
on top three. Titles sometimes name symbols, large files are common targets,
and touched files are imperfect relevance labels. This measures file
localization, not line relevance, coding success, token savings or performance
against a commercial context engine.
