# flybody

`flybody` is an offline integration loop for synthetic game frames. It joins the real `senses.Sensor`, a 32-input appetite/channel mapper, one `flyclient` brain tick, an injected response/yaw-only motor translator, one `body.Mover` tick, and a `record.Writer`.

The mapper supports sight, looming and touch on independently configured left/right channels. It does not use smell or `Reading.Things`, and it does not select targets, directions, paths or unstick behaviour. Group 0 must have an empty cell list at connect and always has strength 0.

## Tests

Run the finish-line checks sequentially from the repository root:

```sh
go test -count=1 ./...
go test -race -count=1 ./flybody
go vet ./...
gofmt -l flybody
```

The pass marks written before running them are:

1. The full uncached Go test suite, the uncached flybody race suite and `go vet` pass; `gofmt -l flybody` prints nothing.
2. Unit tests with the real sensor and mover cover independent left/right channel and appetite scaling, no smell or display-row input, identical strengths when only display rows differ, group-0 channel/connect refusal, zero group-0 strength, invalid values, exact motor keys applied once, fresh sensor history on a new life, and unchanged learn/forget/new-life flags.
3. Error tests cover one brain call with no translation, movement, recording or retry after ordinary and uncertain brain errors, and a recorder error returned after one move without another brain call.
4. A fixed-seed 20-tick integration test builds and starts real `flyd -brain sim` on `brain/testdata/small`, connects with group 0 empty, uses the real loop/sensor/mover/client/writer, reads back 20 ticks with zero lost ticks, and finds zero brain input/response or position/keys-extra mismatches. Its motor translator and cell IDs are made-up test fixtures.
5. This document states the test commands and limits below.

## Limits

This is offline synthetic game frames only. There is no live server adapter, real cell map, smell drive, feeding/hands, pathfinding or scored behavior. The scripted motor translator is test scaffolding only, not live brain control. Real FlyWire wiring and live Minecraft control were not tested.
