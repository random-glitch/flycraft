# Task 64: exact CUDA pause/resume state

## What and why

Stage 9 requires saved state so a run can pause when the RTX 3060 is needed. Add a deterministic snapshot/resume foundation for the existing ordinary and plastic engines. This is engine verification only, not evolution, a real-fly result, or a Stage 9 completion claim.

## Allowed files

Edit only `gpu/`, `cmd/gpucheck/`, and this spec. Read `brain/`, `brain/testdata/small/`, and Tasks 58/61 for context but do not edit them. Do not edit other packages, `PLAN.md`, `README.md`, `NEEDS.md`, module files, `go.sh`, or `.gitignore`. Do not commit.

## Required implementation

- Preserve the existing ordinary and plastic APIs and command behavior. Add explicit bounded snapshot/restore support for every state needed for bit-exact continuation: step, neuron state/refractory/counts, accumulators, all 18 delay slots, stats/hash, queue capacity, and plastic initial/current weights. Include graph/run identity so a snapshot cannot be resumed against different wiring, seed, catalogue/rates, or learning configuration.
- Keep default Go tests independent of CUDA. Reject truncated, trailing, malformed, wrong-version, wrong-identity, overflowing, and out-of-range snapshots atomically and fail closed. Build only in temporary directories and leave no process or artifact behind.
- Add an explicit `go run ./cmd/gpucheck -resume-check -steps 360` verification mode. Compare uninterrupted execution with pauses at steps 60 and 180 on both the tracked small ordinary projection and the tracked full-plastic fixture, using seed 1 and the existing fixed catalogue/rates. Compare every per-step fired mask/count/stats/hash and final counts/stats/hash. For plastic, retain the six learning updates at steps 60/120/180/240/300/360 with `KDep=200000`, `Lam=655`, and compare initial and every checkpoint's complete weights. Zero mismatches and at least one changed final plastic weight are required. There is no speed mark.

## Done means — fixed before implementation/tests

1. Run exactly `env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck`, `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck`, `env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck`, `gofmt -l gpu cmd/gpucheck`, `git diff --check`, and scoped tracked/untracked whitespace checks.
2. Unit tests prove complete state round trips, exact delay-queue restoration, plastic weight restoration, identity mismatch rejection, malformed/truncated/trailing/overflow input rejection, and atomic failure. Real-GPU-only tests skip cleanly by default.
3. On the exact final code on the RTX 3060, run `go run ./cmd/gpucheck -steps 360`, `go run ./cmd/gpucheck -plastic -steps 360`, and `go run ./cmd/gpucheck -resume-check -steps 360`; all existing and new comparisons must retain zero mismatches and the plastic learning path must change at least one weight.
4. Append exact files/commands, complete outputs, every intermediate failure/run, GPU name/elapsed observations, and limitations. Deterministic parity reruns after code-review fixes are software verification under the Task 61 policy ruling; retain every result and never change seed, splits, schedule, parameters, or equality marks after seeing an outcome.
5. Scan changed/new text for private identifiers, bundle metadata, credentials, machine paths, and AI-tool/model mentions. State that no real bundle/FlyWire data, evolution, training, Minecraft, FPGA card, skill test, or Stage 9 completion claim was produced. Do not tick `PLAN.md`.

## Rules

Go plus the existing CUDA C++ exception; no new dependency. Synthetic/tracked small-fixture data only, with no private identifier/mapping, credential, machine path, server, card, planner, target picker, or motor policy. The brain decides and the body obeys. Do not commit or leave a background process.

## Observed implementation and results

Files changed: new `gpu/snapshot.go`, `gpu/snapshot_cuda.go`, `gpu/snapshot_test.go`, and `gpu/snapshot_cuda_test.go`; changed `gpu/engine.cu`, `gpu/plastic_test.go`, and `cmd/gpucheck/main.go`; new `cmd/gpucheck/resume.go`; this spec contains the results appendix. The snapshot format has a version, graph/run identity, bounded lengths, all neuron and delay state, queue capacity, stats/hash, and plastic initial/current weights. Reference restore decodes and validates before mutating the reference. CUDA snapshot mode uses the same format and temporary helper files. Plastic snapshot segments may end between learning checkpoints; checkpoint result indices are relative to each segment. Existing ordinary and plastic run entry points and the fixed seed, catalogue/rates, checkpoint schedule, and learning parameters are unchanged.

### Intermediate failure and implementation runs

The first focused snapshot test command was `gofmt -w gpu/snapshot.go gpu/snapshot_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu -run '^TestSnapshot'`. Its complete output was:

```text
--- FAIL: TestSnapshotRejectsMalformedInputAtomically (0.00s)
    --- FAIL: TestSnapshotRejectsMalformedInputAtomically/truncated_body (0.00s)
        snapshot_test.go:230: error = snapshot delay slot 17 is out of range, want substring "truncated"
FAIL
FAIL	github.com/random-glitch/flycraft/gpu	0.003s
FAIL
```

The decoder was changed to distinguish a truncated delay payload from an out-of-range count. The next identical focused command produced:

