# Task 58: exact integer GPU engine foundation

## What and why

Implement the first ordered Stage 9 engine step: an exact integer CPU reference and a CUDA C++ engine called from Go, with 18-step delayed delivery. Prove parity on the tracked made-up small brain and a made-up 170,000-neuron local graph on the RTX 3060. This is an engine foundation, not Frankenstein evolution, learning, a real-fly result, or a Stage 9 done claim.

## Allowed files

Add files only in new `gpu/` and `cmd/gpucheck/` directories and append results to this spec. Read `brain/`, `brain/testdata/small/`, `docs/tasks/01-flysim.md`, and `probes/gpu/` for context but edit none of them. Do not edit any other package, PLAN.md, README.md, NEEDS.md, module files, go.sh, or .gitignore. Do not commit.

## Required implementation

- Follow the ordinary-link integer rules in `docs/tasks/01-flysim.md`: int64 intermediate math and rounding, V/G clamping and saturation counts, refractory countdown, rng24, group rates, 18-step arrival delay, and spike hash. Group 0 stays empty with rate zero in the explicit input fixture. Learning and plastic links are outside this first engine step and must be rejected explicitly rather than silently ignored.
- Use deterministic CSR graph/state types and a Go reference. The CUDA implementation may batch 18 steps only if every per-step result remains identical. Queue/capacity overflow, invalid graph data, CUDA errors, and timeouts must fail closed; never clamp away a mismatch or drop spikes silently.
- Go must invoke the CUDA engine without a shell and build only in a temporary directory. Default Go tests must work without CUDA/GPU; only the explicit real-GPU check requires nvcc and the RTX 3060. Use no new module or downloaded dependency.
- Fixed real check: `go run ./cmd/gpucheck -steps 360`. It must run two comparisons with fixed seed 1 and report neurons, ordinary links, total spikes, per-step/per-neuron mismatches, hash mismatches, GPU name, and elapsed time for each:
  1. Load only tracked `brain/testdata/small/` with an independent reader, apply a fixed made-up 32-group input catalogue with empty group 0 and fixed nonzero rates on made-up listed cells, and compare the public `brain.Brain` step-by-step count deltas and `Stats().Hash` against the GPU engine for all 360 steps.
  2. Compare the Go reference and GPU on a deterministic made-up 170,000-neuron, predominantly local ordinary-link graph for all 360 steps, including exact per-step spike masks/counts and final hash. Zero mismatches is required; there is no speed pass mark.
- Do not copy fixture contents into source. The command reads the tracked small fixture at runtime. The 170,000-neuron graph is generated algorithmically from fixed seed 1 and uses made-up numeric IDs only.

## Done means — fixed before implementation/tests

1. Run exactly `env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck`, `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck`, `env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck`, and `gofmt -l gpu cmd/gpucheck`; tests/vet pass and gofmt prints nothing. Run `git diff --check` and scoped untracked-file whitespace checks.
2. Unit tests cover rounding, both clamps, refractory behavior, stimulated and ordinary firing, rng24, exact 18-step arrival, hash, malformed graphs, unsupported plastic links, and queue overflow. Tests prove batching does not change per-step outputs. Real-GPU-only tests skip cleanly when CUDA is unavailable; no skip may hide the required real command result.
3. Run the fixed real command above on the RTX 3060 and append its complete observed output. Both comparisons must finish all 360 steps with zero per-step/per-neuron and hash mismatches. Record every intermediate failure and do not retry seeds or weaken parity to obtain a pass.
4. Append exact files, commands, results, failures, GPU/name/elapsed measurements, and limitations. State plainly that learning, real FlyWire data, evolution, training, Minecraft, FPGA cards, and Frankenstein skill tests were not run. Do not tick PLAN.md.

## Rules

Go plus the CUDA C++ exception already authorized in PLAN.md. No real bundle, FlyWire identifier/mapping, private address, credential, machine path, server, card, background process, planner, target picker, or motor policy. Leave no build artifact outside temporary directories and no running process.

## Observed implementation and results

Files added: `gpu/graph.go`, `gpu/reference.go`, `gpu/cuda.go`, `gpu/engine.cu`, `gpu/reference_test.go`, `gpu/cuda_test.go`, `cmd/gpucheck/main.go`, `cmd/gpucheck/catalogue.go`, `cmd/gpucheck/fixture.go`, `cmd/gpucheck/public.go`, and `cmd/gpucheck/compare.go`. This spec has only the results appendix appended. No commit was made.

### Intermediate failures retained

The first reference-test build command was `gofmt -w gpu/*.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu`. Its complete output was:

```text
# github.com/random-glitch/flycraft/gpu [github.com/random-glitch/flycraft/gpu.test]
gpu/reference_test.go:111:42: invalid operation: r.r[0] != RefractorySteps - step (mismatched types uint8 and int)
FAIL	github.com/random-glitch/flycraft/gpu [build failed]
FAIL
```

After fixing that test type error, `env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu` produced:

```text
--- FAIL: TestRefractoryCountdown (0.00s)
    gpu/reference_test.go:104: first result = {Step:0 Fired:[] Stats:{Spikes:0 Hash:14695981039346656037 GSat:0 VSat:0}}, r = 0
--- FAIL: TestStimulatedAndOrdinaryFiring (0.00s)
    gpu/reference_test.go:138: fired = [0]
--- FAIL: TestExactEighteenStepArrival (0.00s)
    gpu/reference_test.go:179: step 0 fired = []
FAIL
FAIL	github.com/random-glitch/flycraft/gpu	0.003s
```

