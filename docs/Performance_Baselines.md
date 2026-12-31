# Preliminary large-artifact baselines

These are exploratory measurements, not responsiveness targets. Bubble Tea
model benchmarks do not measure terminal transport or human input. Physical
terminal latency and many editing positions remain to be measured; graphical
image protocols and near-limit images are measured in-process under
[Media memory and rendering costs](#media-memory-and-rendering-costs-task-31).
Allocations are not peak memory.

## Inputs

- **Document:** Leo Tolstoy, *War and Peace*, translated by Louise and Aylmer
  Maude, Project Gutenberg ebook 2600. Project Gutenberg lists the work as
  public domain in the USA; check local law before use. The standalone
  `internal/tui/testdata/war-and-peace.md` contains the complete UTF-8 text
  of [ebook 2600](https://www.gutenberg.org/ebooks/2600), updated June 14,
  2022, including its attribution, contents and full license. The supplied
  original has 3,359,405 bytes and SHA-256
  `e4bcf9042609b62c7de72a6f1b311f54c412943a9d641b7efcf79a464b5f31c8`.
  The artifact normalizes CRLF to LF, removes the UTF-8 BOM, adds a notice
  linking to the original, and marks the 15 books and two epilogues as level
  1 headings and their 365 chapters as level 2 headings. The printed contents
  remains unchanged. The artifact has 3,295,282 bytes and SHA-256
  `745c3694521d8462acf42d2311fcf644170288f875d617e9859ed458dd9fdd22`;
  it does not need to be regenerated or downloaded for the benchmarks.
- **Spreadsheet:** `internal/tui/testdata/mortgage-budget.md` is a standalone
  Parchment spreadsheet with a 360-month, $300,000 mortgage at 6%, plus three
  200-account monthly department budgets and a cross-sheet summary. The
  artifact has 610,324 bytes and SHA-256
  `03a54c18b9388a132b399dbcdc075feada5e3d065ccee9660e77a2c2b4e31a19`;
  it is saved in the repository and is not regenerated for the benchmarks. The
  payment factor is precomputed for that fixed rate and term; it is not a
  formula that adjusts when the rate changes. Tests check the final balance,
  a rollup, changes to inputs, and a circular dependency.
- **Note:** The README, User Guide, and Technical Guide joined in that order
  with one extra LF between files. At revision
  `1e654c2c90311afdb90652f0ac9a4e01d6777f10`, the files respectively had
  2,313, 24,688, and 15,284 bytes and 60, 489, and 286 LF characters. The
  result was 42,287 bytes,
  with 837 LF characters and SHA-256
  `44d17f83e7be00758ac45cb901cd9b163042f97e0e199d7f9803d36af973b164`.
  The benchmark reads the current checkout, so its contents and size may change.
- **Presentation:** `internal/tui/testdata/us-history.md` is a standalone
  Parchment presentation with 251 slides, one for each year from 1776 through
  2026. Each slide has an event and a short original paragraph; every third
  has three additional bullet points. Every fifth has an original, symbolic
  illustration, except every tenth has a graph instead: 83 lists, 25 embedded
  PNGs, and 25 editable embedded charts. Counting starts with 1776; the
  application also displays a separate title page.

  The graphs show population context, **not event-specific statistics**, using
  data from [OpenStax, U.S. History, United States Population Chart](https://openstax.org/books/us-history/pages/f-united-states-population-chart).
  They show the adjacent decade counts, except the 2025 slide uses the last
  two available censuses. The 1780 number is an estimate; census coverage and
  national boundaries changed over time. Each slide's notes link to a pinned
  Wikipedia year-page revision; these are starting points for further research,
  not citations for every detail. The history is not comprehensive or
  independently expert-reviewed. The 843,205-byte artifact has SHA-256
  `dfd69bc75d9dec28d222eadf6b4b8fb965ab9cf53139b9668e682d58e728fd26`.
- **Media:** Eight deterministic 512x512 PNG images per document or deck,
  8,400,222 encoded bytes for the document and 8,399,920 for the deck. The
  uncompressed RGBA pixels total 8 MiB. These are separate from the text
  workloads. Measurements force ANSI half-block fallback at 80x24 rather than
  Kitty, Sixel, or iTerm2. Existing artifact-file tests exercise rejection
  above the encoded-file limit, now 32 MiB.

## Measurements

Linux amd64, Go 1.27.1, Intel Core i7-1265U, source revision above plus the
uncommitted benchmark changes. Tests ran concurrently on a shared machine;
filesystem cache and other activity were not controlled. Values are medians
of three runs, rounded, and are indicative only.

| Component operation | Median time | Approximate bytes allocated/op |
| --- | ---: | ---: |
| Full novel repository load, warm file | 31.2 ms | 17.1 MB |
| Mortgage final balance evaluation, fresh evaluator | 12.8 ms | 8.4 MB |
| Department budget rollup, fresh evaluator | 9.5 ms | 8.8 MB |
| Guide note editor load | 206 µs | 208 KB |
| Guide note editor view, 80x24, middle | 150 µs | 9.2 KB |
| Guide note editor view, 120x40, middle | 306 µs | 19.1 KB |
| Guide note editor find | 176 µs | 4.1 KB |
| Guide note editor insert and undo | 278 µs | 583 KB |
| History presentation encode, with / without media | 6.34 / 2.57 ms | 9.07 / 0.54 MB |
| History presentation decode, with / without media | 7.73 / 4.07 ms | 6.04 / 0.65 MB |
| History presentation recovery draft, with / without media | 2.24 / 0.75 ms | 3.23 / 0.77 MB |

```sh
go test ./internal/filerepo -run '^$' -bench '^BenchmarkLoadNovelDocument$' -benchmem -benchtime=1x -count=3
go test ./internal/spreadsheet -run '^$' -bench '^BenchmarkMortgageBudget$' -benchmem -benchtime=100ms -count=3
go test ./internal/tui/editor -run '^$' -bench '^BenchmarkGuideNoteEditor$' -benchmem -benchtime=100ms -count=3
```

The document benchmark loads the saved artifact, not document reader rendering.
The editor sizes are widget dimensions, not a full terminal session. The
spreadsheet benchmarks calculate individual cells with a new evaluator on
each iteration, not the complete grid or a persisted workbook. Fixture setup
is outside the reported timings.

## Workflow measurements

The following are medians of three single-iteration runs with
`GOMEMLIMIT=512MiB`, on the same shared machine. These short and sometimes
compound operations are indicative, not a latency distribution. Setup is
outside timed sections except where explicitly included. File cache was warm
and filesystem activity was uncontrolled.

| Workflow operation | Median time |
| --- | ---: |
| Note: model open and view, 80x24 | 1.82 ms |
| Note: preview, scroll and return, 80x24 / 120x40 | 23.37 / 24.14 ms |
| Note: edit and save | 2.53 ms |
| Presentation: service load | 31.63 ms |
| Presentation: navigate and render three slides, 80x24 / 120x40 | 4.20 / 3.40 ms |
| Presentation: navigate five mixed-content slides, 80x24 | 23.36 ms |
| Presentation: open source editor / edit and save / service save, with media | 0.488 / 35.63 / 31.07 ms |
| Presentation: service save, without media | 12.14 ms |
| Spreadsheet: model open, 80x24 | 30.35 ms |
| Spreadsheet: scroll, 80x24 / 120x40 | 1.33 / 1.76 ms |
| Spreadsheet: switch sheets and return, 80x24 / 120x40 | 7.49 / 8.34 ms |
| Spreadsheet: service edit, recalculate and save / cycle rejection | 50.27 / 15.67 ms |
| Media: in-memory document reader / render two presentation slides, 80x24 | 18.58 / 4.51 ms |
| Novel: in-memory reader, 80x24 / 120x40 | 2.544 / 2.634 s |
| Novel: scroll, view and return, 80x24 / 120x40 | 0.859 / 1.697 ms |
| Novel: navigate and render three outline positions, 120x40 | 5.11 ms |
| Novel: excerpt edit and save | 12.48 ms |

Full-novel model open-to-reader samples, including repository load, had a
median of 3.711 seconds and allocated about 619.5 MB per operation. A single
600-cell spreadsheet paste and recalculation took 25.24 ms and allocated
17.8 MB. Allocation totals include cumulative allocations, not live memory.

The full novel is within the raised editor limits (4 MiB / 100,000 lines);
its editable excerpt uses the first 4,500 lines of the document body. The in-memory reader
case excludes file loading; the scrolling
case starts with the reader already constructed. Spreadsheet edit/save above
uses the service, not a simulated grid edit. None of the model benchmarks
include terminal I/O.

The presentation source edit/save allocated a median 37.8 MB/op; the service
save allocated 33.6 MB/op with media and 3.24 MB/op without media. Recovery
draft allocations are listed in the component table above. These totals count
cumulative allocations, not peak live memory. The recovery-draft benchmark
warms the cached baseline encoding first, so it measures repeated autosaves:
the baseline presentation is encoded once per editing session and reused
verbatim, and an unchanged workbook is omitted from the draft. The first
autosave still encodes the baseline once.

The presentation measurements were repeated after adding lists and media.
Latest source edit/save samples include a presentation with 25 PNGs and 25
charts, or a copy with embedded media removed. The no-media service benchmark
retains the same 251-slide source. Recovery-draft measurements include JSON
encoding and repository persistence. Novel measurements were repeated after
adding headings; their benchmark and load samples ran concurrently with other
tests. Other workflow numbers are from the earlier run. The updated
presentation samples also ran on the shared machine, concurrently with another
test.

```sh
PARCHMENT_BENCH_MEDIA=1 GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^(BenchmarkNovelDocumentScreen|BenchmarkGuideNoteWorkflow|BenchmarkLargeSpreadsheet|BenchmarkHistoryPresentation|BenchmarkEmbeddedMedia)$' -benchmem -benchtime=1x -count=3
PARCHMENT_BENCH_MEDIA=1 GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkHistoryPresentation/(Encode|Decode|Save|EditSave|RecoveryDraft)' -benchmem -benchtime=1x -count=3
go test ./internal/spreadsheet -run '^$' -bench '^BenchmarkMortgageBudget/PasteAndRecalculate$' -benchmem -benchtime=1x -count=1
```

## Process memory

Linux `/usr/bin/time -v` reports maximum resident set for the entire fresh
test process, including fixture generation, Go runtime and setup, not just
the timed operation. These single samples are not memory targets.

| Scenario | Peak RSS (KiB) |
| --- | ---: |
| Novel in-memory reader, 80x24 (earlier, without headings) | 171,128 |
| Guide note preview, 80x24 | 31,288 |
| Spreadsheet open, 80x24 | 32,396 |
| History presentation edit/save (earlier, shorter slides) | 25,420 |
| Media document reader, 80x24 | 156,236 |
| Media presentation, 80x24 | 144,576 |

Build a standalone test binary, then run each selector in a separate process
from the package directory (the guide fixture reads the checkout relative to
that directory). Use absolute paths:

```sh
go test -c -o /absolute/path/tui-benchmark.test ./internal/tui
cd internal/tui
PARCHMENT_BENCH_MEDIA=1 GOMEMLIMIT=512MiB /usr/bin/time -v /absolute/path/tui-benchmark.test -test.run '^$' -test.bench '^BenchmarkNovelDocumentScreen/Reader80x24$' -test.benchmem -test.benchtime=1x -test.count=1
```

Substitute `^BenchmarkGuideNoteWorkflow/Preview/80x24$`,
`^BenchmarkLargeSpreadsheet/Open80x24$`,
`^BenchmarkHistoryPresentation/EditSave$`,
`^BenchmarkEmbeddedMedia/DocumentReader80x24$`, or
`^BenchmarkEmbeddedMedia/PresentationSlide80x24$` for the selector to measure
the other scenarios.

## Media memory and rendering costs (TASK-31)

`BenchmarkMediaPaging` pages through every image in an eight-image
512x512 document reader and every slide in a matching deck, once per
iteration, with fixture generation outside the timed section. Protocol is
forced through the environment (`TERM=dumb`, `KITTY_WINDOW_ID`,
`TERM_PROGRAM=iTerm.app`, `TERM=xterm-sixel`), so the Kitty, iTerm2, and
Sixel paths are exercised in-process rather than on a physical terminal.
`BenchmarkImageDecodeAndRender` isolates decode plus protocol encoding.
Medians of three single-iteration runs, `GOMEMLIMIT=512MiB`, same machine
as above; allocations are cumulative, not live memory.

| Paging all images, 80x24 | Median time | Allocated/op |
| --- | ---: | ---: |
| Document, half-block | 27.4 ms | 12.7 MB |
| Document, Kitty | 53.1 ms | 45.0 MB |
| Document, iTerm2 | 57.2 ms | 42.0 MB |
| Document, Sixel | 100.0 ms | 35.9 MB |
| Presentation, half-block | 19.6 ms | 10.5 MB |
| Presentation, Kitty | 272.5 ms | 128.1 MB |
| Presentation, iTerm2 | 253.7 ms | 74.6 MB |
| Presentation, Sixel | 108.4 ms | 35.8 MB |

At 120x40 the document costs rise (half-block 34.4 ms, Kitty 85.2 ms,
iTerm2 87.0 ms, Sixel 165.0 ms) while presentation costs are flat
(half-block 20.4 ms, Kitty 273.3 ms, iTerm2 260.3 ms, Sixel 107.1 ms):
presentation graphics cost is dominated by per-slide full-resolution
PNG encoding, not by terminal size.

| Decode + render one image, 80x24 | Median time | Allocated/op |
| --- | ---: | ---: |
| Noise 512x512, half-block | 4.21 ms | 1.72 MB |
| Noise 512x512, Kitty | 33.4 ms | 13.7 MB |
| Noise 512x512, iTerm2 | 32.9 ms | 9.65 MB |
| Noise 512x512, Sixel | 47.1 ms | 12.7 MB |
| Noise 1560x1560 (7.3 MB encoded), half-block | 20.5 ms | 10.4 MB |
| Noise 1560x1560, Kitty | 281 ms | 117 MB |
| Noise 1560x1560, iTerm2 | 275 ms | 71.5 MB |
| Noise 1560x1560, Sixel | 67.5 ms | 21.4 MB |
| Solid 4096x4096 (0.36 MB encoded), half-block | 72.6 ms | 67.8 MB |
| Solid 4096x4096, Kitty | 208 ms | 73.3 MB |
| Solid 4096x4096, iTerm2 | 207 ms | 72.1 MB |
| Solid 4096x4096, Sixel | 71.9 ms | 68.5 MB |

Fresh-process peak RSS for one paging pass at 80x24 (single samples,
fixture generation included, so the ~40 MiB floor is setup, not paging):

| Scenario | Peak RSS (KiB) |
| --- | ---: |
| Document, half-block / Kitty / iTerm2 / Sixel | 43,680 / 45,568 / 45,564 / 44,352 |
| Presentation, half-block / Kitty / iTerm2 / Sixel | 39,516 / 59,200 / 49,608 / 42,744 |

Retained memory is isolated by `TestMediaPagingRetainedMemory`, which
pages through eight 256x256 images, forces GC, and samples heap before
and after: document paging retains about +0.6 MiB heap (524,288 bytes of
bounded scaled pixels); presentation paging retains +0.1 MiB (half-block),
+2.6 MiB (Kitty), +2.6 MiB (iTerm2), +1.4 MiB (Sixel) of heap above the
document baseline, dominated by the bounded render cache (8 entries /
40 KB half-block, 2.6 MB Kitty, 2.6 MB iTerm2, 1.4 MB Sixel).
A second paging pass does not grow the cache. Paging 80 distinct images
evicts down to the 64-entry presentation cache bound
(`TestPresentationImageRenderCacheEvictsBeyondEntryBound`).

Post-paging resident memory in fresh processes is measured by
`TestMediaPagingPostPagingRSS`, which re-executes the test binary per
protocol/model, pages eight 256x256 images at 80x24, forces GC, and reads
VmRSS from `/proc/self/status` (single samples, same machine):

| Scenario | Post-paging RSS (KiB) |
| --- | ---: |
| Document, half-block / Kitty / iTerm2 / Sixel | 27,992 / 27,964 / 28,800 / 28,000 |
| Presentation, half-block / Kitty / iTerm2 / Sixel | 25,668 / 27,872 / 27,412 / 28,936 |

`TestMediaPagingNearArtifactLimit` pages a 28-image 512x512 workload whose
serialized document and deck both exceed 24 MiB (under the 32 MiB
per-artifact limit), confirming paging and cache bounds at near-limit
encoded sizes.

Findings:

- Both retained caches are bounded and enforced: the document reader
  caps scaled image bytes at 64 MiB / 4,096 images, and the presentation
  render cache at 64 entries / 64 MiB (TASK-17). No unbounded retention
  was found, and no cache change was made here.
- The presentation graphics path encodes the full-resolution decoded
  image on each cache miss, then retains both that base64 output and a
  scaled pixel copy; the document path scales first and encodes the
  small result. Scaling before encoding in the presentation path is the
  largest available win (Kitty paging would approach the document cost),
  but it trades terminal sharpness for speed and is left as a follow-up
  decision.
- iTerm2 encodes a PNG and then discards it when the sequence exceeds
  1 MiB, paying the full encode cost for a half-block fallback; a cheap
  pre-encode size estimate would avoid most of that waste.
- Near the limits, decode is safe: `DecodeConfig` rejects dimensions
  over 16,777,216 pixels before allocating pixels, and the 10 MiB
  per-image encoded cap keeps incompressible decode cost proportional.
  A compressible 4096x4096 image still decodes to 64 MiB of RGBA, so
  decode cost tracks pixel count, not encoded size.
- Per-view re-encoding from retained scaled pixels (documents and
  presentations) is bounded by the scaled geometry and was not a
  dominant cost at these sizes.

```sh
PARCHMENT_BENCH_MEDIA=1 GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkMediaPaging$' -benchmem -benchtime=1x -count=3
go test ./internal/tui/termimg -run '^$' -bench '^BenchmarkImageDecodeAndRender$' -benchmem -benchtime=1x -count=3
go test ./internal/tui -run '^(TestMediaPagingRetainedMemory|TestPresentationImageRenderCacheEvictsBeyondEntryBound)$' -count=1 -v
go test -c -o /absolute/path/tui-benchmark.test ./internal/tui
PARCHMENT_BENCH_MEDIA=1 GOMEMLIMIT=512MiB /usr/bin/time -v /absolute/path/tui-benchmark.test -test.run '^$' -test.bench '^BenchmarkMediaPaging/Presentation/kitty/80x24$' -test.benchmem -test.benchtime=1x -test.count=1
```

## Manual terminal check

From the repository root, export standalone files into an existing,
user-chosen directory with none of the four fixture names already present:

```sh
PARCHMENT_BENCH_EXPORT_DIR=/absolute/existing/path go test ./internal/tui -run '^TestExportPerformanceFixtures$' -count=1 -v
```

The repository artifacts can also be opened directly at
`internal/tui/testdata/war-and-peace.md`,
`internal/tui/testdata/mortgage-budget.md`, and
`internal/tui/testdata/us-history.md`;
use copies when testing edits.

At 80x24 and 120x40, open each file with `parchment /absolute/path/file`.
Record terminal and protocol, machine conditions, elapsed open/save times and
visible delays or failures; these checks have not been timed in the baseline.
Use disposable exported copies for edits.

1. In `guide-note.md`, type at several positions, use `Ctrl+F`, `F5` preview,
   scroll and `Ctrl+S`; reopen to check the saved text.
2. In `novel-document.md`, scroll and navigate sections in the reader, then
   press `e` and confirm the clean oversized-editor error and unchanged file.
3. In `mortgage-budget.md`, scroll, switch sheets with `Tab` / `Shift+Tab`,
   edit an input with `Enter`, and save with `Ctrl+S`; reopen and check results.
4. In `us-history.md`, use arrows, `Home` and `End` to navigate the deck.
   Check slide 15 for bullets and an illustration, and slide 30 for bullets
   and a chart. Press `e` to edit source, save with `Ctrl+S`, then reopen
   to check that the embedded media remains intact.

## Reader investigation: initial optimizations

The following comparisons are exploratory medians of three single-iteration
runs on Linux amd64, Go 1.27.1, Intel Core i7-1265U, with
`GOMEMLIMIT=512MiB`. The machine and warm file cache were not controlled.
The before build used the staged source before the reader changes; the after
build includes reader-only outline indexing, deferred editor initialization,
visible-only find highlighting, and cancellable background search for large
documents. Allocation figures are cumulative, not peak memory. The model
cases use an empty theme except where noted.

| Novel operation | Before | After | Before / after allocated |
| --- | ---: | ---: | ---: |
| Model open, 80x24 | 3.445 s | 3.235 s | 619.6 / 543.6 MB |
| In-memory reader, 80x24 | 2.573 s | 2.414 s | 569.9 / 493.7 MB |
| Reader outline, without print pagination | 449 ms | 337 ms | 88.8 / 53.6 MB |
| Rendered-text search to completion, 80x24 | 413 ms | 75 ms | 174.2 / 13.0 MB |
| Large search dispatch and view, 80x24 | synchronous | 1.42 ms | n/a / 0.18 MB |
| Resize 80x24 to 120x40 and back | 4.811 s | 4.680 s | 1,037 / 959 MB |

The same comparison for a small synthetic document with headings, links,
code and a table gave 2.006 / 1.827 ms at 60x24, 2.215 / 2.320 ms at
80x24, and 3.450 / 3.212 ms at 120x40 (before / after). An eight-image
document using ANSI fallback gave 34.250 / 42.858 ms, 35.028 / 36.299 ms,
and 41.232 / 38.178 ms respectively. These short samples are noisy; they
do not establish a small-document or media performance improvement.

After those comparisons, navigation-marker lookup was changed from repeated
outline scans to indexed queues. Three further single-iteration novel
`ReaderRender` samples had medians of 2.277 s before and 2.128 s after,
with approximately 492 MB allocated in both cases. This uncontrolled
comparison does not establish a reliable speedup or a memory reduction.
Later small-document samples had medians of 0.900, 1.009 and 1.532 ms at
60x24, 80x24 and 120x40; image-heavy samples had medians of 16.945, 17.653
and 19.026 ms. The large shift from earlier samples illustrates the
uncontrolled variability and should not be attributed to a specific change.

These are not equivalent to terminal latency. A single after-run of the
in-memory reader with a dark theme and TrueColor allocated about 1,148 MB
and took 6.535 s; a CPU profile was dominated by Glamour's renderer and
its wrapping, padding and ANSI writers.

In a separate Linux pseudo-terminal check at 80x24 with a temporary home,
`TERM=xterm-256color`, and no terminal capability replies, three baseline
samples detected the first visible `Gutenberg` text at 15.035, 16.336 and
15.160 seconds, with sampled peak RSS of 485,264, 485,444 and 484,936 KiB.
Three after samples took 14.934, 15.136 and 15.102 seconds, with sampled
peak RSS of 398,140, 340,512 and 396,860 KiB. Each process accepted `q` and
exited successfully after the text appeared. These samples include terminal
startup and process memory, not just rendering; the harness does not measure
input latency, physical terminals, cold disk, or graphical protocols. Machine
activity was uncontrolled.

After the marker-lookup change, three further pseudo-terminal runs took
14.720, 14.766 and 14.746 seconds, with sampled peak RSS of 396,980,
386,660 and 396,396 KiB. Each accepted `q` after content appeared.

With background rendering, a conservative initial-block preview, and
nonblocking terminal-background detection, the same harness reported first
content at 0.301, 0.223 and 0.330 seconds. It immediately quit after that
content, so its 43–47 MiB sampled peaks do **not** measure memory through
completion and are not comparable with the earlier completed-render peaks.
The in-memory model first frame had a 1.34 ms median over three samples,
excluding file loading; the corresponding open-to-completed-render median
was 3.229 s and allocated 542 MB. The preview now includes up to 16 safe
initial blocks (at most 8 KiB); unsupported first blocks show a pending
indicator instead of an unverified preview.
After consolidating Document views into Edit and Preview tabs (TASK-6),
three `ModelReaderFirstFrame` samples on the same in-memory path were
0.72, 0.68 and 0.63 ms (median 0.68 ms), and `OpenReader80x24` took
17.3, 16.7 and 16.5 ms. The war-and-peace fixture still opens in Preview
with a notice instead of failing, and the 843 KB us-history text opens in
Edit; these uncontrolled samples show no first-frame regression from the
tab consolidation.
A separate single pseudo-terminal run sent `G` as soon as the first content
appeared: the end became visible at 3.211 seconds and sampled peak RSS was
397,576 KiB. This confirms that queued End navigation completed, not that
the whole render or its memory use is bounded.
After adding cancellation checkpoints, three first-content samples were
0.644, 0.653 and 0.554 seconds; a separate queued-End sample reached the end
at 8.236 seconds with 398,132 KiB sampled peak RSS. These runs show
substantial machine variability.

```sh
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelReaderPipeline/(Outline|ReaderOutline)$' -benchmem -benchtime=1x -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelReaderPipeline/(StripPrivateBlocks|ReaderOutline)$' -benchmem -benchtime=100ms -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelReaderPipeline/ReaderRender$' -benchmem -benchtime=1x -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelReaderPipeline/(ReaderRender|ReaderRenderCancellable)$' -benchmem -benchtime=1x -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelReaderPipeline/EmbeddedExpansion$' -benchmem -benchtime=100ms -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelNavigationMarkers$' -benchmem -benchtime=100ms -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelDocumentScreen/(OpenReader80x24|Reader80x24|ReaderSearch80x24|ReaderSearchDispatch80x24|ReaderResize80x24To120x40)$' -benchmem -benchtime=1x -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelDocumentScreen/(OpenReader80x24|ModelReaderFirstFrame)$' -benchmem -benchtime=1x -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelDocumentScreen/ReaderDark80x24$' -benchmem -benchtime=1x -count=1
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkSmallDocumentReader$' -benchmem -benchtime=100ms -count=3
PARCHMENT_BENCH_MEDIA=1 GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkEmbeddedMedia/DocumentReader' -benchmem -benchtime=1x -count=3
go build -o /absolute/path/parchment-benchmark ./cmd/parchment
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment-benchmark internal/tui/testdata/war-and-peace.md
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment-benchmark internal/tui/testdata/war-and-peace.md --end
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkReaderSectionLookup$' -benchmem -benchtime=100ms -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelDocumentScreen/ScrolledReaderEditorRefusal' -benchmem -benchtime=1x -count=3
```

The reader has since added safe provisional content and progressive rendering
in batches while the full document render continues in the background. Input
is queued with a bound; scrolling and section navigation can proceed as batches
arrive, while End and whole-document search wait for completion. On successful
width reflow, the prior reader position is restored, though the full document
is rendered again. After loading, eligible documents use a checkpoint-backed
source to reconstruct distant rendered windows and perform rendered-text
search asynchronously; the search index is optional and bounded, with a
background scan fallback. Ineligible documents retain the full render.

Private-block stripping checks cancellation during its scan,
embedded-reference expansion checks between references, and Glamour's tree
walk checks between registered nodes. Individual chart or node renders and
the whole-document fallback layout remain non-interruptible. Parsing,
expanded block buffers, spreadsheet evaluation state, and temporary image
decoding are not yet fully bounded or cancellable.
Large-document search retains at most 1,048,576 matches and reports an error
instead of presenting a partial count when that limit is exceeded.
After bounding the search results and storing only rows for reader navigation,
three novel-search samples had a 34.5 ms median and allocated 12.9 MB;
dispatch-and-view had a 0.48 ms median. Conditions remain uncontrolled.
Separately, allocating 382 navigation markers against the novel took a
70.3 ms median with repeated whole-source collision checks and 4.08 ms with
a single source scan and indexed checks (three samples, 100 ms benchmark
time). This isolates marker lookup; it is not an end-to-end rendering result.
Reusing the reference-collection AST when the full Markdown source needs no
rewriting reduced median `ReaderRender` allocations in another three-sample
comparison from about 491.7 MB to 464.6 MB; median time was 2.341 / 2.220 s.
This remains a full-document render and timings are uncontrolled.
With node-level cancellation enabled, three render samples took 1.971, 1.974
and 2.006 s, versus 1.995, 2.019 and 2.010 s without it; both allocated about
465 MB. These uncontrolled samples do not establish a performance target.
Skipping reference expansion when the novel contains no embedded references
reduced the isolated expansion median from 8.54 ms and 4.36 MB allocated to
2.73 ms and zero allocations (three uncontrolled samples).
When no reserved-block prefix exists, private-block stripping now returns the
original source. Its isolated median fell from 13.64 ms and 16.8 MB allocated
to 1.33 ms and zero allocations; the reader-outline median allocation fell
from 53.7 MB to 37.0 MB (three uncontrolled samples).
Streaming outline lines rather than retaining all split runs reduced the
outline median allocation further to 30.4 MB, with a 348 ms median. Subsequent
cancellable full-render samples allocated about 420 MB each and took 2.045,
2.324 and 2.181 s; timing remains variable and full rendering is still required.
Avoiding unnecessary inline conversion and regular-expression matches in the
outline pass reduced its median to 30.7 ms and 2.44 MB allocated. Subsequent
cancellable full-render samples took 1.678, 1.711 and 1.715 s and allocated
about 392 MB each. These comparisons are uncontrolled and do not measure peak
memory or establish targets.
Passing the reader's source directly to the formatter and skipping link
rewriting when no link opener is present reduced the next three full-render
samples to 363 MB allocated each, with a 1.632 s median.
A later pseudo-terminal End run showed first content at 0.267 s, End at
6.276 s, and sampled peak RSS of 403,056 KiB. Terminal styling and workload
conditions differ from the in-memory benchmark.
A later queued-End pseudo-terminal run showed first content at 0.215 s, End
at 6.611 s, and sampled peak RSS of 416,820 KiB.
After extending the initial preview to multiple safe blocks, a separate
queued-End run showed first content at 0.332 s, End at 6.799 s, and
397,484 KiB sampled peak RSS. The in-memory first-frame samples were 4.30,
1.38 and 1.45 ms, excluding file loading; these are not controlled comparisons.
A separate 80x10 pseudo-terminal check with 20 generated plain paragraphs
prepended to the novel observed a preview scroll 33 ms after the pending
indicator. This checks responsiveness, not completion or peak memory.
After splitting indexing from layout, a further run showed the novel outline
18 ms after the pending indicator and a preview scroll 16 ms after input.
An exploratory comparison of independently rendered chunks also differed
from whole-document Glamour output, including for adjacent paragraphs and
for reference definitions, lists and fences crossing a split. Arbitrary
chunk boundaries are therefore not a verified correctness-preserving design.
For the novel alone, an exploratory heading-split renderer matched the
ANSI-stripped, right-trimmed lines after special-casing book-heading spacing.
That check did not establish equivalence for styling, links, references,
media, or boundaries inside other Markdown constructs.
Glamour buffers the document node and derives heading and paragraph spacing
from previous siblings. An AST-block prototype retained those sibling
relationships and matched visible text in a small mixed-Markdown example,
but produced different trailing padding. It has not been validated for
reader navigation, media, styles, or bounded concurrent rendering.
An additional per-block AST experiment matched exact ANSI output for 1,331
three-block combinations without HTML, but differed around HTML blocks.
It did not establish general equivalence or provide a windowed reader.
A subsequent conservative AST-chunk prototype rendered at most 128
paragraphs or headings per batch, but still retained every output line. On a
synthetic 6,000-heading/paragraph document at width 48, three uncontrolled
single-iteration samples took 1.282–1.366 s and allocated 342 MB, versus
1.328–1.372 s and 359 MB for the whole renderer. Mixed Markdown sometimes
failed its framing check and required a full-render fallback after partial
work. This modest allocation difference does not establish a bounded or
generally equivalent design, so the prototype was not retained.

An index of rendered section rows replaces the outline's per-view linear
scan. In isolated three-sample benchmarks, lookup at 382 sections had a
448 ns linear median versus 12.8 ns indexed; at 100,000 synthetic sections
the medians were 134 µs versus 28.5 ns. Both allocate zero per lookup; the
index itself adds one entry per mapped section and is built during rendering.
These uncontrolled microbenchmarks do not represent total frame latency.
After the change, novel scroll-and-view samples at 80x24 were 0.628–0.704 ms,
and outline-navigation samples at 120x40 were 5.10–5.19 ms per benchmark
operation. Small-document and image-heavy opening samples remained variable;
they do not establish an end-to-end speedup.

Editor entry now checks whether a document fits the native editor before
mapping the reader position back to source. For the oversized novel and a
synthetic visible line, three single-iteration samples of the previous
mapping-first sequence took 44–47 ms and allocated 14.9 MB; refusal-first
samples took 3.3–5.0 µs and allocated 40 bytes. This measures the model
operation, not terminal input latency.

An experimental streaming document-root layout was then integrated through a
local Glamour v1.0.0 fork. It flushes completed lines between top-level
blocks without splitting the parsed Markdown. Input with terminal controls or
malformed UTF-8 falls back to the original renderer. Three subsequent
`ReaderRenderCancellable` samples took 0.727–0.755 s and allocated 336 MB;
these are uncontrolled and not directly comparable with the earlier runs.
A fresh 80x24 pseudo-terminal queued-End run showed first content at 0.307 s,
End at 2.957 s, and sampled peak RSS of 166,800 KiB. It still renders and
retains all lines, and a single large Markdown block is still buffered.

The streaming cursor can now identify conservative restart points when its
root buffer and margin ANSI state are clear. In the novel at width 80 with
the dark theme, 11,386 of 11,768 top-level blocks yielded checkpoints; the
largest internal gap was three blocks. Sampled 32-block restarts matched the
original output byte-for-byte. This does not establish parity for arbitrary
styles or media and is not yet used by the reader. Three uncontrolled
single-iteration cursor-only runs, with the parsed AST reused and output
discarded, took 1.822–1.841 s without tracking and 1.864–1.908 s with
tracking, allocating about 557 MB in either case:

```sh
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelStreamingCheckpoints$' -benchmem -benchtime=1x -count=3
go test ./internal/tui -run '^TestNovelStreamingCheckpoints$' -count=1 -v
```

Reader output is now limited to 256 MiB of rendered bytes, 2,097,152 lines,
and 4 MiB per line, with an error instead of displaying a partial preview on
failure. Retained scaled image data is limited to 64 MiB and 4,096 distinct
image/width combinations. Long-document streaming also refuses a Markdown
block spanning more than 4 MiB of source; non-streamable reader input is
limited to 1 MiB. Embedded chart text or generated chart images are limited
to 64 MiB. Embedded sheets and charts are limited to 4,096 references total,
and expanded embedded Markdown is limited to 256 MiB. Image reads and
spreadsheet evaluation check for cancellation. These
limits do not fully bound Goldmark parsing, a block's
expanded internal buffers, spreadsheet evaluation state, or temporary image
decoding.
Three subsequent uncontrolled novel
`ReaderRenderCancellable` samples took 0.750–0.787 s and allocated 307 MB.
Small-document samples at 60x24, 80x24 and 120x40 took 0.98–3.14 ms; the
image-heavy document samples took 15.2–19.2 ms. They ran on the shared machine
and are not directly comparable to isolated latency distributions.

The reader now renders an explicitly provisional preview of up to 500 source
lines (at most 32 KiB) while indexing, then publishes verified output after a
full viewport and in roughly 500-source-line batches. The preview uses image
and chart placeholders; link styling may remain pending in later batches.
The scrolling viewport retains at most 1,024 lines, or enough for two very
tall terminal screens plus margins, while the complete rendered output is
still retained separately. The same bounded viewport is used after a large
reader finishes loading. The preview can change when later references are
resolved. A pseudo-terminal test at 80x24 observed the novel's `Title:` in the
initial full preview after 0.211, 0.323 and 0.326 seconds on the same shared
machine while tests ran concurrently. This marker is a workload-specific
proxy, not a general full-frame measurement. The model tests additionally
check that the preview contains at least a viewport's worth of rendered lines
before the index is delivered.

Consecutive scroll input is compacted during loading, including input ahead of
the rendered batches; it advances as each batch becomes available. A repeat
check on the same shared machine observed the first-viewport proxy at 0.280,
0.267 and 0.282 seconds. A queued-End run reached first content at 0.247 s
and End at 3.413 s; full-render time is not the first-viewport target.

On the novel at 80x24, three single-iteration samples of feeding the completed
render to the viewport took 67–76 ms for all lines and 0.68–0.72 ms for a
1,024-line window. This isolates viewport setup; the full render remains in
memory. Fresh pseudo-terminal first-viewport proxy samples were 0.211, 0.316
and 0.301 seconds while another terminal check ran concurrently.

Images in a long streaming document are now decoded when their Markdown block
is reached, rather than before the first verified batch. Chart and sheet
references are still expanded before streaming. Tests compare mixed nested and
linked image output with the whole-document renderer and check cancellation
before a later image is prepared.

On the shared machine, with race tests running concurrently, three further
pseudo-terminal first-viewport proxy samples were 0.341, 0.315 and 0.312
seconds. A separate queued-End run reached first content at 0.319 seconds
and End at 3.367 seconds, with 157.6 MiB sampled peak RSS. The full-viewport
proxy is specific to this fixture, and quitting immediately after it does not
measure completed-render memory. Three image-heavy reader samples took
32.8–53.7 ms at 60x24, 37.4–50.2 ms at 80x24 and 38.7–46.8 ms at 120x40;
these uncontrolled samples are not a reliable comparison with earlier runs.

Section positions are published with verified batches, so an outline or
section-key jump can complete once its target is rendered. After that change,
three first-viewport proxy samples were 0.298, 0.342 and 0.306 seconds; a
separate queued-End run reached first content at 0.310 seconds and End at
3.493 seconds, with 155.7 MiB sampled peak RSS. These shared-machine samples
were taken while other tests ran and do not establish a performance target.
Three further single-iteration model samples, while race tests were running,
measured a full 80x24 → 120x40 → 80x24 resize at 2.03–2.23 seconds and
about 600 MB of cumulative allocations; that benchmark renders synchronously
and is not an interactive latency measurement. Search completion took
34–46 ms and asynchronous search dispatch plus view took 0.47–0.57 ms.
Three outline jumps plus views took 2.7–3.2 ms with the completed render.

For a synthetic 1.1 MB document with an unsafe terminal control, a
conservative preflight now rejects certain oversized non-streamable sources
before parsing. Three isolated parse-then-refuse samples took 27–31 ms and
allocated 19.4 MB; the preflight path took 1.8–2.1 ms and allocated 78 KB.
Sources that may be changed by HTML or embedded references still use the later
check, so this does not bound or cancel parsing in general. The preflight now
also checks link rewriting and CRLF normalization when it is safe to do so.

```sh
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkReaderUnsafeFallback$' -benchmem -benchtime=1x -count=3
go test ./internal/tui -run '^$' -bench '^BenchmarkNovelReaderViewport$' -benchmem -benchtime=1x -count=3
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/war-and-peace.md --full
```

After loading, eligible long documents, including embedded images and charts,
retain a checkpoint index and one rendered window. Distant windows
and rendered-text searches are reconstructed asynchronously; the index has
4,096 entries and an 8 MiB shallow accounting limit, with a 16 MiB source and
500,000 AST-visit eligibility cap. A cached link index is limited to 8 MiB;
documents exceeding it fall back to retaining the full render. The media-slot
index has an estimated 8 MiB limit. A sparse row index remains
proportional to the number of rendered lines. The full render is still retained
during loading,
and ineligible documents retain it afterward. Parsing and reflow still process
the complete document; the AST and temporary rendering allocations are not
bounded by the shallow checkpoint limit.

On the shared machine, after checkpoint integration, three 80x24 PTY
first-viewport proxy samples were 0.306, 0.313 and 0.317 seconds. A separate
queued-End/Home round trip reached first content at 0.333 seconds, End at
3.215 seconds and Home at 3.249 seconds, with 163 MiB sampled peak RSS.
These fixture-specific observations are not full-frame or physical-terminal
measurements, and do not establish targets. Single-iteration synchronous model
benchmarks measured novel rendering at 0.87–1.00 seconds across 60x24,
80x24 and 120x40; a two-way resize took 1.85 seconds. These measure full work,
not the time to the first useful screen. Single-iteration image-heavy document
samples were 25.6–39.1 ms across those sizes; the two-slide presentation
sample was 7.3 ms. These ran with other tests on the shared machine.
After media replay and experimental source-position indexing were added, three first-viewport
proxy samples were 0.226, 0.340 and 0.323 seconds. A queued-End/Home run
reached first content at 0.244 seconds, End at 3.560 seconds and Home at
3.594 seconds, with 167 MiB sampled peak RSS; race tests ran concurrently.
After the expanded-content and fallback safeguards, three further
first-viewport proxy samples were 0.371, 0.362 and 0.340 seconds.
Using `pyte` 0.8.2 to reconstruct the actual 80x24 terminal screen, three
samples reached a frame with both the Gutenberg opening and the title visible,
and at least 14 nonblank reader rows, in 0.325, 0.315 and 0.316 seconds.
This is still specific to the saved novel, and includes terminal-emulation
overhead; it is not a physical-terminal measurement.
After deferring the experimental position mapping, three equivalent samples
were 0.352, 0.321 and 0.357 seconds.
After raising the rendered-output limit to 256 MiB, a temporary 16 MiB
document made from five full copies of the saved novel body plus 303,217 bytes
of a sixth reached a terminal-emulated first screen in 0.533, 0.464 and
0.495 seconds at 80x24. A separate PTY run finished rendering and navigated
End/Home, with 690 MiB sampled peak process RSS under `GOMEMLIMIT=1GiB`.
These shared-machine observations are not physical-terminal measurements;
the first-screen harness used `GOMEMLIMIT=512MiB`.
Three single-iteration checkpoint reconstructions of 1,024 rows took
30–40 ms in the middle and 19–21 ms near the end. Before search indexing,
whole-document rendered search took 1.37–1.44 seconds and allocated about
314 MB cumulatively. A bounded 16 MiB plain-text search index reduced three
subsequent samples to 18–30 ms and about 240 KB allocated per search.
Documents whose indexes exceed that limit fall back to asynchronous rerendered
search. These are shared-machine samples, not peak memory or interactive latency.
After deferring position mapping, three further indexed-search samples were
13–15 ms.
After reusing the streamed preview's row index at completion, three PTY
first-viewport proxy samples were 0.320, 0.326 and 0.344 seconds; a separate
End/Home round trip reached first content at 0.300 seconds, End at 3.483
seconds and Home at 3.517 seconds, with 174 MiB sampled peak RSS. The proxy
does not validate the terminal-emulated screen, and these shared-machine
samples do not isolate the row-index optimization.
For the novel body with one added internal link, three link-rewrite benchmark
samples using the previous line-slice approach took 3.4–3.8 ms and allocated
about 5.4 MB per operation; line-by-line rewriting took 2.2–2.6 ms and
allocated about 3.3 MB. These are cumulative allocations, not peak memory,
and the benchmarks ran on the shared machine alongside focused tests.
After that change, terminal-emulated first-screen samples were 0.397, 0.433
and 0.349 seconds. A separate End/Home round trip reached first content at
0.349 seconds, End at 7.598 seconds and Home at 7.665 seconds, with 171 MiB
sampled peak RSS. These uncontrolled measurements are fixture-specific and
do not establish a change in full-render performance.
Single-iteration model checks after the link change measured 2.5–4.4 ms for
the small document, 35.9–44.1 ms for the image-heavy document, and 1.66–1.97
seconds for synchronous full novel rendering at 60x24, 80x24 and 120x40.
The novel figures are full-render timings, not first-screen latency, and are
not controlled comparisons against the earlier shared-machine samples.
For the novel with one added internal link and no reference definitions,
skipping a redundant Markdown parse reduced three single-iteration full-render
samples from 1.90–2.11 seconds and about 364 MB cumulative allocations to
1.82–1.84 seconds and about 337 MB. These are shared-machine full-render
samples, not first-screen timings or peak memory.
With an internal link added near the end of the novel's body, three PTY
first-viewport proxy samples were 0.325, 0.375 and 0.339 seconds. A separate
End/Home round trip succeeded. The proxy checks terminal output markers,
not the reconstructed screen, and uses a temporary copy of the saved fixture.

```sh
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/war-and-peace.md --roundtrip
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/war-and-peace.md --screen
go test internal/tui/testdata/reader-open-pty.go internal/tui/testdata/reader-open-pty_test.go
go test ./internal/tui -run '^$' -bench '^BenchmarkNovelDocumentScreen/(Reader(60x24|80x24|120x40)|ReaderSearch80x24|ReaderResize80x24To120x40)$' -benchmem -benchtime=1x -count=1
PARCHMENT_BENCH_MEDIA=1 go test ./internal/tui -run '^$' -bench '^BenchmarkEmbeddedMedia' -benchmem -benchtime=1x -count=1
go test ./internal/tui -run '^$' -bench '^BenchmarkNovelCheckpointWindows$' -benchmem -benchtime=1x -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelReaderPipeline/LinkRewrite(Split|Streaming)$' -benchmem -benchtime=100ms -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelReaderPipeline/ReaderRenderInlineLink$' -benchmem -benchtime=1x -count=3
```

The Linux PTY harness uses the repository's existing Go dependencies.
Its `--screen` mode reconstructs the screen using a small terminal emulator;
earlier screen measurements above used `pyte`.

## TASK-26 loading-cost investigation

This spike decomposes loading instead of assuming a bottleneck. Medians of
three single-iteration runs on Linux amd64, Go 1.27.1, Intel Core i7-1265U,
`GOMEMLIMIT=512MiB`, warm file cache, machine activity uncontrolled. Stage
benchmarks are `BenchmarkLongDocumentLoadingStages` and
`BenchmarkSmallDocumentStages` in `internal/tui/loading_bench_test.go`;
`FullRender` includes private-block stripping and outline indexing, while
`FormatterLayout` excludes them plus link styling and search-index
construction. Allocation figures are cumulative, not peak memory.

| Novel stage | Median time | Allocated/op |
| --- | ---: | ---: |
| Raw file read (3,295,282 bytes) | 0.43 ms | 3.30 MB |
| Repository load (decode) | 10.0 ms | 17.1 MB |
| Private-block stripping | 0.94 ms | 0 B |
| Reader outline indexing (382 sections) | 21.2 ms | 2.49 MB |
| Formatter/layout/render, width 60 / 80 / 120 | 1.00 / 0.82 / 0.93 s | 348 / 330 / 352 MB |
| Full render, width 60 / 80 / 120 | 1.21 / 0.98 / 1.13 s | 320 / 297 / 325 MB |
| Pre-cancelled render | 71 µs | 69.6 KB |
| Model first frame, 60x24 / 80x24 / 120x40 | 0.64 / 0.60 / 1.78 ms | 457 / 474 / 529 KB |
| Model open to first frame, 80x24 | 15.5 ms | 24.4 MB |

The formatter/layout stage dominates: roughly 85–90% of a full render.
File I/O, decoding and outline indexing together are under 2% of it, and
the residual between `FullRender` and `FormatterLayout` (link styling and
search-index construction) is about 0.15–0.20 s. Width effects are noisy
and non-monotonic in these samples, so no width target is implied.
Synchronous `startReading` (the non-background path) took 1.07 s / 316 MB
at 60x24, 1.02 s / 307 MB at 80x24 and 1.09 s / 293 MB at 120x40.
On a completed render, scroll (PageDown + PageUp + two views) took
0.39 / 0.47 / 0.88 ms at those sizes; outline navigation (three jumps plus
views) took 2.67 ms at 120x40; a two-way 80x24 ↔ 120x40 resize took
1.97 s and 600 MB because it re-renders synchronously twice. Search
completion took 37.8 ms and 12.9 MB, while dispatch plus view took
0.48 ms; checkpoint search took 16.8 ms and 240 KB, and 1,024-row
checkpoint windows took 34.9 ms (middle) and 17.7 ms (end).

The small synthetic document (headings, a reference and an internal link,
a table, 12 paragraphs) at 60x24 / 80x24 / 120x40: open plus view
1.10 / 1.12 / 1.76 ms and 556 / 567 / 665 KB; search plus view
0.23 / 0.33 / 0.75 ms; resize (two reflows) 2.32 / 2.27 / 2.94 ms and
0.83 / 0.87 / 0.98 MB; navigation plus view 0.21 / 0.33 / 0.74 ms.
Search and navigation include `view()` and therefore mostly measure
rendering the visible pane, not the lookup itself.

PTY first-screen samples at 80x24 were 0.299, 0.321 and 0.325 s with
sampled peaks of 45.8–50.4 MiB, but the harness quits immediately after
the first screen, so those peaks do not cover completion. A queued
End/Home round trip took first content 0.314 s, End 4.263 s, Home 4.297 s,
with a sampled peak of 175,448 KiB. Single-process `/usr/bin/time -v`
runs gave FullRender80 user 1.03 s, system 0.06 s, maximum RSS 97,800 KiB,
and synchronous Reader80x24 user 1.26 s, system 0.05 s, maximum RSS
100,312 KiB (fixture loading included).

```sh
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkLongDocumentLoadingStages$' -benchmem -benchtime=1x -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkSmallDocumentStages$' -benchmem -benchtime=100ms -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench 'BenchmarkNovelDocumentScreen/(Reader(60x24|80x24|120x40)|ReaderScroll|ReaderSearch80x24|ReaderResize80x24To120x40|OutlineNavigation120x40)' -benchmem -benchtime=1x -count=3
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkNovelCheckpointWindows$' -benchmem -benchtime=1x -count=3
go build -o /absolute/path/parchment ./cmd/parchment
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/war-and-peace.md --screen
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/war-and-peace.md --roundtrip
```

### Findings and evaluation (no design chosen)

- **The complete render is still built during loading**, and the
  checkpoint source is derived from it. After loading, eligible documents
  keep only a bounded checkpoint index and one rendered window; ineligible
  documents retain the full render. Any design that avoids retaining the
  full render must reproduce checkpoint-restart equivalence, which is
  currently verified only for the streaming cursor's conservative restart
  points (11,386 of 11,768 novel blocks at width 80), not for arbitrary
  splits: earlier independent-chunk rendering differed for adjacent
  paragraphs and for reference definitions, lists and fences crossing a
  split.
- **Synchronous-screen search does not use the checkpoint search index.**
  `readerCache` is populated only on asynchronous render completion, so a
  synchronously rendered reader falls back to scanning all rendered lines
  (37.8 ms, 12.9 MB) instead of the indexed path (16.8 ms, 240 KB). This
  is the cheapest measured gap: consult the existing index when the
  synchronous path has built one, without changing search semantics.
- **Incremental/on-demand parsing** would need to handle reference
  definitions that appear after their uses, link rewriting, and
  previous-sibling spacing derived by Glamour. The AST-block prototype
  matched visible text in small examples but not trailing padding, and a
  128-paragraph batch prototype retained every line and sometimes needed
  a full-render fallback. Heading- or block-boundary splitting is the only
  candidate with measured parity, and only for the novel's visible text.
  Incremental parsing is therefore a research task, not an implementation
  step, and must be gated on byte-for-byte window equivalence tests over
  lists, fences, references, media and HTML blocks.
- **Bounded caching/prefetch** is already partly in place (4,096
  checkpoints with an 8 MiB shallow limit, 16 MiB search index, 8 MiB link
  index, 1,024-line viewport window). Prefetching neighbouring windows
  after a jump could hide the 18–35 ms reconstruction cost, but it spends
  memory and CPU before the user moves; the measurements do not show
  whether distant jumps are frequent enough to justify it. A cache keyed
  by (width, checkpoint) with an explicit byte budget is the only form
  consistent with the current bounds; unbounded prefetch is rejected.
- **Cancellation** is present at pre-flight, between blocks and between
  checkpoint steps, and a pre-cancelled render returns in 71 µs. It is
  not present inside a single Goldmark parse, a large block's layout,
  chart/sheet expansion, or image decoding. Extending cancellation there
  requires abort-safe partial state (no published partial lines, no
  stale search index) and tests that cancel at each stage; the current
  checkpoint tests cover only the streaming boundaries.
- **Targets are not chosen.** The numbers above are a baseline for a
  follow-up design, not responsiveness targets. A future task should
  first decide whether to (a) consult the checkpoint index on the
  synchronous search path, (b) bound the retained full render during
  loading, or (c) pursue incremental parsing, and should re-run this
  section's benchmarks before and after.

### Preservation and boundary verification

The new `TestReaderCheckpointWindowsCrossMarkdownBoundaries` renders a
document with a 60-item list, a 40-line fence, a reference definition
only at the end, and a 264 KiB padding body, then compares every
16-row window start (32 rows) against the completed render at widths 20
and 80, plus search for terms inside the list and fence. It passes, and
asserts the source is unchanged. Existing checkpoint, link, media,
anchor, outline, cancellation and external-edit tests also pass
(`go test ./internal/tui -run 'TestReaderCheckpoint|TestNovelCheckpoint|TestNovelStreaming|TestDocumentReaderCheckpoint|TestReaderStreamingCheckpoint'`,
`go test ./internal/document ./internal/filerepo ./internal/artifactfile`).
`BenchmarkNovelDocumentScreen/ReaderSearch80x24` failed on the previous
commit because it fed a `tea.BatchMsg` result straight to `update`
instead of unwrapping it with `firstCmdMsg`; the benchmark harness was
fixed and now measures search completion (37.8 ms median above).

## 32 MiB artifact cap (TASK-27)

Synthetic deterministic workloads generated in `BenchmarkLargeArtifactLimits`
(`internal/tui/limits_bench_test.go`): heading-rich prose and table-rich
prose at 16, 20 and 32 MiB, a single 20 MiB Markdown block, and (with
`PARCHMENT_BENCH_MEDIA=1`) eight 512x512 images plus prose to 20 MiB.
Single-iteration runs, `GOMEMLIMIT=512MiB`, shared machine, warm cache.

| Workload | Full render 80 | First frame 80x24 | Navigation |
| --- | ---: | ---: | ---: |
| Headings 16 MiB | 4.71 s, 2.01 GB allocs | 1.98 ms | 0.75 ms |
| Headings 20 MiB | 5.74 s, 2.51 GB allocs | 1.78 ms | 0.81 ms |
| Headings 32 MiB | 9.27 s, 4.01 GB allocs | 2.19 ms | 0.80 ms |
| Tables 20 MiB | 7.20 s, 2.87 GB allocs | 1.49 ms | 0.77 ms |
| Tables 32 MiB | 11.79 s, 4.60 GB allocs | 1.37 ms | 0.85 ms |
| Media 20 MiB | 6.05 s, 2.52 GB allocs | — | — |
| Single block 20 MiB | refused in 0.31 s (4 MiB block limit) | — | — |

Before the change, 32 MiB heading/table workloads failed the synchronous
80x24 render on the 1,048,576 rendered-line limit at narrow pane width;
raising that limit to 2,097,152 fixes navigation without changing the
256 MiB rendered-byte limit. Peak RSS for a fresh test process:
FullRender 32 MiB 773 MiB (`GOMEMLIMIT=1GiB`), first frame 32 MiB
180 MiB. First frame is preamble-bounded and independent of file size.
The file cap was raised 16 -> 32 MiB together with the checkpoint-source,
search-index and tracked-bytes caps that were tied to 16 MiB; the editor
(1,000,000 bytes / 10,000 lines), 4 MiB block, 1 MiB non-streamable
fallback, 10 MiB image, and spreadsheet/presentation domain limits were
kept, because the editor uses full-buffer undo snapshots and a
full-buffer `Value()` rebuild per insertion. Editor refusal for a 20 MiB
document takes ~0.1 ms and preserves the source.

```sh
GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkLargeArtifactLimits' -benchmem -benchtime=1x -count=1
PARCHMENT_BENCH_MEDIA=1 GOMEMLIMIT=512MiB go test ./internal/tui -run '^$' -bench '^BenchmarkLargeArtifactLimits/Media20MiB' -benchmem -benchtime=1x -count=1
```

## Native text editor limits (TASK-29)

The editor now uses change-based undo/redo: each entry stores only the
affected line range, its line endings, and the cursor/selection before and
after, bounded by the configured entry count (default 200) and an 8 MiB
stored-bytes budget. Insertion checks use an incrementally maintained UTF-8
byte count plus the selection size, and dirty detection uses the existing
incremental content fingerprint, so neither rebuilds the buffer. The
line-of-runes buffer was kept: single-line undo/redo now replaces the line
in place, and line-splitting edits still copy the line-header array, which
is proportional to line count rather than text size. Switching to a rope or
piece table would risk the visual-selection behaviour for a remaining cost
that is already small (see below).

Limits are defined once in `internal/notetext` (`MaxText`, `MaxLines`) and
shared by notes, documents, and presentations: 4 MiB / 100,000 lines.
Single-iteration runs, shared machine, warm cache:

| Workload | Operation | Median time | Allocations |
| --- | --- | ---: | ---: |
| Near-limit synthetic (3.6 MB, 90,000 lines) | Load | 20.8 ms | 30.0 MB |
| Near-limit | View middle 80x24 | 0.67 ms | 10.8 KB |
| Near-limit | Find "quick" (90,000 matches) | 19.4 ms | 13.0 MB |
| Near-limit | Insert and undo, middle | 0.014 ms | 1.5 KB |
| Near-limit | Insert and undo, start | 0.19 ms | 254 KB |
| Near-limit | Undo/redo cycle | 0.028 ms | 2.2 KB |
| Near-limit | `Value()` (save/autosave shape) | 22.1 ms | 25.7 MB |
| Novel (3.3 MB, 66,068 lines) | Load | 20.1 ms | 24.2 MB |
| Novel | Insert and undo, middle | 0.018 ms | 0.8 KB |
| Novel | Find "war" | 15.0 ms | 159 KB |
| Novel as plain-text note | Open 80x24 | 66.0 ms | 94.4 MB |
| Novel as plain-text note | Preview 80x24 | 1.39 s | 404 MB |
| Novel as plain-text note | Edit and save | 111 ms | 132 MB |
| Novel as plain-text note | Undo/redo cycle | 0.96 ms | 2.0 MB |
| Novel as plain-text note | Autosave (whole-text draft) | 80.5 ms | 79.9 MB |

Peak RSS for a fresh editor test process loading the near-limit workload:
50,576 KiB. Before this change, guide-note InsertAndUndo (42 KB) took
0.58 ms / 896 KB; the same operation on the novel is now 0.018 ms / 0.8 KB.
Whole-text `Value()` on load, save, autosave, and note preview remains
O(buffer) and is now bounded by the 4 MiB limit; note preview still renders
the whole document with Glamour on toggle. Oversized input (above
`MaxText`/`MaxLines`, or raw input above `MaxText*4`) is refused without
changing the source, and encoding/line-ending round trips are covered by
`TestEncodingRoundTrips` and the editor ending-preservation tests.

```sh
go test ./internal/tui/editor -run '^$' -bench '^(BenchmarkNearLimitEditor|BenchmarkNovelEditor)$' -benchmem -benchtime=10x -count=1
go test ./internal/tui -run '^$' -bench '^BenchmarkLargeNoteWorkflow$' -benchmem -benchtime=1x -count=3
```

## Large-spreadsheet edit and save costs (TASK-30)

Stage benchmarks (`BenchmarkSpreadsheetStages` in
`internal/spreadsheet/stage_bench_test.go`) separate decode, validation,
encode, clone, comparison, and recalculation on the mortgage-budget
fixture. Medians of three runs, Linux amd64, Go 1.27.1, Intel Core
i7-1265U, warm file cache, shared machine; allocations are cumulative.

| Stage | Before | After |
| --- | ---: | ---: |
| Decode (includes full formula validation) | 17.1 ms / 8.49 MB | 11.8 ms / 8.13 MB |
| Encode (includes full formula validation) | 20.9 ms / 11.8 MB | 12.3 ms / 11.0 MB |
| Normalize (full formula validation) | 11.9 ms / 6.45 MB | 6.3 ms / 6.09 MB |
| Clone workbook | 0.32 ms / 366 KB | 0.17 ms / 366 KB |
| DeepEqual sheets | 0.14 µs | 0.09 µs |
| Evaluate all formulas, active sheet (Mortgage) | 3.62 ms / 2.59 MB | 2.58 ms / 2.58 MB |
| Evaluate all formulas, all sheets | 5.86 ms / 5.36 MB | 5.07 ms / 5.36 MB |
| Set cell + full Normalize | 8.53 ms / 7.60 MB | 7.78 ms / 6.87 MB |
| Set cell + `NormalizeCell` (dependent-only) | — | 1.50 ms / 1.51 MB |

`NormalizeCell` validates structure plus only the formulas reachable from
the changed cell; it is used for single-cell edits in the service and the
TUI commit path. Decode, structural edits (insert/delete row/column/sheet,
spans, charts), and `Update` keep full validation. `Normalize` no longer
clones the workbook first, `SheetIndex` no longer clones to find a sheet,
and `cloneSpreadsheet` clones once. The TUI caches computed display
values per sheet until the book changes, so returning to a visited sheet
reuses them.

Workflow medians (three single-iteration runs, `BenchmarkLargeSpreadsheet`):

| Operation | Before | After |
| --- | ---: | ---: |
| Scroll, 80x24 / 120x40 | 1.33 / 1.76 ms | 0.45 / 1.56 ms |
| Switch sheets and return, 80x24 / 120x40 | 7.49 / 8.34 ms | 5.88 / 5.80 ms |
| Service edit, recalculate and save | 50.27 ms | ~60 ms (single-iteration noise; allocations 52.5 → 44.3 MB) |
| Cycle rejection | 15.67 ms | ~18 ms |

The remaining service edit/save cost is dominated by the two full
decodes (load and expected-state check), one full encode, and persistent
history hashing/snapshots in `filerepo`; a CPU profile of
`EditRecalculateSave` shows JSON, SHA-256, and locking rather than
formula evaluation. Skipping those would weaken external-edit detection
or persistent-history integrity, so they are retained. Scrolling never
recomputes values; only sheet switches and edits do.

Correctness is checked against independently calculated values in
`TestMortgageBudgetWorkload` (final balance 0, rollup
`200*12*1000 + 12*10*(200*201/2) + 200*(12*13/2)`, interest 2000 after
the principal change, +7 rollup change) plus seeded-validation tests for
cycles through dependencies, cross-sheet formulas, unrelated-formula
semantics, and canonical round-trips.

```sh
go test ./internal/spreadsheet -run '^$' -bench '^BenchmarkSpreadsheetStages$' -benchmem -benchtime=100ms -count=3
go test ./internal/tui -run '^$' -bench '^BenchmarkLargeSpreadsheet$' -benchmem -benchtime=1x -count=3
```

## Terminal environments and first view (TASK-32)

Inventory, from code inspection and PTY experiments on this machine
(Linux amd64, Go 1.27.1, shared machine, warm file cache, uncontrolled
activity). The PTY harness never replies to any terminal query, so every
sample below is an unresponsive-terminal sample.

| Environment | Capability detection | First-view behavior |
| --- | --- | --- |
| Capable terminal (Kitty/WezTerm/Ghostty/iTerm2, `TERM`/`TERM_PROGRAM`/`KITTY_WINDOW_ID`) | `termimg.DetectProtocol` is environment-only: Kitty, iTerm2, or Sixel, else ANSI half-blocks. Color from environment only (see below). | First content in 0.37–0.38 s for the novel; no query wait. |
| Basic terminal (`TERM=xterm-256color`, `TERM=dumb`) | `DetectProtocol` returns `ProtocolNone`; color profile is `NoTTY` for `TERM=dumb`. | First content 0.37–0.39 s; no hang. |
| tmux (`TMUX` set) | `DetectProtocol` falls back to half-blocks. Color profile is environment-only. | First content 0.42 s with a real `tmux` binary failing fast on a bogus socket. A *hanging* `tmux info` blocks startup before any output (below). |
| GNU screen (`STY` set) | Was missing: leaked `TERM_PROGRAM`/`KITTY_WINDOW_ID` could select a graphics protocol that does not reach the pane. Now guarded like tmux (`STY` → `ProtocolNone`). | First content 0.36–0.40 s. |
| Remote SSH (`SSH_TTY` set, e.g. `TERM=xterm-kitty`) | No SSH guard: `TERM` is set by sshd from the client, so the client's protocol is trusted. Bubble Tea's synchronized-output query already skips SSH sessions. | First content 0.37–0.38 s; no hang. |
| CI / no TTY (`TERM=dumb`, pipes) | `DetectProtocol` returns `ProtocolNone`; color profile `NoTTY`. | `parchment tui` fails fast (~0.25 s) with a Bubble Tea "could not open TTY" error; no partial screen and no hang. `finishCreate` already avoids opening the TUI when not interactive. |
| Terminal that never answers queries | `tea.RequestBackgroundColor` (auto theme only) and Bubble Tea's synchronized-output query are write-only commands; the initial view renders without waiting for a reply. Keyboard enhancement is pushed with the alt screen, not queried. | All PTY samples above are unresponsive-terminal samples and all show a first view. |

First usable view, 80x24, three runs each (marker = first artifact
content in the output stream; the harness now quits with Ctrl+C, which
all stages accept, since the raised editor limits open the novel in
Edit rather than Preview):

| Artifact | First content |
| --- | ---: |
| Note (3-line fixture) | 0.30–0.36 s |
| Spreadsheet (`mortgage-budget.md`, `Principal`) | 0.30–0.33 s |
| Presentation (`us-history.md`, title) | 0.34–0.36 s |
| Document (`war-and-peace.md`, `Gutenberg`) | 0.36–0.40 s |

The floor is dominated by process startup, not artifact size: a 3-line
note and the 3.3 MB novel differ by only ~0.05 s. After the env-only
color-profile change, re-runs were 0.28–0.34 s (note) and 0.41–0.51 s
(novel); the shift is within shared-machine noise and is not claimed
as a regression or improvement.

### Findings

- **Hanging `tmux` blocks startup before any output.** Reproduced with
  a fake `tmux` that sleeps: `parchment --help` on a TTY with `TMUX`
  set and no `COLORTERM` produced no output for 5+ seconds. A stack
  dump shows the call chain `charm.land/lipgloss/v2` package `init` →
  `colorprofile.NewWriter` → `colorprofile.Detect` → `tmux info`
  (no timeout in `colorprofile`). Parchment also called
  `colorprofile.Detect` itself at package init
  (`internal/tui/render.go`) and again inside `tea.Run`; both are now
  replaced by an environment-only profile (`colorprofile.Env`, passed
  to the program with `tea.WithColorProfile`), so only the upstream
  lipgloss `init` call remains. Removing it requires an upstream fix
  or dropping lipgloss; it is recorded here rather than worked around
  by setting environment variables, which package `init` cannot do.
  Trade-off of the env-only profile: TrueColor visible only in
  terminfo (no `COLORTERM`, `TERM` suffix, or known `TERM` name) is
  reported at its environment level.
- **GNU screen graphics guard added.** `STY` now forces
  `ProtocolNone` in `termimg.DetectProtocol`, matching the existing
  `TMUX` guard, with tests.
- **No other user-visible first-view problem was found**, so the
  capability-query strategy is otherwise unchanged: no DA1/XTGETTCAP
  queries, background-color and synchronized-output queries stay
  write-only, and graphics detection stays environment-only.

Physical terminals, multiplexers with a live server, and SSH clients
were not available in this environment; the PTY samples emulate the
environment variables and the absence of query replies only. A human
should still check a live tmux/screen session and a Kitty-over-SSH
session for graphics fallbacks (see TASK-14/TASK-18).

```sh
go build -o /absolute/path/parchment ./cmd/parchment
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/war-and-peace.md
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/war-and-peace.md '--term=dumb'
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/war-and-peace.md '--term=tmux-256color' '--tmux=/tmp/tmux-1000/default,1,0'
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/war-and-peace.md '--term=screen-256color' '--sty=1234.pts-0.host'
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/war-and-peace.md '--term=xterm-kitty' '--ssh-tty=/dev/pts/3'
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/mortgage-budget.md '--marker=Principal'
go run internal/tui/testdata/reader-open-pty.go /absolute/path/parchment /absolute/path/us-history.md '--marker=United States history'
go test ./internal/tui/ -run '^(TestTerminalColorProfileForIsEnvOnly|TestDetectTerminalColorProfileNonTTY)$'
go test ./internal/tui/termimg/ -run '^TestDetectProtocol$'
```
