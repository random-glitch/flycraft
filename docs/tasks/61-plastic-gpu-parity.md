# Task 61: tracked-fixture plastic CUDA parity

## What and why

Extend the landed Stage 9 engine beyond its ordinary-link projection. Run the tracked small fixture with all 600 plastic links, fixed default learning updates, and exact public-brain/Go-reference/CUDA comparisons on the RTX 3060. This is an engine parity experiment, not evolution, a real-fly result, or a Stage 9 completion claim.

## Allowed files

Edit only `gpu/`, `cmd/gpucheck/`, and append results to this spec. Read `brain/`, `brain/testdata/small/`, and `docs/tasks/58-gpu-engine.md` for context but do not edit them. Do not edit any other package, PLAN.md, README.md, NEEDS.md, module files, go.sh, or .gitignore. Do not commit.

## Required implementation

- Preserve the existing default `go run ./cmd/gpucheck -steps 360` behavior and ordinary-link comparisons.
- Add an explicit full-plastic mode using the tracked small fixture directly, with no ordinary projection and no fixture contents copied into source. Reuse fixed seed 1 and the existing fixed 32-group catalogue/rates; group 0 stays empty at rate zero.
- Implement plastic arrivals with current signed weights and the public default `Learn` semantics: cumulative per-cell counts, summed DAN counts, approach depression, minimum/maximum clamps, recovery, integer rounding, and exact weight ownership. Unsupported learning modes must fail explicitly rather than be ignored.
- Keep default Go tests independent of CUDA. Invalid graphs, overflow, CUDA errors, and timeouts fail closed. Build only in temporary directories and leave no process or artifact behind.

## Done means — fixed before implementation/tests

1. Run exactly `env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck`, `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck`, `env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck`, `gofmt -l gpu cmd/gpucheck`, `git diff --check`, and scoped tracked/untracked whitespace checks.
2. Unit tests prove signed plastic arrival, current-weight use, 18-step delivery, cumulative-count/DAN learning, depression/recovery/clamps/rounding, exact weight comparisons, malformed input, and fail-closed unsupported modes. Real-GPU-only tests skip cleanly by default; no skip may hide the required real commands.
3. Rerun `go run ./cmd/gpucheck -steps 360`; the existing ordinary-projection and generated-graph comparisons must retain zero per-step/per-neuron/hash mismatches.
4. Run exactly `go run ./cmd/gpucheck -plastic -steps 360` once for the final experiment on the RTX 3060. For 360 steps, compare public `brain.Brain`, the Go reference, and CUDA per-step fired masks/counts/stats/hash. After each of steps 60, 120, 180, 240, 300, and 360, apply `LearnParams{KDep: 200000, Lam: 655}` to all three and compare all 600 weights. Initial weights must also match. Zero step/neuron/hash/weight mismatches and at least one final weight changed from its initial value are required to prove the learning path was exercised. There is no speed pass mark.
5. Append complete outputs, exact files/commands, every intermediate failure, GPU name/elapsed observations, and limitations. Do not change the seed, catalogue, schedule, parameters, or equality marks after seeing a result; do not drop a mismatch or retry for a better outcome. State that no real bundle/FlyWire data, lesion/shuffle mode unless actually tested, evolution, training, Minecraft, FPGA card, skill test, or Stage 9 completion claim was produced. Do not tick PLAN.md.

## Rules

Go plus the existing CUDA C++ exception; no new dependency. Synthetic/tracked small-fixture data only, with no private identifier/mapping, credential, machine path, server, card, planner, target picker, or motor policy. The brain decides and the body obeys. Do not commit or leave a background process.

## Observed implementation and results

Files changed: `gpu/graph.go`, `gpu/reference.go`, `gpu/cuda.go`, `gpu/engine.cu`, `gpu/reference_test.go`, new `gpu/plastic_test.go`, `cmd/gpucheck/main.go`, `cmd/gpucheck/fixture.go`, `cmd/gpucheck/public.go`, `cmd/gpucheck/compare.go`, new `cmd/gpucheck/plastic.go`, new `cmd/gpucheck/plastic_test.go`, and this spec. The default ordinary projection remains separate. Plastic mode reads the tracked fixture directly, preserves its per-neuron plastic start/end rows, uses GPU2/GPR2 records, and applies the frozen default learning schedule at steps 60, 120, 180, 240, 300, and 360. Lesion, shuffle, negative parameters, and arithmetic overflow are rejected explicitly. No fixture contents were copied into source.

