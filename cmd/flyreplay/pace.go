package main

import (
	"context"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
)

const (
	defaultPaceRate   = 20.0
	paceLatencyBudget = 50 * time.Millisecond
	pacePassPercent   = 99
)

type paceClient interface {
	TickRequest(context.Context, flyclient.Request) (flyclient.Response, error)
	Close() error
}

type paceConnect func(context.Context, string, flyclient.Config) (paceClient, error)

type paceDependencies struct {
	connect paceConnect
	now     func() time.Time
	sleep   func(time.Duration)
}

type paceStats struct {
	TicksSent        int
	Rate             float64
	WithinBudget     int
	Median           time.Duration
	P99              time.Duration
	Worst            time.Duration
	ServerLate       int
	ScheduleOverruns int
	latencies        []time.Duration
}

func pace(path, address string, rate float64, output io.Writer) (int, error) {
	return paceWithDependencies(path, address, rate, output, paceDependencies{
		connect: func(ctx context.Context, address string, config flyclient.Config) (paceClient, error) {
			return flyclient.Connect(ctx, address, config)
		},
		now:   time.Now,
		sleep: time.Sleep,
	})
}

func paceWithDependencies(path, address string, rate float64, output io.Writer, dependencies paceDependencies) (int, error) {
	if !validPaceRate(rate) {
		return 2, fmt.Errorf("rate must be a finite positive number, got %v", rate)
	}
	recording, err := record.Read(path)
	if err != nil {
		return 2, err
	}
	if err := validatePaceRecording(recording); err != nil {
		return 2, err
	}
	if dependencies.connect == nil {
		return 2, fmt.Errorf("pace connector is not configured")
	}
	if dependencies.now == nil {
		dependencies.now = time.Now
	}
	if dependencies.sleep == nil {
		dependencies.sleep = time.Sleep
	}
	client, err := dependencies.connect(context.Background(), address, flyclient.Config{
		Seed: recording.Header.Seed, Groups: recording.Header.Groups,
		Readout: recording.Header.Readout, Steps: recording.Header.StepsPerTick,
		Timeout: 30 * time.Second,
	})
	if err != nil {
		return 2, err
	}
	if client == nil {
		return 2, fmt.Errorf("pace connector returned no client")
	}
	defer client.Close()
	stats, err := runPace(recording, client, rate, dependencies.now, dependencies.sleep)
	if err != nil {
		return 2, err
	}
	printPaceStats(output, stats)
	return paceExitCode(stats), nil
}

func validatePaceRecording(recording *record.Recording) error {
	if recording == nil {
		return fmt.Errorf("recording has no complete header")
	}
	if recording.Cut {
		return fmt.Errorf("recording is cut; replay is incomplete")
	}
	if recording.Lost != 0 {
		return fmt.Errorf("recording has %d lost ticks; replay is incomplete", recording.Lost)
	}
	if recording.Header.Format == "" {
		return fmt.Errorf("recording has no complete header")
	}
	for index, tick := range recording.Ticks {
		if tick.Lost != 0 {
			return fmt.Errorf("recording has %d lost ticks at tick %d; replay is incomplete", tick.Lost, index+1)
		}
	}
	return nil
}

func validPaceRate(rate float64) bool {
	return rate > 0 && !math.IsNaN(rate) && !math.IsInf(rate, 0)
}

func parsePaceArgs(args []string) (string, string, float64, error) {
	var path, address string
	rate := defaultPaceRate
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "-addr" || argument == "--addr":
			if index+1 >= len(args) {
				return "", "", 0, fmt.Errorf("%s needs a value", argument)
			}
			index++
			address = args[index]
		case strings.HasPrefix(argument, "-addr="):
			address = strings.TrimPrefix(argument, "-addr=")
		case strings.HasPrefix(argument, "--addr="):
			address = strings.TrimPrefix(argument, "--addr=")
		case argument == "-rate" || argument == "--rate":
			if index+1 >= len(args) {
				return "", "", 0, fmt.Errorf("%s needs a value", argument)
			}
			index++
			parsed, err := parsePaceRate(args[index])
			if err != nil {
				return "", "", 0, err
			}
			rate = parsed
		case strings.HasPrefix(argument, "-rate="):
			parsed, err := parsePaceRate(strings.TrimPrefix(argument, "-rate="))
			if err != nil {
				return "", "", 0, err
			}
			rate = parsed
		case strings.HasPrefix(argument, "--rate="):
			parsed, err := parsePaceRate(strings.TrimPrefix(argument, "--rate="))
			if err != nil {
				return "", "", 0, err
			}
			rate = parsed
		case strings.HasPrefix(argument, "-"):
			return "", "", 0, fmt.Errorf("unknown pace option %q", argument)
		case path == "":
			path = argument
		default:
			return "", "", 0, fmt.Errorf("unexpected argument %q", argument)
		}
	}
	if path == "" || address == "" {
		return "", "", 0, fmt.Errorf("usage: flyreplay pace FILE -addr HOST:PORT [-rate TICKS_PER_SECOND]")
	}
	if !validPaceRate(rate) {
		return "", "", 0, fmt.Errorf("rate must be a finite positive number, got %v", rate)
	}
	return path, address, rate, nil
}

