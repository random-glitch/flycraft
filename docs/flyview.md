# flyview: play back a recorded life

`flyview` serves a read-only, self-contained page for a `record/` file. The recording and optional names file are read once at startup; the page does not connect to a brain or open another file. HTML, CSS, JavaScript, and the compact drawing data are embedded in the page. There are no external fonts, scripts, or network requests.

## Run it

```sh
go build -o flyview ./cmd/flyview
./flyview life.jsonl.gz
```

The default listener is `127.0.0.1:8900`. Other options are:

```text
flyview FILE [-listen 127.0.0.1:8900] [-names NAMES.json] [-public] [-neurons N]
```

- `-listen` sets the TCP address. Non-loopback addresses are refused unless `-public` is present. A loopback address such as `127.0.0.1:8900`, `localhost:8900`, or `[::1]:8900` is allowed without it.
- `-names` supplies the optional labels described below.
- `-neurons` sets the brain size used in the coverage line; it defaults to `138639`. Use it when the recording came from a differently sized brain.
- `-public` explicitly permits a non-loopback listener. It does not make the page writable or allow it to read other files.

Open the printed local address in a browser. `/` serves the page and `/data` serves the same compact JSON drawing data; both are GET/HEAD-only. The page itself does not need to fetch `/data`.

The desktop layout keeps the brain, game, senses, activity, and controls in one compact page. Readout groups and cells use responsive grids; memory groups span the available brain-panel width on wide screens. Long cell names wrap without ellipsis while spike counts stay visible beside them. Smaller screens use normal page scrolling without horizontal overflow; the brain does not get an inner scroll box, and the controls remain in the document flow rather than covering recorded values.

## Layout check

Run `go test ./cmd/flyview -run TestCellLayout -v` to render the real embedded page in headless Firefox. The test uses a generated recording with 64 made-up readout cells, including 48 memory cells with long and unbroken names, four made-up game-extra ticks, and counts from zero through six digits. It checks DOM geometry at 1280x720, 1600x900, 1024x768, and 390x844 for complete names, separate name/count rectangles, counts inside their cells, no horizontal overflow, the extras-driven three-column wide layout, and wide-screen use of the brain-panel width. The fixture also checks pre-tick position/health/hunger/food-alias/yaw values, missing-field omission, hidden and wrong-type fallback states, post-tick values, and text-safe HTML-looking strings. If Firefox is unavailable, the test skips explicitly.

Set `FLYVIEW_LAYOUT_SCREENSHOTS` to a directory outside the repository to save headless Firefox screenshots from the same fixture at 1280x720 and 390x844.

## Names file

The names file is optional JSON with two lists. Each list must have exactly the same length as the recording header's `groups` and `readout` lists, respectively. A mismatch is an error and reports both lengths.

```json
{
  "inputs": ["odor A", "odor B"],
  "readout": [
    {"name": "escape left", "kind": "escape", "side": "left"},
    {"name": "memory cell", "kind": "memory", "side": ""}
  ]
}
```

`inputs` contains display names in header group order. Each `readout` entry has:

- `name`: the label shown for the cell.
- `kind`: `escape`, `turn`, `walk`, `feed`, `memory`, or `other`. Cells are grouped by this value and then by side.
- `side`: `left`, `right`, or an empty string for an unassigned side. Unassigned cells do not get a side label.

An omitted `kind` means `other`; an omitted `side` means unassigned. flyview never infers a cell's function from its ID or name. Without a names file, labels are one-based `input 1`, `input 2`, … and `cell 1`, `cell 2`, … (for example, `input 3` and `cell 41`). Names are rendered as text, not HTML.

## Recorded game extras

If a tick has an `extras` object, flyview looks for these names:

| Extra | Meaning shown |
| --- | --- |
| `health` | Numeric health value. |
| `hunger` | Numeric hunger value. `food` is also accepted as an alias. |
| `keys` | Keys pressed. `key_presses` is also accepted. An array of strings is shown as small key labels; objects are listed by key, and other JSON values are shown as text. |
| `position` | A whole-life top-down trail using `x`, `y`, and `z`, with one uniform x/z scale. `pos` is also accepted. |

A position can be `[x, y, z]` or `{"x": ..., "y": ..., "z": ...}` with finite numeric coordinates. The trail uses x horizontally and z vertically; the current x, y, and z values are printed above it. Missing values are omitted rather than replaced with zero. Unknown extras are accepted and shown under **Other recorded values**. Wrong-typed known values are also shown there as text. All recorded names and extra values are inserted with text-safe DOM operations, so HTML-looking text remains text.

When the current tick has an object `extras.pre_tick`, the **Pre-tick server state** card shows its finite numeric position (`x`, `y`, and `z`), `health`, `hunger` (with `food` as an alias), and sensory `yaw`. Position uses the same array or x/y/z object forms as the trail. Missing or non-finite fields are omitted, not replaced with zero. The existing health, hunger, position, and keys remain the recorded post-tick values; the card explicitly labels that distinction.

Valid pre-tick fields are not repeated as generic JSON. Unknown or wrong-typed fields inside a pre-tick object remain under **Other recorded values** with a `pre_tick.` prefix, using text-safe values. If `pre_tick` itself is not an object, the card is hidden and the whole value remains generic `pre_tick` data. Recordings without `pre_tick` keep the existing layout and values.

## Playback and honesty

Space plays or pauses; the arrow keys step one tick. The speed menu runs from 0.25× to 8×. At 1×, a tick lasts `steps_done × 0.1 ms` of brain time (normally 500 steps, or 50 ms). Click or drag the activity canvas to scrub. Learning, forget, and new-life ticks are marked on the whole-brain activity plot.

Activity uses a labelled logarithmic scale, so ordinary ticks and bursts remain visible together; zero-spike ticks have no bar. The current tick shows its whole-brain spike count and the average spikes per neuron per second. The plot is drawn once to an off-screen canvas, with a separate cursor canvas, and tick lookup uses a binary-search time index. The trail likewise keeps its whole-life scale while the current-position cursor moves.

The page identifies the recording, its card or software-brain source, tick number, and brain time. Cut recordings and lost ticks are called out on the page. The coverage line states how many readout neurons are shown individually out of the selected brain size; no activity is invented for the other neurons. Reduced-motion preferences disable the escape flash and other animation.

This is recorded-data display only, not live view, reset validation, correction detection, or a scored result. It does not calculate movement, corrections, targets, death, or a score from the pre- and post-tick states. The new checks use made-up fixtures only; no real Minecraft server, real FlyWire recording, live brain connection, or live reset was tested for this feature. Firefox geometry was checked with the generated fixture at 1280x720 and 390x844 (and the other layout viewports); if Firefox is unavailable, that browser check is skipped and no browser geometry claim is made.