```text
$ gofmt -w gpu/snapshot.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu -run '^TestSnapshot'
ok  	github.com/random-glitch/flycraft/gpu	0.003s
```

The following implementation checkpoints also passed; no seed, schedule, parameter, or equality mark was changed:

```text
$ gofmt -w gpu/snapshot_cuda.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu
ok  	github.com/random-glitch/flycraft/gpu	0.003s

$ env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 ./gpu -run '^TestRealCUDAParity$'
ok  	github.com/random-glitch/flycraft/gpu	1.923s

$ env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 ./gpu -run '^TestRealCUDAPlasticParity$'
ok  	github.com/random-glitch/flycraft/gpu	1.849s

$ gofmt -w cmd/gpucheck/main.go cmd/gpucheck/resume.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.004s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.005s
```

The first real resume-check run, before the final fail-closed review edits, produced:

```text
$ go run ./cmd/gpucheck -resume-check -steps 360
resume ordinary: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=1.058075726s
resume plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=910.755952ms
```

After the review edits, the default suites and the new opt-in real snapshot test produced:

```text
$ gofmt -w gpu/snapshot.go gpu/snapshot_cuda_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck && env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 ./gpu -run '^TestRealCUDASnapshotParity$'
ok  	github.com/random-glitch/flycraft/gpu	0.005s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.006s
ok  	github.com/random-glitch/flycraft/gpu	2.765s
```

### Required software finish line

These exact commands were run on the earlier final Go code; the latest-code rerun is recorded in the follow-up section below:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.003s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.007s

$ env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	1.022s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	1.053s

$ env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck
(no output)

$ gofmt -l gpu cmd/gpucheck
(no output)

$ git diff --check
(no output)
```

The scoped tracked check `git diff --check -- gpu cmd/gpucheck docs/tasks/64-gpu-resume.md` and the scoped untracked check over every path printed by `git ls-files --others --exclude-standard gpu cmd/gpucheck docs/tasks/64-gpu-resume.md`, using `git diff --no-index --check /dev/null <path>` for each path, produced no output. The scoped checks were rerun after this appendix as well.

### Fixed real RTX 3060 runs

The initial GPU observation was:

```text
$ nvidia-smi --query-gpu=name,memory.used,memory.total --format=csv,noheader
NVIDIA GeForce RTX 3060, 563 MiB, 12288 MiB
```

The earlier ordinary command retained both landed comparisons with zero mismatches:

```text
$ go run ./cmd/gpucheck -steps 360
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
small: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=344.670044ms
large: neurons=170000 ordinary_links=680000 total_spikes=459 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=845.560036ms
```

The earlier plastic command retained the landed learning path and marks:

```text
$ go run ./cmd/gpucheck -plastic -steps 360
plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=351.358418ms
```

The earlier resume command compared uninterrupted and paused execution at steps 60 and 180 on both tracked fixtures. It compared every per-step fired mask/count/stats/hash, final counts/stats/hash, snapshot bytes, initial plastic weights, and all six complete checkpoint weight sets:

```text
$ go run ./cmd/gpucheck -resume-check -steps 360
resume ordinary: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=1.041162945s
resume plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=917.383245ms
```

The earlier GPU observation was:

```text
$ nvidia-smi --query-gpu=name,memory.used,memory.total --format=csv,noheader && nvidia-smi --query-compute-apps=pid,process_name --format=csv,noheader
NVIDIA GeForce RTX 3060, 571 MiB, 12288 MiB
```

Elapsed times and memory observations are measurements, not speed pass marks. The earlier and post-review deterministic parity runs are both retained; the reruns followed code-review fixes and did not change any experiment mark.

### Final follow-up after code review

The final review generalized only the new snapshot APIs to permit plastic segments that do not end on a learning checkpoint. The existing `RunPlastic` schedule check remains unchanged. Absolute checkpoint counting and segment-relative indices were added, along with non-aligned real-GPU coverage. Fail-closed review also added refractory/fire-mask padding validation and matching plastic initial-weight validation; the test fixture's padding bits were masked because real execution never sets them.

The first focused follow-up command was `gofmt -w gpu/snapshot.go gpu/snapshot_cuda.go gpu/snapshot_test.go gpu/snapshot_cuda_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu`. Its output was:

```text
ok  	github.com/random-glitch/flycraft/gpu	0.003s
```

The first non-aligned real-GPU test command was `env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 -v ./gpu -run '^TestRealCUDAPlasticSnapshotParity$'`. Its complete output was:

```text
=== RUN   TestRealCUDAPlasticSnapshotParity
--- PASS: TestRealCUDAPlasticSnapshotParity (3.05s)
PASS
ok  	github.com/random-glitch/flycraft/gpu	3.052s
```

The first follow-up software finish-line outputs were:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.003s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.007s

$ env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	1.021s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	1.067s

$ env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck
(no output)

$ gofmt -l gpu cmd/gpucheck
(no output)

$ git diff --check
(no output)
```

The first follow-up required real commands produced:

```text
$ go run ./cmd/gpucheck -steps 360
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
small: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=345.058908ms
large: neurons=170000 ordinary_links=680000 total_spikes=459 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=808.426416ms

$ go run ./cmd/gpucheck -plastic -steps 360
plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=350.013221ms

$ go run ./cmd/gpucheck -resume-check -steps 360
resume ordinary: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=1.000281594s
resume plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=939.000083ms
```

The full opt-in suite was then run with `env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 -v ./gpu`. Its complete output was:

```text
=== RUN   TestRunCUDARejectsInvalidGraph
--- PASS: TestRunCUDARejectsInvalidGraph (0.00s)
=== RUN   TestRealCUDAParity
--- PASS: TestRealCUDAParity (2.17s)
=== RUN   TestPlasticSignedCurrentWeightArrival
--- PASS: TestPlasticSignedCurrentWeightArrival (0.00s)
=== RUN   TestPlasticLearnSemantics
--- PASS: TestPlasticLearnSemantics (0.00s)
=== RUN   TestPlasticLearnRejectsUnsupportedAndOverflow
--- PASS: TestPlasticLearnRejectsUnsupportedAndOverflow (0.00s)
=== RUN   TestPlasticGraphValidation
=== RUN   TestPlasticGraphValidation/plastic_row
=== RUN   TestPlasticGraphValidation/plastic_target
=== RUN   TestPlasticGraphValidation/plastic_memory
=== RUN   TestPlasticGraphValidation/plastic_weight
=== RUN   TestPlasticGraphValidation/DAN_length
=== RUN   TestPlasticGraphValidation/DAN_target
--- PASS: TestPlasticGraphValidation (0.00s)
    --- PASS: TestPlasticGraphValidation/plastic_row (0.00s)
    --- PASS: TestPlasticGraphValidation/plastic_target (0.00s)
    --- PASS: TestPlasticGraphValidation/plastic_memory (0.00s)
    --- PASS: TestPlasticGraphValidation/plastic_weight (0.00s)
    --- PASS: TestPlasticGraphValidation/DAN_length (0.00s)
    --- PASS: TestPlasticGraphValidation/DAN_target (0.00s)
=== RUN   TestRealCUDAPlasticParity
--- PASS: TestRealCUDAPlasticParity (2.31s)
=== RUN   TestRounding
--- PASS: TestRounding (0.00s)
=== RUN   TestStateClamps
=== RUN   TestStateClamps/g_high
=== RUN   TestStateClamps/g_low
=== RUN   TestStateClamps/v_high
=== RUN   TestStateClamps/v_low
--- PASS: TestStateClamps (0.00s)
    --- PASS: TestStateClamps/g_high (0.00s)
    --- PASS: TestStateClamps/g_low (0.00s)
    --- PASS: TestStateClamps/v_high (0.00s)
    --- PASS: TestStateClamps/v_low (0.00s)
=== RUN   TestRefractoryCountdown
--- PASS: TestRefractoryCountdown (0.00s)
=== RUN   TestStimulatedAndOrdinaryFiring
--- PASS: TestStimulatedAndOrdinaryFiring (0.00s)
=== RUN   TestRNG24
--- PASS: TestRNG24 (0.00s)
=== RUN   TestExactEighteenStepArrival
--- PASS: TestExactEighteenStepArrival (0.00s)
=== RUN   TestOrdinaryStepOverflowFailsClosed
--- PASS: TestOrdinaryStepOverflowFailsClosed (0.00s)
=== RUN   TestArrivalDeltaScalingAndOverflow
=== RUN   TestArrivalDeltaScalingAndOverflow/ordinary_positive
=== RUN   TestArrivalDeltaScalingAndOverflow/ordinary_negative
=== RUN   TestArrivalDeltaScalingAndOverflow/plastic_positive
=== RUN   TestArrivalDeltaScalingAndOverflow/plastic_negative
=== RUN   TestArrivalDeltaScalingAndOverflow/ordinary_positive_boundary
=== RUN   TestArrivalDeltaScalingAndOverflow/ordinary_negative_boundary
=== RUN   TestArrivalDeltaScalingAndOverflow/ordinary_positive_overflow
=== RUN   TestArrivalDeltaScalingAndOverflow/ordinary_negative_overflow
=== RUN   TestArrivalDeltaScalingAndOverflow/plastic_sign_minimum
--- PASS: TestArrivalDeltaScalingAndOverflow (0.00s)
    --- PASS: TestArrivalDeltaScalingAndOverflow/ordinary_positive (0.00s)
    --- PASS: TestArrivalDeltaScalingAndOverflow/ordinary_negative (0.00s)
    --- PASS: TestArrivalDeltaScalingAndOverflow/plastic_positive (0.00s)
    --- PASS: TestArrivalDeltaScalingAndOverflow/plastic_negative (0.00s)
    --- PASS: TestArrivalDeltaScalingAndOverflow/ordinary_positive_boundary (0.00s)
    --- PASS: TestArrivalDeltaScalingAndOverflow/ordinary_negative_boundary (0.00s)
    --- PASS: TestArrivalDeltaScalingAndOverflow/ordinary_positive_overflow (0.00s)
    --- PASS: TestArrivalDeltaScalingAndOverflow/ordinary_negative_overflow (0.00s)
    --- PASS: TestArrivalDeltaScalingAndOverflow/plastic_sign_minimum (0.00s)
=== RUN   TestCheckedAddArrivalBoundary
=== RUN   TestCheckedAddArrivalBoundary/positive_boundary
=== RUN   TestCheckedAddArrivalBoundary/positive_overflow
=== RUN   TestCheckedAddArrivalBoundary/negative_boundary
=== RUN   TestCheckedAddArrivalBoundary/negative_overflow
--- PASS: TestCheckedAddArrivalBoundary (0.00s)
    --- PASS: TestCheckedAddArrivalBoundary/positive_boundary (0.00s)
    --- PASS: TestCheckedAddArrivalBoundary/positive_overflow (0.00s)
    --- PASS: TestCheckedAddArrivalBoundary/negative_boundary (0.00s)
    --- PASS: TestCheckedAddArrivalBoundary/negative_overflow (0.00s)
=== RUN   TestHashBlocksAndOrder
--- PASS: TestHashBlocksAndOrder (0.00s)
=== RUN   TestMalformedGraphsAndPlastic
=== RUN   TestMalformedGraphsAndPlastic/csr_length
=== RUN   TestMalformedGraphsAndPlastic/csr_start
=== RUN   TestMalformedGraphsAndPlastic/csr_decrease
=== RUN   TestMalformedGraphsAndPlastic/csr_end
=== RUN   TestMalformedGraphsAndPlastic/target
=== RUN   TestMalformedGraphsAndPlastic/groups_length
=== RUN   TestMalformedGraphsAndPlastic/group_value
--- PASS: TestMalformedGraphsAndPlastic (0.00s)
    --- PASS: TestMalformedGraphsAndPlastic/csr_length (0.00s)
    --- PASS: TestMalformedGraphsAndPlastic/csr_start (0.00s)
    --- PASS: TestMalformedGraphsAndPlastic/csr_decrease (0.00s)
    --- PASS: TestMalformedGraphsAndPlastic/csr_end (0.00s)
    --- PASS: TestMalformedGraphsAndPlastic/target (0.00s)
    --- PASS: TestMalformedGraphsAndPlastic/groups_length (0.00s)
    --- PASS: TestMalformedGraphsAndPlastic/group_value (0.00s)
=== RUN   TestQueueOverflowFailsClosed
--- PASS: TestQueueOverflowFailsClosed (0.00s)
=== RUN   TestBatchingDoesNotChangeSteps
--- PASS: TestBatchingDoesNotChangeSteps (0.00s)
=== RUN   TestRealCUDAPlasticSnapshotParity
--- PASS: TestRealCUDAPlasticSnapshotParity (2.50s)
=== RUN   TestRealCUDASnapshotParity
--- PASS: TestRealCUDASnapshotParity (2.33s)
=== RUN   TestSnapshotCompleteReferenceRoundTrip
--- PASS: TestSnapshotCompleteReferenceRoundTrip (0.00s)
=== RUN   TestSnapshotPlasticWeightsAndContinuation
--- PASS: TestSnapshotPlasticWeightsAndContinuation (0.00s)
=== RUN   TestSnapshotIdentityMismatch
--- PASS: TestSnapshotIdentityMismatch (0.00s)
=== RUN   TestSnapshotCheckpointCount
--- PASS: TestSnapshotCheckpointCount (0.00s)
=== RUN   TestSnapshotRejectsMalformedInputAtomically
=== RUN   TestSnapshotRejectsMalformedInputAtomically/truncated_header
=== RUN   TestSnapshotRejectsMalformedInputAtomically/truncated_body
=== RUN   TestSnapshotRejectsMalformedInputAtomically/trailing
=== RUN   TestSnapshotRejectsMalformedInputAtomically/magic
=== RUN   TestSnapshotRejectsMalformedInputAtomically/version
=== RUN   TestSnapshotRejectsMalformedInputAtomically/identity
=== RUN   TestSnapshotRejectsMalformedInputAtomically/dimensions
=== RUN   TestSnapshotRejectsMalformedInputAtomically/overflowing_delay
=== RUN   TestSnapshotRejectsMalformedInputAtomically/out_of_range_state
=== RUN   TestSnapshotRejectsMalformedInputAtomically/invalid_touched
=== RUN   TestSnapshotRejectsMalformedInputAtomically/invalid_delay_source
--- PASS: TestSnapshotRejectsMalformedInputAtomically (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/truncated_header (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/truncated_body (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/trailing (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/magic (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/version (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/identity (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/dimensions (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/overflowing_delay (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/out_of_range_state (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/invalid_touched (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/invalid_delay_source (0.00s)
=== RUN   TestSnapshotRejectsWrongPlasticIdentityAndWeights
--- PASS: TestSnapshotRejectsWrongPlasticIdentityAndWeights (0.00s)
PASS
ok  	github.com/random-glitch/flycraft/gpu	9.321s
```