The first invocation of the fixed real command, `go run ./cmd/gpucheck -steps 360`, failed during CUDA compilation; its complete output was:

```text
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
FAIL: nvcc build failed: <tmp>/engine.cu(50): error: no instance of overloaded function "atomicAdd" matches the argument list
            argument types are: (i64 *, i64)

<tmp>/engine.cu(64): error: no instance of overloaded function "atomicAdd" matches the argument list
            argument types are: (u64 *, unsigned long long)

<tmp>/engine.cu(67): error: no instance of overloaded function "atomicAdd" matches the argument list
            argument types are: (u64 *, unsigned long long)

<tmp>/engine.cu(77): error: no instance of overloaded function "atomicAdd" matches the argument list
            argument types are: (u64 *, unsigned long long)

<tmp>/engine.cu(80): error: no instance of overloaded function "atomicAdd" matches the argument list
            argument types are: (u64 *, unsigned long long)

<tmp>/engine.cu(92): error: no instance of overloaded function "atomicAdd" matches the argument list
            argument types are: (u64 *, unsigned long long)

6 errors detected in the compilation of "<tmp>/engine.cu".
exit status 1
```

The second identical real-command invocation, after changing the CUDA integer typedefs, failed with the remaining signed atomic error:

```text
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
FAIL: nvcc build failed: <tmp>/engine.cu(50): error: no instance of overloaded function "atomicAdd" matches the argument list
            argument types are: (i64 *, i64)

exit status 1
```

The signed arrival atomic was then made explicitly unsigned at the device boundary. No seed was changed and no parity check was weakened.

### Required final checks

Each command below was run after the implementation was complete:

```text
$ env -u FLYCRAFT_BUNDLE go test -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	0.003s
?   	github.com/random-glitch/flycraft/cmd/gpucheck	[no test files]

$ env -u FLYCRAFT_BUNDLE go test -race -count=1 ./gpu ./cmd/gpucheck
ok  	github.com/random-glitch/flycraft/gpu	1.014s
?   	github.com/random-glitch/flycraft/cmd/gpucheck	[no test files]

$ env -u FLYCRAFT_BUNDLE go vet ./gpu ./cmd/gpucheck
(no output)

$ gofmt -l gpu cmd/gpucheck
(no output)

$ git diff --check
(no output)
```

The scoped untracked-file whitespace check was run over every path printed by `git ls-files --others --exclude-standard gpu cmd/gpucheck docs/tasks/58-gpu-engine.md`, using `git diff --no-index --check /dev/null <path>` for each path and failing on any diagnostic or status greater than one. Its complete output was empty. The same scoped check is rerun after this appendix; its final result is also empty.

The opt-in real-CUDA unit test was also run explicitly:

```text
$ env -u FLYCRAFT_BUNDLE FLYCRAFT_GPU_TEST=1 go test -count=1 ./gpu -run '^TestRealCUDAParity$'
ok  	github.com/random-glitch/flycraft/gpu	1.587s
```

Default tests skip that opt-in test unless `FLYCRAFT_GPU_TEST` is set; the required real command does not skip or hide a CUDA failure.

### Fixed real RTX 3060 run

The final invocation of the exact required command `go run ./cmd/gpucheck -steps 360` completed both comparisons for all 360 steps with fixed seed 1. Its complete observed output was:

```text
seed=1 steps=360
small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
small: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=360.223278ms
large: neurons=170000 ordinary_links=680000 total_spikes=459 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=919.327905ms
```

The large graph was generated algorithmically from seed 1 with 170,000 made-up numeric neuron IDs and 680,000 predominantly local ordinary links. Elapsed times are observations, not speed pass marks. The CUDA engine uses one step per launch; the Go `RunBatched` tests compare chunks of 1, 7, 18, and 64 steps per-step.

### Limitations

The tracked small fixture contains 600 plastic links. Plastic learning is rejected by graph validation, not ignored. To perform the required ordinary-link comparison, the independent reader detects those links and the command makes a temporary ordinary-link projection of the same tracked fixture, zeroing only the temporary plastic pointer/metadata/weight tables before calling public `brain.Load`; the GPU receives the corresponding ordinary-only graph. This is not a full plastic-fixture or learning comparison.

Learning, real FlyWire data, evolution, training, Minecraft, FPGA cards, and Frankenstein skill tests were not run. No real bundle, server, card, or Stage 9 completion claim is made. `PLAN.md` was not ticked. No CUDA helper or build process or build artifact was left by this task.

### Lead verification

- Lead independently reran the required normal and race tests for `./gpu ./cmd/gpucheck`, vet, gofmt, diff, and scoped untracked-file whitespace checks; all passed. The scoped privacy review found no private data or tool/path mention.
- Lead reran the same fixed real command `go run ./cmd/gpucheck -steps 360` once, without changing the seed, graph, projection, or pass marks. Its complete output was:

  ```text
  seed=1 steps=360
  small fixture: neurons=601 ordinary_links=7018 fixture_plastic_links=600 ordinary_projection=true
  small: neurons=601 ordinary_links=7018 total_spikes=558 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=342.574775ms
  large: neurons=170000 ordinary_links=680000 total_spikes=459 per_step_mismatches=0 per_neuron_mismatches=0 hash_mismatches=0 gpu="NVIDIA GeForce RTX 3060" elapsed=823.651721ms
  ```

- This verifies only the explicitly reported ordinary-link projection and generated ordinary-link graph. It is not full plastic-fixture or learning parity. No additional activity or speed pass mark was introduced after the run. `nvidia-smi` showed no remaining GPU process.
