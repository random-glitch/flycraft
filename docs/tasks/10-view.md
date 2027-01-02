# Task 10: flyview, a web page that plays back a life

`record/` saves a fly's life (`docs/record.md`). Build the page that plays it: game on one side, brain on the other. This is
the first thing people will look at, so it has to look good and it has to be true. Work in a new folder `cmd/flyview/`, Go
with the page's HTML, CSS and plain JavaScript embedded. Don't change any other folder, except to add `docs/flyview.md`.

## The command
`flyview FILE [-listen 127.0.0.1:8900] [-names NAMES.json]`
- Reads the recording with `record.Read` and serves one page. It is read-only: no route changes anything or opens another file.
- Refuses to listen on anything but this machine unless `-public` is given.
- `NAMES.json` is optional: `{"inputs": ["..."], "readout": [{"name": "...", "kind": "escape|turn|walk|feed|memory|other", "side": "left|right|"}]}`.
  The lists line up with the header's `groups` and `readout`. A wrong length is an error that gives both numbers. With no file,
  show "input 3" and "cell 41". Never guess what a cell does.
- A 10-minute life (12,000 ticks) must load and scrub smoothly. Send the page only the numbers it draws, not raw responses.

## The page
- **Brain:** the readout cells, grouped by kind and side, each lighting up with its spike count in that tick and fading over
  the next few. Escape cells flash hard enough to notice from across a room.
- **Senses:** one bar per input, in spikes per second.
- **Activity:** whole-brain spikes per tick over the entire life, with learning, forget and new-life ticks marked. Click or drag
  on it to move through the life.
- **Game:** if `extras` has them, health, hunger, keys pressed, and a top-down trail of `position` (x, y, z). Anything missing is
  left out, not shown as zero. Document the names `flyview` looks for, and accept unknown extras without failing.
- **Controls:** play and pause (space), step one tick (arrow keys), speed 0.25x to 8x. At 1x, a tick lasts
  `steps_done` x 0.1 ms of brain time, normally 50 ms.
- **Honest labels:** say it is a recording, whether the card or the software brain made it, the tick number and the time. If ticks
  were lost or the file was cut, say so on the page, not just in the log. Only 64 or fewer cells are recorded one by one, so
  the page must say how many of the brain's 138,639 neurons it is showing. Don't draw made-up activity for the others. If the
  recording is from a different size of brain, the recording doesn't say so: use `-neurons N` (default 138639) for that line.
- Dark, calm, readable at 1280x720 and on a phone. No outside fonts, scripts or network requests. Respect reduced motion: no
  hard flashing for people who turn it off.

## Done means all of these pass
- `go test ./...`, `go test -race ./cmd/flyview`, `go vet ./...`, and `gofmt -l cmd/flyview` prints nothing.
- A test builds the real `flyd -brain sim` on `brain/testdata/small`, records 200 ticks with changing inputs, learning, a forget
  and extras, serves it, and checks that the numbers the page is sent equal the recording's, tick by tick.
- Tests for: no names file, a wrong-length names file, a cut file, lost ticks, no extras at all, strange extras (wrong types, text
  containing HTML, which must be shown as text), and a refused public address.
- A 12,000-tick recording is ready to play in under 2 seconds, and what the page downloads is under 5 MB.
- The JavaScript's own logic (which tick is showing at a given time and speed, fading, scrubbing) is in functions that don't
  touch the page, and is tested with `node --test` if node is available. If it isn't, say so in the report.
- `docs/flyview.md`: one page on running it, the names file and the extras it understands.

## Rules
- No new dependencies. Don't commit. No names of people, addresses or personal details in files.
- Recordings, and names files for real cells, never go in the repo.
- Don't weaken a test to make it pass. If part of this can't be done as written, say so and why.
- You can't see the page, so say in the report what you could not check by eye. Someone will look at it in a browser.
- When finished, or stuck on one thing for 30 minutes, stop and say which with the test output.
