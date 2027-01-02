package flybody

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"
	"time"

	"github.com/Tnze/go-mc/level"
	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
	"github.com/random-glitch/flycraft/senses"
	worldpkg "github.com/random-glitch/flycraft/world"
)

const (
	integrationSeed  = uint32(42)
	integrationSteps = 20

	madeUpCellA uint32 = 1
	madeUpCellB uint32 = 2
	madeUpCellC uint32 = 3
	madeUpCellD uint32 = 4
	madeUpCellE uint32 = 5
	madeUpCellF uint32 = 6
	madeUpCellG uint32 = 7
	madeUpCellH uint32 = 8
)

type integrationFlyd struct {
	command *exec.Cmd
	done    chan error
	address string
}

func scriptedTestMotorTranslator(response flyclient.Response, yaw float64) (body.Input, error) {
	forward := 0.0
	if len(response.Counts) != 0 && response.Counts[0]%4 == 0 {
		forward = 1
	}
	return body.Input{Forward: forward, Yaw: yaw}, nil
}

func buildIntegrationFlyd(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "flyd")
	build := exec.Command("go", "build", "-o", binary, "./cmd/flyd")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build flyd: %v\n%s", err, output)
	}
	return binary
}

func startIntegrationFlyd(t *testing.T, binary string) *integrationFlyd {
	t.Helper()
	command := exec.Command(binary,
		"-brain", "sim", "-bundle", filepath.Join("brain", "testdata", "small"),
		"-listen", "127.0.0.1:0", "-steps", "20", "-tick-budget", "1h",
	)
	command.Dir = ".."
	stderr, err := command.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	process := &integrationFlyd{command: command, done: make(chan error, 1)}
	go func() { process.done <- command.Wait() }()
	lines := make(chan string)
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	pattern := regexp.MustCompile(`flyd listening on ([^ ]+)`)
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatalf("flyd exited before listening: %v", <-process.done)
			}
			if match := pattern.FindStringSubmatch(line); len(match) == 2 {
				process.address = match[1]
				return process
			}
		case err := <-process.done:
			t.Fatalf("flyd exited before listening: %v", err)
		case <-timer.C:
			_ = command.Process.Kill()
			<-process.done
			t.Fatal("timed out waiting for flyd")
		}
	}
}

func stopIntegrationFlyd(t *testing.T, process *integrationFlyd) {
	t.Helper()
	if process == nil || process.command == nil || process.command.Process == nil {
		return
	}
	_ = process.command.Process.Signal(os.Interrupt)
	select {
	case <-process.done:
	case <-time.After(5 * time.Second):
		_ = process.command.Process.Kill()
		<-process.done
		t.Fatal("flyd did not stop")
	}
}

func newIntegrationWorld(t *testing.T) *worldpkg.World {
	t.Helper()
	world := worldpkg.New(-64)
	world.SetColumn(0, 0, level.EmptyChunk(24))
	stone := testBlockState(t, "stone")
	for x := -8; x <= 8; x++ {
		for z := -8; z <= 8; z++ {
			world.SetState(x, -64, z, stone)
		}
	}
	return world
}

func integrationMapper(t *testing.T) *ChannelMapper {
	t.Helper()
	var appetites AppetiteTable
	appetites[senses.Food] = 2
	appetites[senses.Danger] = 1.5
	mapper, err := NewChannelMapper(appetites, []Channel{
		{Kind: senses.Food, Side: SideLeft, Signal: SignalSight, Group: 1, Gain: 20},
		{Kind: senses.Food, Side: SideRight, Signal: SignalSight, Group: 2, Gain: 30},
		{Kind: senses.Danger, Side: SideLeft, Signal: SignalLooming, Group: 3, Gain: 40},
		{Kind: senses.Danger, Side: SideRight, Signal: SignalLooming, Group: 4, Gain: 50},
		{Kind: senses.Food, Side: SideLeft, Signal: SignalTouch, Group: 5, Gain: 10},
		{Kind: senses.Food, Side: SideRight, Signal: SignalTouch, Group: 6, Gain: 10},
	})
	if err != nil {
		t.Fatal(err)
	}
	return mapper
}

func normalizedJSON(t *testing.T, value any) any {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var normalized any
	if err := json.Unmarshal(raw, &normalized); err != nil {
		t.Fatal(err)
	}
	return normalized
}

func comparableIntegrationResponse(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	var response map[string]any
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatal(err)
	}
	delete(response, "duration_ms")
	delete(response, "late")
	delete(response, "late_ticks")
	return response
}

func expectedIntegrationExtras(result Result) map[string]any {
	return map[string]any{
		"position": []float64{result.Position[0], result.Position[1], result.Position[2]},
		"keys": map[string]any{
			"forward": result.Keys.Forward,
			"left":    result.Keys.Left,
			"jump":    result.Keys.Jump,
			"sprint":  result.Keys.Sprint,
			"yaw":     result.Keys.Yaw,
		},
	}
}