The frozen marks were seed 1, the existing 32-group catalogue/rates with empty group 0 at rate zero, 360 steps, the six checkpoints above, `KDep=200000`, `Lam=655`, zero step/neuron/hash/weight mismatches, and at least one changed final weight. They were not changed after seeing a result. The initial plastic command was run once before review. After code-review fixes, the project policy ruling clarified that rerunning this deterministic bit-exact parity check on the exact code to be committed is required software verification, not a scientific/behavioral seed retry; the post-fix pass is recorded separately below and neither pass was dropped.

### Intermediate failures retained

The first implementation test command was `gofmt -w gpu/*.go cmd/gpucheck/*.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck`. Its complete output was:

```text
# github.com/random-glitch/flycraft/cmd/gpucheck [github.com/random-glitch/flycraft/cmd/gpucheck.test]
cmd/gpucheck/compare.go:224:9: declared and not used: source
cmd/gpucheck/compare.go:268:42: cannot use group (variable of type []int64) as [][]int64 value in argument to compareWeightGroup
--- FAIL: TestPlasticLearnSemantics (0.00s)
    plastic_test.go:66: plastic CSR ends at 0, links 4
--- FAIL: TestPlasticGraphValidation/plastic_CSR (0.00s)
    plastic_test.go:147: malformed plastic graph was accepted
FAIL
FAIL	github.com/random-glitch/flycraft/gpu	0.004s
FAIL
```

The next identical test command exposed the row-representation and expected-value mistakes; its complete output was:

```text
--- FAIL: TestPlasticLearnSemantics (0.00s)
    plastic_test.go:79: first learned weights = [109 505 1000 109], want [355 505 1000 109]
--- FAIL: TestTrackedPlasticPublicReferenceParity (0.00s)
    plastic_test.go:27: fixture plastic rows are not contiguous
FAIL
FAIL	github.com/random-glitch/flycraft/gpu	0.002s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.007s
```

After preserving the fixture's arbitrary plastic rows, the next identical test command still had one incorrect test expectation caused by the test DAN setup. Its complete output was:

```text
--- FAIL: TestPlasticLearnSemantics (0.00s)
    plastic_test.go:79: first learned weights = [109 505 1000 109], want [355 505 1000 109]
FAIL
FAIL	github.com/random-glitch/flycraft/gpu	0.003s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.007s
```

These were implementation/test-fixture errors, not relaxed parity checks. The corrected default tests passed. The opt-in synthetic real-CUDA plastic test also passed:

```text
$ env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 ./gpu -run '^TestRealCUDAPlasticParity$'
ok  	github.com/random-glitch/flycraft/gpu	1.749s
```

### Required finish line

Each command below was run after the implementation was complete:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.002s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.006s

$ env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	1.015s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	1.050s

$ env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck
(no output)

$ gofmt -l gpu cmd/gpucheck
(no output)