The next command, `gofmt -w gpu/snapshot.go gpu/snapshot_cuda.go gpu/snapshot_test.go gpu/snapshot_cuda_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck`, exposed the malformed fixture's padding bits. Its complete output was:

```text
--- FAIL: TestSnapshotCompleteReferenceRoundTrip (0.00s)
    snapshot_test.go:65: snapshot fire mask has padding bit 25 set
--- FAIL: TestSnapshotPlasticWeightsAndContinuation (0.00s)
    snapshot_test.go:97: snapshot fire mask has padding bit 8 set
--- FAIL: TestSnapshotRejectsMalformedInputAtomically (0.00s)
    snapshot_test.go:213: snapshot fire mask has padding bit 25 set
FAIL
FAIL	github.com/random-glitch/flycraft/gpu	0.003s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.005s
FAIL
```

The fixture was corrected by clearing only padding bits, without changing the decoder or any equality mark. The command `gofmt -w gpu/snapshot_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck` then produced:

```text
ok  	github.com/random-glitch/flycraft/gpu	0.003s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.006s
```

The repeated non-aligned real-GPU command `env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 -v ./gpu -run '^TestRealCUDAPlasticSnapshotParity$'` produced:

```text
=== RUN   TestRealCUDAPlasticSnapshotParity
--- PASS: TestRealCUDAPlasticSnapshotParity (2.64s)
PASS
ok  	github.com/random-glitch/flycraft/gpu	2.638s
```

