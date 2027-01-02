package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/player"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	duration := flag.Duration("for", 2*time.Minute, "how long to walk")
	seed := flag.Int64("seed", time.Now().UnixNano(), "seed for the random choices")
	serverFlag := flag.String("server", "", "server address (overrides FLYCRAFT_SERVER and the config file)")
	flag.Parse()
	fmt.Printf("seed %d\n", *seed)

	addr, err := serverAddress(*serverFlag)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()
	session, err := player.Join(ctx, addr, playerName())
	if err != nil {
		return fmt.Errorf("join: %w", err)
	}

	w := walker{
		rng:    rand.New(rand.NewPCG(uint64(*seed), uint64(*seed)+1)),
		cancel: cancel,
	}
	w.nextChoice = time.Now()
	w.nextStand = w.nextChoice.Add(time.Duration(10+w.rng.IntN(20)) * time.Second)
	started := time.Now()
	runErr := session.Run(ctx, w.keys)
	final := session.Status()
	w.reportCorrections(final)
	w.summary(final, time.Since(started))
	if runErr != nil {
		return runErr
	}
	if final.Corrections != 0 {
		return fmt.Errorf("walkabout: %d corrections", final.Corrections)
	}
	return nil
}

func serverAddress(flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}
	if value := os.Getenv("FLYCRAFT_SERVER"); value != "" {
		return value, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	data, err := os.ReadFile(filepath.Join(home, ".config", "flycraft", "server"))
	if err != nil {
		return "", fmt.Errorf("read server config: %w", err)
	}
	line, _, _ := strings.Cut(string(data), "\n")
	addr := strings.TrimSpace(line)
	if addr == "" {
		return "", fmt.Errorf("server config has no address")
	}
	return addr, nil
}

func playerName() string {
	if name := os.Getenv("FLYCRAFT_NAME"); name != "" {
		return name
	}
	if name := os.Getenv("USER"); name != "" {
		return name
	}
	return "walkabout"
}

type walker struct {
	rng    *rand.Rand
	cancel context.CancelFunc

	yaw        float64
	sprint     bool
	forward    float64
	nextChoice time.Time
	nextStand  time.Time
	standUntil time.Time
	stuck      int

	lastY     float64
	haveLastY bool
	falling   int
	waterJump bool

	lastPos     [3]float64
	haveLastPos bool
	blocks      float64
	lastKeys    player.Keys
	corrections int

	nextTick    time.Time
	latestStart time.Duration
	ticks       int
}

func (w *walker) reportCorrections(status player.Status) bool {
	if status.Corrections <= w.corrections {
		return false
	}
	for range status.Corrections - w.corrections {
		before := w.lastPos
		if !w.haveLastPos {
			before = status.Pos
		}
		fmt.Printf("correction tick %d: before %v server %v keys %+v\n", status.Ticks, before, status.Pos, w.lastKeys)
	}
	w.corrections = status.Corrections
	return true
}

func (w *walker) keys(status player.Status) player.Keys {
	now := time.Now()
	w.ticks++
	if w.nextTick.IsZero() {
		w.nextTick = now
	} else {
		if delay := now.Sub(w.nextTick); delay > w.latestStart {
			w.latestStart = delay
		}
		w.nextTick = w.nextTick.Add(50 * time.Millisecond)
		if now.Sub(w.nextTick) > 500*time.Millisecond {
			w.nextTick = now
		}
	}

	newCorrection := w.reportCorrections(status)
	if newCorrection {
		w.cancel()
	}
	if w.haveLastPos && !newCorrection {
		dx := status.Pos[0] - w.lastPos[0]
		dy := status.Pos[1] - w.lastPos[1]
		dz := status.Pos[2] - w.lastPos[2]
		w.blocks += math.Sqrt(dx*dx + dy*dy + dz*dz)
	}
	w.lastPos, w.haveLastPos = status.Pos, true

	if !now.Before(w.nextChoice) {
		w.yaw = w.rng.Float64() * 360
		w.sprint = w.rng.IntN(2) == 0
		w.nextChoice = now.Add(time.Duration(1+w.rng.IntN(4)) * time.Second)
	}
	if now.Before(w.standUntil) {
		w.forward = 0
	} else {
		if !now.Before(w.nextStand) {
			w.standUntil = now.Add(2 * time.Second)
			w.nextStand = now.Add(time.Duration(10+w.rng.IntN(20)) * time.Second)
			w.forward = 0
		} else {
			w.forward = 1
		}
	}

	dropping := w.haveLastY && status.Pos[1] < w.lastY-1e-6
	if dropping {
		w.falling++
	} else {
		w.falling = 0
	}
	w.lastY, w.haveLastY = status.Pos[1], true
	if w.falling >= 10 {
		w.waterJump = true
	}
	if w.waterJump && !dropping {
		w.waterJump = false
		w.falling = 0
	}

	jump := status.HitWall || w.waterJump
	if status.HitWall {
		w.stuck++
	} else {
		w.stuck = 0
	}
	if w.stuck >= 20 {
		w.yaw += 90 + w.rng.Float64()*90
		w.stuck = 0
		w.nextChoice = now.Add(time.Second)
	}

	keys := player.Keys{Input: body.Input{
		Forward: w.forward, Jump: jump, Sprint: w.sprint, Yaw: w.yaw,
	}}
	w.lastKeys = keys
	return keys
}

func (w *walker) summary(status player.Status, elapsed time.Duration) {
	fmt.Printf("minutes %.3f\n", elapsed.Minutes())
	fmt.Printf("blocks walked %.3f\n", w.blocks)
	fmt.Printf("corrections %d\n", status.Corrections)
	fmt.Printf("deaths %d\n", status.Deaths)
	fmt.Printf("ticks run %d\n", w.ticks)
	fmt.Printf("latest any tick started %s\n", w.latestStart)
}