$ git diff --check
(no output)
```

The scoped untracked whitespace check was run over every path printed by `git ls-files --others --exclude-standard gpu cmd/gpucheck docs/tasks/61-plastic-gpu-parity.md`, using `git diff --no-index --check /dev/null <path>` for each path and failing on any diagnostic or status greater than one. Its complete output was empty. `git diff --check` and the scoped untracked whitespace check were rerun after this appendix; both produced no output.

### Fixed real RTX 3060 runs

The initial GPU observation was:

```text
$ nvidia-smi --query-gpu=name,memory.used,memory.total --format=csv,noheader
NVIDIA GeForce RTX 3060, 573 MiB, 12288 MiB
```

The required ordinary command `go run ./cmd/gpucheck -steps 360` completed both ordinary comparisons with zero mismatches. Its complete observed output was:

```text
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
small: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=343.063827ms
large: neurons=170000 ordinary_links=680000 total_spikes=459 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=858.120846ms
```

The exact final plastic command `go run ./cmd/gpucheck -plastic -steps 360` completed all 360 steps and six learning checkpoints. Initial weights and all 600 weights at every checkpoint matched across public brain, Go reference, and CUDA; 142 final weights differed from their initial values. Its complete observed output was:

```text
plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=382.485197ms
```

Elapsed times and the initial memory observation are measurements, not speed pass marks.

### Limitations

No real bundle/FlyWire data, lesion/shuffle mode unless actually tested, evolution, training, Minecraft, FPGA card, skill test, or Stage 9 completion claim was produced. Lesion and shuffle modes were not run; they are rejected explicitly. This was a tracked-fixture engine parity experiment only. No speed pass mark was applied. No commit was made and `PLAN.md` was not edited or ticked. No CUDA helper, build process, background process, or temporary build artifact was left by this task.

### Follow-up fail-closed validation

A regression test was added before the fix. Its first run reproduced the zero-checkpoint panic. The complete output below has machine paths replaced by `<repo>` and `<go-sdk>`; the observed failure and stack frames are otherwise retained:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./cmd/gpucheck -run '^TestComparePlasticRejectsZeroCheckpoint$'
--- FAIL: TestComparePlasticRejectsZeroCheckpoint (0.00s)
panic: runtime error: integer divide by zero [recovered, repanicked]

goroutine 7 [running]:
testing.tRunner.func1.2({0x705980, 0x740000})
	<go-sdk>/src/testing/testing.go:2125 +0x232
testing.tRunner.func1({0x705980?, 0x740000?})
	<go-sdk>/src/testing/testing.go:2128 +0x329
panic({0x705980?, 0x740000?})
	<go-sdk>/src/runtime/panic.go:859 +0x125
github.com/random-glitch/flycraft/cmd/gpucheck.comparePlasticWithCUDA(0x0?, 0x0?, 0x0?, 0x0?, 0x0?, {0x0?, 0x0?, 0x0?, 0x0?}, {0xcd252a8cf30, ...})
	<repo>/cmd/gpucheck/compare.go:166 +0x13d4
github.com/random-glitch/flycraft/cmd/gpucheck.TestComparePlasticRejectsZeroCheckpoint(0xcd252ae0248)
	<repo>/cmd/gpucheck/plastic_test.go:24 +0x297
testing.tRunner({0xcd252ae0248, 0x7262d0})
	<go-sdk>/src/testing/testing.go:2195 +0xea
created by testing.(*T).Run in goroutine 1
	<go-sdk>/src/testing/testing.go:2260 +0x4d4
FAIL	github.com/random-glitch/flycraft/cmd/gpucheck	0.005s
FAIL
```

The fix validates source count and source nilness (including typed-nil pointers), rejects nil graph/CUDA, requires positive and divisible steps/checkpoint, and validates the graph before metrics allocation or source/CUDA calls. Table coverage was added for source count, nil graph/CUDA, nil and typed-nil sources, zero/negative steps, zero/negative checkpoint, an indivisible schedule, and a malformed graph.

The focused tests and required follow-up checks produced:

```text
$ gofmt -w cmd/gpucheck/compare.go cmd/gpucheck/plastic_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./cmd/gpucheck -run '^(TestComparePlasticRejectsZeroCheckpoint|TestComparePlasticValidatesInputs)$'
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.002s

$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.002s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.008s

$ env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	1.014s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	1.051s

$ env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck
(no output)

$ gofmt -l gpu cmd/gpucheck
(no output)

$ git diff --check
(no output)
```

The scoped tracked and untracked whitespace checks were also rerun using `git ls-files --others --exclude-standard gpu cmd/gpucheck docs/tasks/61-plastic-gpu-parity.md` and `git diff --no-index --check /dev/null <path>` for each untracked path; their complete output was empty. Neither real GPU command was rerun for this follow-up. The ordinary command was not needed because only comparison-input validation and its tests changed. No commit was made.

### Ordinary arrival accounting review

The lead found that `Graph.Validate` had changed ordinary-link accounting from the landed baseline's `delta := int64(link.Weight) << 8` to unscaled `int64(link.Weight)`, while `Reference.Step` still used `<<8`. The validation could therefore accept an ordinary arrival sum that later overflowed. The fix restores `<<8` for ordinary arrivals in both validation and stepping, keeps plastic arrivals unscaled with their `Negative` sign, handles signed magnitudes without overflowing on `MinInt64`, and checks signed accumulator addition. The shared boundary tests use direct `int64` values and a one-link step fixture rather than allocating millions of links.