func parsePaceRate(value string) (float64, error) {
	rate, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid rate %q: %w", value, err)
	}
	if !validPaceRate(rate) {
		return 0, fmt.Errorf("rate must be a finite positive number, got %v", rate)
	}
	return rate, nil
}

func runPace(recording *record.Recording, client paceClient, rate float64, now func() time.Time, sleep func(time.Duration)) (paceStats, error) {
	stats := paceStats{Rate: rate}
	if recording == nil {
		return stats, fmt.Errorf("recording has no complete header")
	}
	if !validPaceRate(rate) {
		return stats, fmt.Errorf("rate must be a finite positive number, got %v", rate)
	}
	if client == nil {
		return stats, fmt.Errorf("pace client is not configured")
	}
	if now == nil {
		now = time.Now
	}
	if sleep == nil {
		sleep = time.Sleep
	}
	stats.latencies = make([]time.Duration, 0, len(recording.Ticks))
	start := now()
	for index, tick := range recording.Ticks {
		target := start.Add(paceScheduleOffset(index, rate))
		sendAt := start
		if index > 0 {
			sendAt = now()
			if sendAt.Before(target) {
				sleep(target.Sub(sendAt))
				sendAt = now()
			}
		}
		if sendAt.After(target) {
			stats.ScheduleOverruns++
		}
		requestStarted := sendAt
		stats.TicksSent++
		response, err := client.TickRequest(context.Background(), tick.Request)
		if err != nil {
			return stats, fmt.Errorf("pace tick %d: %w", index+1, err)
		}
		latency := now().Sub(requestStarted)
		if latency < 0 {
			return stats, fmt.Errorf("pace tick %d: clock moved backwards", index+1)
		}
		stats.latencies = append(stats.latencies, latency)
		if latency <= paceLatencyBudget {
			stats.WithinBudget++
		}
		if response.Late {
			stats.ServerLate++
		}
	}
	stats.setPercentiles()
	return stats, nil
}

func paceScheduleOffset(index int, rate float64) time.Duration {
	return time.Duration(float64(index) / rate * float64(time.Second))
}

func (stats *paceStats) setPercentiles() {
	if len(stats.latencies) == 0 {
		return
	}
	sorted := append([]time.Duration(nil), stats.latencies...)
	sort.Slice(sorted, func(left, right int) bool { return sorted[left] < sorted[right] })
	stats.Median = nearestRankDuration(sorted, 0.50)
	stats.P99 = nearestRankDuration(sorted, 0.99)
	stats.Worst = sorted[len(sorted)-1]
}

func nearestRankDuration(sorted []time.Duration, percentile float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	index := int(math.Ceil(percentile*float64(len(sorted)))) - 1
	if index < 0 {
		index = 0
	}
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	return sorted[index]
}

func (stats paceStats) passed() bool {
	answers := len(stats.latencies)
	if answers == 0 {
		return false
	}
	return int64(stats.WithinBudget)*100 >= int64(pacePassPercent)*int64(answers)
}

func paceExitCode(stats paceStats) int {
	if stats.passed() {
		return 0
	}
	return 1
}

func printPaceStats(output io.Writer, stats paceStats) {
	percentage := 0.0
	if stats.TicksSent != 0 {
		percentage = 100 * float64(stats.WithinBudget) / float64(stats.TicksSent)
	}
	fmt.Fprintf(output, "ticks sent: %d\n", stats.TicksSent)
	fmt.Fprintf(output, "requested rate: %s ticks/s\n", strconv.FormatFloat(stats.Rate, 'g', -1, 64))
	fmt.Fprintf(output, "within budget (<= 50ms): %d/%d (%.3f%%)\n", stats.WithinBudget, stats.TicksSent, percentage)
	fmt.Fprintf(output, "median request latency: %s\n", stats.Median)
	fmt.Fprintf(output, "p99 request latency: %s\n", stats.P99)
	fmt.Fprintf(output, "worst request latency: %s\n", stats.Worst)
	fmt.Fprintf(output, "server-reported late answers: %d\n", stats.ServerLate)
	fmt.Fprintf(output, "schedule overruns: %d\n", stats.ScheduleOverruns)
}