The final software finish-line outputs on the latest code were:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.004s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.005s

$ env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	1.019s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	1.063s

$ env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck
(no output)

$ gofmt -l gpu cmd/gpucheck
(no output)

$ git diff --check
(no output)
```

The final full opt-in suite command `env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 ./gpu` produced:

```text
ok  	github.com/random-glitch/flycraft/gpu	9.316s
```

The final required real commands on the latest code produced:

```text
$ go run ./cmd/gpucheck -steps 360
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
small: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=353.829914ms
large: neurons=170000 ordinary_links=680000 total_spikes=459 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=938.914133ms

$ go run ./cmd/gpucheck -plastic -steps 360
plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=312.478039ms

$ go run ./cmd/gpucheck -resume-check -steps 360
resume ordinary: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=1.021889226s
resume plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=956.785847ms
```

### Lead-review regressions before fixes

Lead review found two Task 64 bugs in the uncommitted implementation. First, fire-mask validation used 16 neuron bits per `uint32`, but the Go and CUDA loops checked only global positions from `N` to `len(fireMask)*16`; bits 16..31 of every word are padding, including upper bits in full words and both lower/upper bits in a final partial word. An external probe on a 20-neuron ordinary graph set bit 16 in fire-mask word 1 at byte offset `72+20*30+4`; `RestoreReference` returned nil, and `Reference.Step` hashes the full mask, so accepting it changes continuation. Second, ordinary `Reference.Snapshot` accepted a nonzero `LearnParams`, while `CUDA.RunSnapshot` restores ordinary snapshots with `LearnParams{}`. The external probe created `r.Snapshot(1, LearnParams{KDep:1})` successfully; `RestoreReference` with default parameters failed `snapshot identity mismatch`, while restore with the same nonzero parameters succeeded.

The focused regressions were added before the fixes. The command `gofmt -w gpu/snapshot_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 -v ./gpu -run '^(TestSnapshotRejectsMalformedInputAtomically|TestSnapshotRejectsOrdinaryLearningConfiguration)$'` produced this complete failing output:

```text
=== RUN   TestSnapshotRejectsMalformedInputAtomically
=== RUN   TestSnapshotRejectsMalformedInputAtomically/truncated_header
=== RUN   TestSnapshotRejectsMalformedInputAtomically/truncated_body
=== RUN   TestSnapshotRejectsMalformedInputAtomically/trailing
=== RUN   TestSnapshotRejectsMalformedInputAtomically/magic
=== RUN   TestSnapshotRejectsMalformedInputAtomically/version
=== RUN   TestSnapshotRejectsMalformedInputAtomically/identity
=== RUN   TestSnapshotRejectsMalformedInputAtomically/dimensions
=== RUN   TestSnapshotRejectsMalformedInputAtomically/overflowing_delay
=== RUN   TestSnapshotRejectsMalformedInputAtomically/out_of_range_state
=== RUN   TestSnapshotRejectsMalformedInputAtomically/invalid_refractory
=== RUN   TestSnapshotRejectsMalformedInputAtomically/padding_fire_mask
=== RUN   TestSnapshotRejectsMalformedInputAtomically/upper_padding_fire_mask
    snapshot_test.go:272: error = <nil>, want substring "padding"
=== RUN   TestSnapshotRejectsMalformedInputAtomically/invalid_touched
=== RUN   TestSnapshotRejectsMalformedInputAtomically/invalid_delay_source
=== RUN   TestSnapshotRejectsMalformedInputAtomically/upper_padding_full_words_N32
    snapshot_test.go:298: error = <nil>, want padding rejection
    snapshot_test.go:301: failed full-word padding restore changed reference state