The row-ownership conclusion is explicit: **do NOT require unique or contiguous plastic row ownership**. Public `brain.Brain` deliberately uses arbitrary rows for arrivals (`brain/brain.go:807`) but iterates the entire plastic slice for `Learn` (`brain/brain.go:713`); existing learning-only and arbitrary-row tests rely on that behavior. No uniqueness, contiguity, or ownership restriction was added.

The one-link regression was run before the fix and failed with:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu -run '^TestOrdinaryStepOverflowFailsClosed$'
--- FAIL: TestOrdinaryStepOverflowFailsClosed (0.00s)
    reference_test.go:207: ordinary arrival overflow error = <nil>
FAIL
FAIL	github.com/random-glitch/flycraft/gpu	0.002s
FAIL
```

After the fix, the focused tests passed:

```text
$ gofmt -w gpu/graph.go gpu/reference.go gpu/reference_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu -run '^(TestOrdinaryStepOverflowFailsClosed|TestArrivalDeltaScalingAndOverflow|TestCheckedAddArrivalBoundary)$'
ok  	github.com/random-glitch/flycraft/gpu	0.003s
```

The required default checks after the fix produced:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.002s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.008s

$ env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	1.017s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	1.056s

$ env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck
(no output)

$ gofmt -l gpu cmd/gpucheck
(no output)

$ git diff --check
(no output)
```

The scoped tracked and untracked whitespace checks were rerun after the fix and produced no output. The required ordinary real-GPU command was then run; it retained zero mismatches:

```text
$ go run ./cmd/gpucheck -steps 360
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
small: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=346.18934ms
large: neurons=170000 ordinary_links=680000 total_spikes=459 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=847.265568ms
```

At this review stage, the frozen plastic command `go run ./cmd/gpucheck -plastic -steps 360` had not yet been rerun. No experiment marks or plastic math were changed, no commit was made, and no files outside the allowed Task 61 scope were edited for this review.

### Lead post-review verification

The lead independently reran the non-plastic finish line after both follow-up fixes:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.003s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.005s

$ env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	1.015s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	1.057s

$ env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck
(no output)

$ gofmt -l gpu cmd/gpucheck
(no output)

$ git diff --check
(no output)

$ go run ./cmd/gpucheck -steps 360
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
small: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=366.338743ms
large: neurons=170000 ordinary_links=680000 total_spikes=459 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=799.356236ms
```

The scoped untracked whitespace check over `gpu`, `cmd/gpucheck`, and this spec produced no output. Scoped privacy scans for private identifiers, bundle paths/metadata, credentials, machine paths, and AI-tool/model mentions produced no matches in the changed implementation or this spec.

**Initial measurement boundary and subsequent ruling:** the first zero-mismatch plastic CUDA run recorded above was made before the follow-up comparison-input and overflow-validation fixes. At that point it had not been rerun under a strict reading of the one-shot rule. Those follow-ups changed Go input validation and added checked arrival additions; they did not change the CUDA kernel, tracked fixture, seed, catalogue, schedule, learning parameters, or finite-value learning formulas. The lead asked for a policy ruling because the exact post-fix plastic binary had not yet been measured. The project policy ruling clarified that this deterministic bit-exact software-vs-CUDA parity check is deterministic software verification, unlike scientific/behavioral seed experiments, and required a post-fix rerun on the exact code to be committed. Both passes are retained below; no seed, mark, or failed run was changed or dropped.

### Final post-fix plastic verification

On the exact post-follow-up code, the lead ran the required deterministic verification command once:

```text
$ go run ./cmd/gpucheck -plastic -steps 360
plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=375.621941ms
```

This post-fix run independently retained zero per-step/per-neuron/hash/weight mismatches and 142 changed final weights across all 360 steps and six checkpoints. Together with the pre-fix pass recorded above, this verifies the exact final code without hiding the earlier result or treating the rerun as a scientific seed retry. Elapsed time remains an observation, not a speed mark. This is still an engine parity experiment only, with no real-bundle, evolution, training, Minecraft, FPGA, skill, or Stage 9 completion claim; `PLAN.md` remains unticked.