func TestRealFlydOfflineLoop(t *testing.T) {
	binary := buildIntegrationFlyd(t)
	process := startIntegrationFlyd(t, binary)
	defer func() {
		if process != nil {
			stopIntegrationFlyd(t, process)
		}
	}()
	groups := make([][]uint32, flyclient.MaxGroups)
	groups[1] = []uint32{madeUpCellA}
	groups[2] = []uint32{madeUpCellB}
	groups[3] = []uint32{madeUpCellC}
	groups[4] = []uint32{madeUpCellD}
	groups[5] = []uint32{madeUpCellE}
	groups[6] = []uint32{madeUpCellF}
	readout := []uint32{madeUpCellG, madeUpCellH}
	config := flyclient.Config{
		Seed: integrationSeed, Groups: groups, Readout: readout,
		Steps: integrationSteps, Timeout: 10 * time.Second,
	}
	client, err := Connect(context.Background(), process.address, config)
	if err != nil {
		t.Fatal(err)
	}
	clientClosed := false
	defer func() {
		if !clientClosed {
			_ = client.Close()
		}
	}()
	world := newIntegrationWorld(t)
	mover := &body.Mover{Pos: [3]float64{0.5, -63, 0.5}, OnGround: true}
	path := filepath.Join(t.TempDir(), "life.jsonl.gz")
	writer, err := record.Create(path, record.Header{
		Seed: integrationSeed, Brain: "software", StepsPerTick: integrationSteps,
		InputGroups: flyclient.MaxGroups, ReadoutCells: len(readout),
		Groups: groups, Readout: readout,
		Notes: "offline synthetic frames with made-up cell fixtures",
	})
	if err != nil {
		t.Fatal(err)
	}
	writerClosed := false
	defer func() {
		if !writerClosed {
			_ = writer.Close()
		}
	}()
	loop, err := New(Config{
		World: world, Brain: client, Recorder: writer, Mover: mover,
		Channels: integrationMapper(t), Translate: scriptedTestMotorTranslator,
		Steps: integrationSteps,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	results := make([]Result, 20)
	for index := range results {
		frame := Frame{
			Input: senses.Input{
				Feet: mover.Pos, EyeHeight: 1.62, Yaw: 0,
				Entities: []senses.Entity{
					{ID: 101, Kind: "minecraft:cow", Position: [3]float64{2, -63, 5}},
					{ID: 102, Kind: "minecraft:creeper", Position: [3]float64{-2, -63, 8 - float64(index)/10}},
				},
			},
			Learn: index%6 == 0, Forget: index == 10, NewLife: index == 0,
		}
		result, err := loop.Tick(ctx, frame)
		if err != nil {
			t.Fatalf("tick %d: %v", index+1, err)
		}
		if len(result.Input.Strengths) != flyclient.MaxGroups || result.Input.Strengths[0] != 0 {
			t.Fatalf("tick %d invalid group-0 input: %+v", index+1, result.Input)
		}
		results[index] = result
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	clientClosed = true
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	writerClosed = true
	if writer.Lost() != 0 {
		t.Fatalf("writer lost %d ticks", writer.Lost())
	}
	stopIntegrationFlyd(t, process)
	process = nil
	recording, err := record.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if recording.Cut || recording.Lost != 0 || len(recording.Ticks) != 20 {
		t.Fatalf("recording cut/lost/ticks = %v/%d/%d", recording.Cut, recording.Lost, len(recording.Ticks))
	}
	mismatches := 0
	for index, tick := range recording.Ticks {
		expected := results[index]
		if !reflect.DeepEqual(normalizedJSON(t, expected.Input), normalizedJSON(t, tick.Input)) {
			mismatches++
			t.Logf("recorded input mismatch at tick %d", index+1)
		}
		expectedRaw, err := expected.Response.Encoded()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(expectedRaw, tick.Response) {
			mismatches++
			t.Logf("recorded response mismatch at tick %d", index+1)
		}
		expectedExtras := expectedIntegrationExtras(expected)
		for _, key := range []string{"position", "keys"} {
			if !reflect.DeepEqual(normalizedJSON(t, expectedExtras[key]), normalizedJSON(t, tick.Extras[key])) {
				mismatches++
				t.Logf("recorded %s mismatch at tick %d", key, index+1)
			}
		}
	}
	replayProcess := startIntegrationFlyd(t, binary)
	defer func() {
		if replayProcess != nil {
			stopIntegrationFlyd(t, replayProcess)
		}
	}()
	replayClient, err := Connect(context.Background(), replayProcess.address, flyclient.Config{
		Seed: recording.Header.Seed, Groups: recording.Header.Groups,
		Readout: recording.Header.Readout, Steps: recording.Header.StepsPerTick,
		Timeout: 10 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	replayClosed := false
	defer func() {
		if !replayClosed {
			_ = replayClient.Close()
		}
	}()
	for index, tick := range recording.Ticks {
		expectedRequest, err := flyclient.NewRequest(tick.Input)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(expectedRequest, tick.Request) {
			mismatches++
			t.Logf("wire request mismatch at tick %d", index+1)
		}
		actual, err := replayClient.TickRequest(ctx, tick.Request)
		if err != nil {
			t.Fatalf("replay tick %d: %v", index+1, err)
		}
		actualRaw, err := actual.Encoded()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(
			comparableIntegrationResponse(t, tick.Response),
			comparableIntegrationResponse(t, actualRaw),
		) {
			mismatches++
			t.Logf("replayed response mismatch at tick %d", index+1)
		}
	}
	if err := replayClient.Close(); err != nil {
		t.Fatal(err)
	}
	replayClosed = true
	stopIntegrationFlyd(t, replayProcess)
	replayProcess = nil
	if mismatches != 0 {
		t.Fatalf("integration mismatches: %d", mismatches)
	}
}