--- FAIL: TestSnapshotRejectsMalformedInputAtomically (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/truncated_header (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/truncated_body (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/trailing (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/magic (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/version (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/identity (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/dimensions (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/overflowing_delay (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/out_of_range_state (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/invalid_refractory (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/padding_fire_mask (0.00s)
    --- FAIL: TestSnapshotRejectsMalformedInputAtomically/upper_padding_fire_mask (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/invalid_touched (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/invalid_delay_source (0.00s)
    --- FAIL: TestSnapshotRejectsMalformedInputAtomically/upper_padding_full_words_N32 (0.00s)
=== RUN   TestSnapshotRejectsOrdinaryLearningConfiguration
=== RUN   TestSnapshotRejectsOrdinaryLearningConfiguration/snapshot
    snapshot_test.go:316: Snapshot error = <nil>, want ordinary learning configuration rejection
=== RUN   TestSnapshotRejectsOrdinaryLearningConfiguration/restore
    snapshot_test.go:327: Restore error = snapshot identity mismatch, want ordinary learning configuration rejection
--- FAIL: TestSnapshotRejectsOrdinaryLearningConfiguration (0.00s)
    --- FAIL: TestSnapshotRejectsOrdinaryLearningConfiguration/snapshot (0.00s)
    --- FAIL: TestSnapshotRejectsOrdinaryLearningConfiguration/restore (0.00s)
FAIL
FAIL	github.com/random-glitch/flycraft/gpu	0.003s
FAIL
```

### Lead-review finding 3: plastic result initial weights

Lead review found that `PlasticFinal.InitialWeights` was written from the learning baseline (`state.initial`) instead of the current weights at the start of each run or resumed segment. The regression was added before the implementation fix: `TestRealCUDAPlasticParity` now uses current weights 700/450 with learning baselines 1000/500, and `TestRealCUDAPlasticSnapshotParity` expects whole-run and per-segment starting current weights while checking that snapshot initial/current fields still round-trip the learning baseline and current weights.

The focused command `gofmt -w gpu/plastic_test.go gpu/snapshot_cuda_test.go && env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 -v ./gpu -run '^(TestRealCUDAPlasticParity|TestRealCUDAPlasticSnapshotParity)$'` produced this complete failing output:

```text
=== RUN   TestRealCUDAPlasticParity
    plastic_test.go:222: initial CUDA weights = [1000 500], want [700 450]
--- FAIL: TestRealCUDAPlasticParity (1.99s)
=== RUN   TestRealCUDAPlasticSnapshotParity
    snapshot_cuda_test.go:70: uninterrupted initial current weights = [1000 500], want [700 450]
    snapshot_cuda_test.go:126: plastic segment 0 initial current weights = [1000 500], want [700 450]
    snapshot_cuda_test.go:126: plastic segment 1 initial current weights = [1000 500], want [703 450]
    snapshot_cuda_test.go:126: plastic segment 2 initial current weights = [1000 500], want [706 450]
--- FAIL: TestRealCUDAPlasticSnapshotParity (2.36s)
FAIL
FAIL	github.com/random-glitch/flycraft/gpu	4.351s
FAIL
```

### Post-review implementation and verification runs

The follow-up changed `gpu/snapshot.go`, `gpu/snapshot_cuda.go`, `gpu/snapshot_test.go`, `gpu/snapshot_cuda_test.go`, `gpu/plastic_test.go`, `gpu/engine.cu`, and `cmd/gpucheck/resume.go`. The first post-review command was `gofmt -w gpu/snapshot.go gpu/snapshot_cuda.go gpu/snapshot_test.go gpu/snapshot_cuda_test.go gpu/plastic_test.go cmd/gpucheck/resume.go && env -u FLYCRAFT_BUNDLE go test -count=1 -v ./gpu -run '^(TestSnapshotRejectsMalformedInputAtomically|TestSnapshotRejectsOrdinaryLearningConfiguration|TestSnapshotCompleteReferenceRoundTrip|TestSnapshotPlasticWeightsAndContinuation)$'`. It stopped in gofmt before running tests because an edit had left an extra brace. Its complete output was:

```text
gpu/snapshot.go:185:2: expected declaration, found 'for'
gpu/snapshot.go:268:2: expected declaration, found buffer
gpu/snapshot.go:277:2: expected declaration, found 'if'
gpu/snapshot.go:338:2: expected declaration, found 'if'
gpu/snapshot.go:361:2: expected declaration, found 'if'
gpu/snapshot.go:368:2: expected declaration, found 'if'
gpu/snapshot.go:381:2: expected declaration, found 'for'
gpu/snapshot.go:391:2: expected declaration, found 'for'
gpu/snapshot.go:441:3: expected declaration, found 'if'
```

After removing that extra brace, the same focused command produced:

```text
=== RUN   TestSnapshotCompleteReferenceRoundTrip
--- PASS: TestSnapshotCompleteReferenceRoundTrip (0.00s)
=== RUN   TestSnapshotPlasticWeightsAndContinuation
--- PASS: TestSnapshotPlasticWeightsAndContinuation (0.00s)
=== RUN   TestSnapshotRejectsMalformedInputAtomically
=== RUN   TestSnapshotRejectsMalformedInputAtomically/truncated_header
=== RUN   TestSnapshotRejectsMalformedInputAtomically/truncated_body
=== RUN   TestSnapshotRejectsMalformedInputAtomically/trailing
=== RUN   TestSnapshotRejectsMalformedInputAtomically/magic
=== RUN   TestSnapshotRejectsMalformedInputAtomically/version
=== RUN   TestSnapshotRejectsMalformedInputAtomically/identity
=== RUN   TestSnapshotRejectsMalformedInputAtomically/dimensions
=== RUN   TestSnapshotRejectsMalformedInputAtomically/overflowing_delay
=== RUN   TestSnapshotRejectsMalformedInputAtomically/out_of_range_state
=== RUN   TestSnapshotRejectsMalformedInputAtomically/invalid_refractory
=== RUN   TestSnapshotRejectsMalformedInputAtomically/padding_fire_mask
=== RUN   TestSnapshotRejectsMalformedInputAtomically/upper_padding_fire_mask
=== RUN   TestSnapshotRejectsMalformedInputAtomically/invalid_touched
=== RUN   TestSnapshotRejectsMalformedInputAtomically/invalid_delay_source
=== RUN   TestSnapshotRejectsMalformedInputAtomically/upper_padding_full_words_N32
--- PASS: TestSnapshotRejectsMalformedInputAtomically (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/truncated_header (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/truncated_body (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/trailing (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/magic (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/version (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/identity (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/dimensions (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/overflowing_delay (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/out_of_range_state (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/invalid_refractory (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/padding_fire_mask (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/upper_padding_fire_mask (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/invalid_touched (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/invalid_delay_source (0.00s)
    --- PASS: TestSnapshotRejectsMalformedInputAtomically/upper_padding_full_words_N32 (0.00s)
=== RUN   TestSnapshotRejectsOrdinaryLearningConfiguration
=== RUN   TestSnapshotRejectsOrdinaryLearningConfiguration/snapshot
=== RUN   TestSnapshotRejectsOrdinaryLearningConfiguration/restore
--- PASS: TestSnapshotRejectsOrdinaryLearningConfiguration (0.00s)
    --- PASS: TestSnapshotRejectsOrdinaryLearningConfiguration/snapshot (0.00s)
    --- PASS: TestSnapshotRejectsOrdinaryLearningConfiguration/restore (0.00s)
PASS
ok  	github.com/random-glitch/flycraft/gpu	0.002s
```

The same real plastic command used for the pre-fix finding 3 regression then produced:

```text
=== RUN   TestRealCUDAPlasticParity
--- PASS: TestRealCUDAPlasticParity (1.92s)
=== RUN   TestRealCUDAPlasticSnapshotParity
--- PASS: TestRealCUDAPlasticSnapshotParity (2.52s)
PASS
ok  	github.com/random-glitch/flycraft/gpu	4.451s
```

Direct low-level ordinary-parameter coverage was then checked with `gofmt -w gpu/snapshot_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 -v ./gpu -run '^TestSnapshotRejectsOrdinaryLearningConfiguration$'`. Its complete output was:

```text
=== RUN   TestSnapshotRejectsOrdinaryLearningConfiguration
=== RUN   TestSnapshotRejectsOrdinaryLearningConfiguration/snapshot
=== RUN   TestSnapshotRejectsOrdinaryLearningConfiguration/restore
=== RUN   TestSnapshotRejectsOrdinaryLearningConfiguration/low-level
--- PASS: TestSnapshotRejectsOrdinaryLearningConfiguration (0.00s)
    --- PASS: TestSnapshotRejectsOrdinaryLearningConfiguration/snapshot (0.00s)
    --- PASS: TestSnapshotRejectsOrdinaryLearningConfiguration/restore (0.00s)
    --- PASS: TestSnapshotRejectsOrdinaryLearningConfiguration/low-level (0.00s)
PASS
ok  	github.com/random-glitch/flycraft/gpu	0.002s
```

The final software finish-line outputs were:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.004s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.006s

$ env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	1.020s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	1.059s

$ env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck
(no output)

$ gofmt -l gpu cmd/gpucheck && git diff --check -- gpu cmd/gpucheck docs/tasks/64-gpu-resume.md
(no output)
```

The final full opt-in suite command `env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 ./gpu` produced:

```text
ok  	github.com/random-glitch/flycraft/gpu	8.998s
```

The final required real commands produced:

```text
$ go run ./cmd/gpucheck -steps 360
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
small: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=342.652152ms
large: neurons=170000 ordinary_links=680000 total_spikes=459 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=898.695399ms

$ go run ./cmd/gpucheck -plastic -steps 360
plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=326.202232ms

$ go run ./cmd/gpucheck -resume-check -steps 360
resume ordinary: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=1.037928884s
resume plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=932.37994ms
```

The final global and scoped tracked whitespace checks were `git diff --check && git diff --check -- gpu cmd/gpucheck docs/tasks/64-gpu-resume.md`; both produced no output. The scoped untracked check over every path printed by `git ls-files --others --exclude-standard gpu cmd/gpucheck docs/tasks/64-gpu-resume.md`, using `git diff --no-index --check /dev/null <path>` for each path, also produced no output.

The final GPU observation command was `nvidia-smi --query-gpu=name,memory.used,memory.total --format=csv,noheader && nvidia-smi --query-compute-apps=pid,process_name --format=csv,noheader`. Its output was:

```text
NVIDIA GeForce RTX 3060, 581 MiB, 12288 MiB
```

The compute-applications query produced no rows. Scoped implementation privacy scans found no private identifiers, bundle metadata, credentials, machine paths, or tool/model mentions. The specification scan found only its required rule and limitation wording at lines 23, 27, and 510 at scan time. Temporary-directory globs for `flycraft-gpu-*` and `flycraft-small-view-*` found no files.

### Earlier limitations and cleanup

This was engine verification only. No real bundle/FlyWire data, evolution, training, Minecraft, FPGA card, skill test, or Stage 9 completion claim was produced. Lesion and shuffle modes were not run; they are rejected explicitly. No speed pass mark was applied. No commit was made and `PLAN.md` was not edited or ticked. No task-created CUDA helper, build process, background process, GPU compute process, or temporary build/view artifact was left behind.

The final GPU observation command was `nvidia-smi --query-gpu=name,memory.used,memory.total --format=csv,noheader && nvidia-smi --query-compute-apps=pid,process_name --format=csv,noheader`. Its complete output was:

```text
NVIDIA GeForce RTX 3060, 567 MiB, 12288 MiB
```

The compute-applications query produced no rows. The final `gofmt -l gpu cmd/gpucheck`, `git diff --check`, scoped tracked check, and scoped untracked whitespace check produced no output. Scoped privacy scans of the changed implementation found no private identifiers, bundle metadata, credentials, machine paths, or tool/model mentions. The specification scan matched only its own required rule wording at line 23, not an actual private identifier or tool/model mention. Temporary-directory globs for `flycraft-gpu-*` and `flycraft-small-view-*` found no files.

### Final post-appendix checks

After the appendix was complete, `gofmt -l gpu cmd/gpucheck`, `git diff --check`, the scoped tracked check, and the scoped untracked check produced no output. The final GPU observation command was `nvidia-smi --query-gpu=name,memory.used,memory.total --format=csv,noheader && nvidia-smi --query-compute-apps=pid,process_name --format=csv,noheader`. Its output was:

```text
NVIDIA GeForce RTX 3060, 573 MiB, 12288 MiB
```

The compute-applications query produced no rows. Final implementation privacy scans found no private identifiers, bundle metadata, credentials, machine paths, or tool/model mentions. The final specification scan matched only required rule/limitation wording at lines 23, 27, and 652. Temporary-directory globs for `flycraft-gpu-*` and `flycraft-small-view-*` found no files. No commit was made and `PLAN.md` was not edited or ticked.

### Independent lead verification

The lead reviewed the final diff and reran the software finish line on the exact post-review code:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.004s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	0.006s

$ env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	1.019s
ok  	github.com/random-glitch/flycraft/cmd/gpucheck	1.059s

$ env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck && gofmt -l gpu cmd/gpucheck
(no output)
```

The global `git diff --check`, scoped tracked check, and scoped untracked `git diff --no-index --check` loop all produced no output. A temporary external review probe, whose source was not committed and whose filesystem path is intentionally omitted from this public record, confirmed both original review findings are closed:

```text
upper fire-mask padding restore error: snapshot fire mask has padding bit in word 1
ordinary configured snapshot error: ordinary snapshot does not accept a learning configuration; restore error: ordinary snapshot does not accept a learning configuration
```

The lead then ran the full opt-in suite and all three required real commands sequentially. Complete output:

```text
$ nvidia-smi --query-gpu=name,memory.used,memory.total --format=csv,noheader
NVIDIA GeForce RTX 3060, 573 MiB, 12288 MiB

$ env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 ./gpu
ok  	github.com/random-glitch/flycraft/gpu	9.001s

$ go run ./cmd/gpucheck -steps 360
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
small: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=335.265932ms
large: neurons=170000 ordinary_links=680000 total_spikes=459 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=815.611204ms

$ go run ./cmd/gpucheck -plastic -steps 360
plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=337.184886ms

$ go run ./cmd/gpucheck -resume-check -steps 360
resume ordinary: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=891.861537ms
resume plastic: neurons=601 ordinary_links=7018 plastic_links=600 total_spikes=602 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 final_mismatches=0 snapshot_mismatches=0 weight_mismatches=0 changed_weights=142 checkpoints=6 gpu="NVIDIA GeForce RTX 3060" elapsed=899.919471ms

$ nvidia-smi --query-gpu=name,memory.used,memory.total --format=csv,noheader
NVIDIA GeForce RTX 3060, 589 MiB, 12288 MiB
```

The final compute-applications query produced no rows. Elapsed times and memory observations are measurements, not speed marks. This remained synthetic/tracked-fixture engine verification only: no real bundle/FlyWire data, evolution, training, Minecraft, FPGA card, skill test, or Stage 9 completion claim was produced. `PLAN.md` was not edited or ticked.
