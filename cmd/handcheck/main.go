// Command handcheck joins the test server as flycheck (an operator) and
// proves the hands work, judging every step by what the server says: its
// block, inventory, entity and food messages. It prints one line per step
// and exits 1 if any step fails, the server kicks us, or the server corrects
// our position. It cleans up what it placed or summoned.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/player"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() (retErr error) {
	serverFlag := flag.String("server", "", "server address (overrides FLYCRAFT_SERVER and the config file)")
	flag.Parse()

	addr, err := serverAddress(*serverFlag)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	session, err := player.Join(ctx, addr, "flycheck")
	if err != nil {
		cancel()
		return fmt.Errorf("join: %w", err)
	}

	c := &checker{session: session, ctrl: &controller{}, ownDrops: make(map[int32]string)}
	go func() {
		c.run.set(session.Run(ctx, c.ctrl.keys))
	}()
	defer func() {
		cleanupErr := c.cleanup()
		if cleanupErr != nil {
			fmt.Printf("cleanup: FAIL: %v\n", cleanupErr)
			retErr = errors.Join(retErr, fmt.Errorf("cleanup: %w", cleanupErr))
		} else {
			fmt.Printf("cleanup: ok\n")
		}
		cancel()
	}()
	if err := c.waitReady(30 * time.Second); err != nil {
		return err
	}
	if err := c.waitGround(15 * time.Second); err != nil {
		return err
	}
	if err := c.setup(); err != nil {
		return err
	}

	steps := []struct {
		name string
		fn   func() error
	}{
		{"dig dirt by hand, pick it up", c.stepDigDirt},
		{"dig stone with a wooden pickaxe, hold cobblestone", c.stepDigStone},
		{"hit a cow until it dies", c.stepHitCow},
		{"get hungry, eat bread, food rises", c.stepEat},
		{"from logs: planks, table, place it, sticks, pickaxe", c.stepCraftChain},
		{"dig, stop half way, block still there", c.stepCancelDig},
	}
	failed := 0
	for i, st := range steps {
		before := c.corrections()
		err := st.fn()
		if err == nil && c.corrections() > before {
			err = fmt.Errorf("server corrected our position %d times", c.corrections()-before)
		}
		if err == nil && c.kicked() {
			err = fmt.Errorf("server kicked us: %s", c.session.Status().KickReason)
		}
		if err != nil {
			fmt.Printf("step %d: %s: FAIL: %v\n", i+1, st.name, err)
			if runErr := c.run.error(); runErr != nil {
				fmt.Printf("run: %v; server: %s\n", runErr, c.session.Status().KickReason)
			}
			failed++
		} else {
			fmt.Printf("step %d: %s: ok\n", i+1, st.name)
		}
	}

	if failed > 0 {
		return fmt.Errorf("handcheck: %d of %d steps failed", failed, len(steps))
	}
	fmt.Printf("handcheck: all %d steps passed\n", len(steps))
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

// controller steers the player toward a target while Run ticks. With no
// target set it stands still.
type controller struct {
	mu         sync.Mutex
	target     [3]float64
	haveTarget bool
	stopDist   float64 // walk until this close to the target
	lastYaw    float64 // last yaw sent, so clearing the target does not snap
}

func (c *controller) setTarget(p [3]float64, stopDist float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.target, c.haveTarget, c.stopDist = p, true, stopDist
}

func (c *controller) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.haveTarget = false
}

func (c *controller) keys(status player.Status) player.Keys {
	c.mu.Lock()
	target, ok, stopDist, lastYaw := c.target, c.haveTarget, c.stopDist, c.lastYaw
	c.mu.Unlock()
	if !ok {
		// Keep the last yaw: zero here snaps the sent yaw ~180 degrees in one
		// tick and the server kicks for rotating too fast.
		return player.Keys{Input: body.Input{Yaw: lastYaw}}
	}
	dx := target[0] - status.Pos[0]
	dz := target[2] - status.Pos[2]
	// Always report the yaw toward the target, even when stopped: returning
	// zero here snaps the sent yaw ~180 degrees in one tick and the server
	// kicks for rotating too fast.
	yaw := math.Atan2(-dx, dz) * 180 / math.Pi
	c.mu.Lock()
	c.lastYaw = yaw
	c.mu.Unlock()
	if math.Hypot(dx, dz) < stopDist {
		return player.Keys{Input: body.Input{Yaw: yaw}}
	}
	return player.Keys{Input: body.Input{Forward: 1, Jump: status.HitWall, Yaw: yaw}}
}

// runState records when Run returns, so a kick is noticed even while a step
// is waiting on something else.
type runState struct {
	mu       sync.Mutex
	returned bool
	err      error
}

func (r *runState) set(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.returned, r.err = true, err
}

func (r *runState) kicked() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.returned
}

func (r *runState) error() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.err
}

type checker struct {
	session *player.Session
	ctrl    *controller
	run     runState
	base    [3]int // the block the player stands on, from the spawn point

	testRegion      blockRegion
	original        map[[3]int]int
	initialEntities map[string]bool
	ownDrops        map[int32]string
	cowUUID         string
	cowTag          string
	cowID           int32
	cowSummoned     bool
}

type blockRegion struct {
	min [3]int
	max [3]int
}

func (r blockRegion) positions() [][3]int {
	var positions [][3]int
	for x := r.min[0]; x <= r.max[0]; x++ {
		for y := r.min[1]; y <= r.max[1]; y++ {
			for z := r.min[2]; z <= r.max[2]; z++ {
				positions = append(positions, [3]int{x, y, z})
			}
		}
	}
	return positions
}

func fillCommand(region blockRegion, block string) string {
	return fmt.Sprintf("fill %d %d %d %d %d %d %s replace",
		region.min[0], region.min[1], region.min[2], region.max[0], region.max[1], region.max[2], block)
}

func (c *checker) command(cmd string) error {
	if c.kicked() {
		return fmt.Errorf("connection closed: %v; server: %s", c.run.error(), c.session.Status().KickReason)
	}
	return c.session.Command(cmd)
}

func (c *checker) corrections() int { return c.session.Status().Corrections }

func (c *checker) kicked() bool { return c.run.kicked() }

func (c *checker) snapshotRegion(region blockRegion) (map[[3]int]int, error) {
	states := make(map[[3]int]int)
	for _, p := range region.positions() {
		state, ok := c.session.BlockAt(p[0], p[1], p[2])
		if !ok {
			return nil, fmt.Errorf("block at %v is not loaded", p)
		}
		states[p] = state
	}
	return states, nil
}

func (c *checker) waitSnapshotRegion(region blockRegion, timeout time.Duration) (map[[3]int]int, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		states, err := c.snapshotRegion(region)
		if err == nil {
			return states, nil
		}
		lastErr = err
		if c.kicked() {
			return nil, fmt.Errorf("connection closed while loading test region")
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil, fmt.Errorf("test region did not finish loading: %w", lastErr)
}

func (c *checker) regionMatches(region blockRegion, expected map[[3]int]int) (bool, error) {
	for p, want := range expected {
		got, ok := c.session.BlockAt(p[0], p[1], p[2])
		if !ok {
			return false, fmt.Errorf("block at %v is not loaded", p)
		}
		if got != want {
			return false, nil
		}
	}
	return true, nil
}

func (c *checker) waitRegion(region blockRegion, expected map[[3]int]int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if c.kicked() {
			return fmt.Errorf("connection closed: %v; server: %s", c.run.error(), c.session.Status().KickReason)
		}
		matches, err := c.regionMatches(region, expected)
		if err == nil && matches {
			return nil
		}
		if err != nil {
			lastErr = err
		}
		time.Sleep(10 * time.Millisecond)
	}
	if lastErr != nil {
		return fmt.Errorf("server did not report restored blocks at %v: %w", region.min, lastErr)
	}
	return fmt.Errorf("server did not report expected blocks in region starting at %v", region.min)
}

func (c *checker) setup() error {
	pos := c.session.Status().Pos
	c.base = [3]int{int(math.Floor(pos[0])), int(math.Floor(pos[1])), int(math.Floor(pos[2]))}
	c.testRegion = blockRegion{
		min: [3]int{c.base[0] - 4, c.base[1] - 1, c.base[2] - 4},
		max: [3]int{c.base[0] + 4, c.base[1] + 2, c.base[2] + 4},
	}
	c.initialEntities = make(map[string]bool)
	for _, e := range c.session.Entities() {
		c.initialEntities[e.UUID] = true
	}
	original, err := c.waitSnapshotRegion(c.testRegion, 20*time.Second)
	if err != nil {
		return fmt.Errorf("snapshot test region: %w", err)
	}
	c.original = original
	floor := blockRegion{
		min: [3]int{c.base[0] - 4, c.base[1] - 1, c.base[2] - 4},
		max: [3]int{c.base[0] + 4, c.base[1] - 1, c.base[2] + 4},
	}
	air := blockRegion{
		min: [3]int{c.base[0] - 4, c.base[1], c.base[2] - 4},
		max: [3]int{c.base[0] + 4, c.base[1] + 2, c.base[2] + 4},
	}
	if err := c.command(fillCommand(floor, "minecraft:stone")); err != nil {
		return fmt.Errorf("fill floor: %w", err)
	}
	if err := c.command(fillCommand(air, "minecraft:air")); err != nil {
		return fmt.Errorf("fill air: %w", err)
	}
	canary := [3]int{c.testRegion.min[0], c.testRegion.min[1], c.testRegion.min[2]}
	if err := c.syncTestBlock(canary, nil); err != nil {
		return fmt.Errorf("synchronize test setup: %w", err)
	}
	if err := c.setBlockAndWait(canary, "stone"); err != nil {
		return fmt.Errorf("finish test setup: %w", err)
	}
	return c.waitPlatform(floor, air, 10*time.Second)
}

func (c *checker) waitPlatform(floor, air blockRegion, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.kicked() {
			return fmt.Errorf("connection closed: %v; server: %s", c.run.error(), c.session.Status().KickReason)
		}
		floorOK, airOK := true, true
		for _, p := range floor.positions() {
			state, ok := c.session.BlockAt(p[0], p[1], p[2])
			if !ok || state == 0 {
				floorOK = false
			}
		}
		for _, p := range air.positions() {
			state, ok := c.session.BlockAt(p[0], p[1], p[2])
			if !ok || state != 0 {
				airOK = false
			}
		}
		if floorOK && airOK {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("server did not report the test platform")
}

func (c *checker) waitEntityGone(id int32, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, ok := c.entityByID(id); !ok {
			return nil
		}
		if c.kicked() {
			return fmt.Errorf("connection closed while waiting for entity %d to disappear", id)
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("entity %d still exists", id)
}

func (c *checker) waitInventoryEmpty(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		empty := true
		for _, item := range c.session.Inventory() {
			if item != nil {
				empty = false
				break
			}
		}
		if empty {
			return nil
		}
		if c.kicked() {
			return fmt.Errorf("connection closed while clearing inventory")
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("inventory is not empty after clear")
}

func (c *checker) clearPlayer() error {
	if err := c.command("clear @s"); err != nil {
		return err
	}
	if err := c.command("effect clear @s"); err != nil {
		return err
	}
	return c.waitInventoryEmpty(5 * time.Second)
}

func (c *checker) cleanup() error {
	if c.original == nil && !c.cowSummoned && len(c.ownDrops) == 0 {
		return nil
	}
	var errs []error
	corrections := c.corrections()
	c.ctrl.clear()
	c.session.StopLooking()
	if c.cowSummoned {
		if err := c.command(fmt.Sprintf("kill @e[tag=%s,limit=1]", c.cowTag)); err != nil {
			errs = append(errs, fmt.Errorf("kill summoned cow: %w", err))
		}
		if c.cowID == 0 {
			errs = append(errs, fmt.Errorf("summoned cow was never observed, so its removal cannot be verified"))
		} else if err := c.waitEntityGone(c.cowID, 5*time.Second); err != nil {
			errs = append(errs, fmt.Errorf("verify summoned cow removal: %w", err))
		}
	}
	if err := c.clearPlayer(); err != nil {
		errs = append(errs, fmt.Errorf("clear flycheck inventory/effects: %w", err))
	}
	if c.original != nil {
		canary := [3]int{c.testRegion.min[0], c.testRegion.min[1], c.testRegion.min[2]}
		if err := c.syncTestBlock(canary, c.original); err != nil {
			errs = append(errs, fmt.Errorf("synchronize cleanup: %w", err))
		}
		if err := c.restoreTestRegion(); err != nil {
			errs = append(errs, err)
		}
	}
	time.Sleep(200 * time.Millisecond)
	if err := c.cleanupDrops(); err != nil {
		errs = append(errs, err)
	}
	if c.original != nil {
		restored, err := c.regionMatches(c.testRegion, c.original)
		if err != nil {
			errs = append(errs, fmt.Errorf("check restored test region: %w", err))
		} else if !restored {
			errs = append(errs, fmt.Errorf("test region was not restored"))
		}
	}
	if c.corrections() > corrections {
		errs = append(errs, fmt.Errorf("server corrected our position %d times during cleanup", c.corrections()-corrections))
	}
	if c.kicked() {
		errs = append(errs, fmt.Errorf("server kicked us during cleanup: %s", c.session.Status().KickReason))
	}
	return errors.Join(errs...)
}

func (c *checker) restoreTestRegion() error {
	if c.original == nil {
		return nil
	}
	positions := c.testRegion.positions()
	sort.SliceStable(positions, func(i, j int) bool {
		a, b := positions[i], positions[j]
		if a[1] != b[1] {
			return a[1] < b[1]
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		return a[2] < b[2]
	})
	var errs []error
	for pass := 0; pass < 2; pass++ {
		for n := range positions {
			i := n
			if pass == 1 {
				i = len(positions) - 1 - n
			}
			p := positions[i]
			state := c.original[p]
			current, ok := c.session.BlockAt(p[0], p[1], p[2])
			if ok && current == state {
				continue
			}
			command, ok := player.BlockStateCommand(state)
			if !ok {
				errs = append(errs, fmt.Errorf("block state %d at %v is unknown", state, p))
				continue
			}
			if err := c.command(fmt.Sprintf("setblock %d %d %d %s", p[0], p[1], p[2], command)); err != nil {
				errs = append(errs, fmt.Errorf("restore block %v: %w", p, err))
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err := c.waitRegion(c.testRegion, c.original, 10*time.Second); err != nil {
		errs = append(errs, fmt.Errorf("verify restored test region: %w", err))
	}
	return errors.Join(errs...)
}

func (c *checker) cleanupDrops() error {
	if c.ownDrops == nil {
		c.ownDrops = make(map[int32]string)
	}
	if c.initialEntities != nil {
		for _, e := range c.session.Entities() {
			if !c.initialEntities[e.UUID] && e.Item != nil && c.nearTest(e.Pos) {
				c.ownDrops[e.ID] = e.UUID
			}
		}
	}
	var errs []error
	for id, idUUID := range c.ownDrops {
		if _, ok := c.entityByID(id); !ok {
			continue
		}
		if idUUID == "" {
			errs = append(errs, fmt.Errorf("own drop entity %d has no UUID", id))
			continue
		}
		selector, err := entityUUIDSelector(idUUID)
		if err != nil {
			errs = append(errs, fmt.Errorf("own drop entity %d: %w", id, err))
			continue
		}
		if err := c.command("kill " + selector); err != nil {
			errs = append(errs, fmt.Errorf("kill own drop entity %d: %w", id, err))
			continue
		}
		if err := c.waitEntityGone(id, 5*time.Second); err != nil {
			errs = append(errs, fmt.Errorf("verify own drop removal %d: %w", id, err))
		}
	}
	return errors.Join(errs...)
}

func (c *checker) nearTest(pos [3]float64) bool {
	return pos[0] >= float64(c.testRegion.min[0]-2) && pos[0] <= float64(c.testRegion.max[0]+3) &&
		pos[1] >= float64(c.testRegion.min[1]-2) && pos[1] <= float64(c.testRegion.max[1]+8) &&
		pos[2] >= float64(c.testRegion.min[2]-2) && pos[2] <= float64(c.testRegion.max[2]+3)
}

func newEntityUUID() (string, string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	text := fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
	var words [4]int32
	for i := range words {
		words[i] = int32(uint32(b[i*4])<<24 | uint32(b[i*4+1])<<16 | uint32(b[i*4+2])<<8 | uint32(b[i*4+3]))
	}
	nbt := fmt.Sprintf("[I;%d,%d,%d,%d]", words[0], words[1], words[2], words[3])
	return text, nbt, nil
}

func entityUUIDSelector(text string) (string, error) {
	id, err := uuid.Parse(text)
	if err != nil {
		return "", fmt.Errorf("parse entity UUID: %w", err)
	}
	var words [4]int32
	for i := range words {
		words[i] = int32(uint32(id[i*4])<<24 | uint32(id[i*4+1])<<16 | uint32(id[i*4+2])<<8 | uint32(id[i*4+3]))
	}
	return fmt.Sprintf("@e[nbt={UUID:[I;%d,%d,%d,%d]},limit=1]", words[0], words[1], words[2], words[3]), nil
}

// frontPos is the test block position: two blocks north of the spawn block,
// at feet level.
func (c *checker) frontPos() [3]int {
	return [3]int{c.base[0], c.base[1], c.base[2] - 2}
}

func (c *checker) baseXZ() [3]float64 {
	return [3]float64{float64(c.base[0]) + 0.5, 0, float64(c.base[2]) + 0.5}
}

func blockCenter(p [3]int) [3]float64 {
	return [3]float64{float64(p[0]) + 0.5, 0, float64(p[2]) + 0.5}
}

// goTo walks the player to the target, then stands still there.
func (c *checker) goTo(target [3]float64) error {
	c.session.StopLooking()
	c.ctrl.setTarget(target, 0.3)
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		st := c.session.Status()
		if math.Hypot(target[0]-st.Pos[0], target[2]-st.Pos[2]) < 0.3 {
			c.ctrl.clear()
			// Wait until the player is fully stopped: returning while it
			// still coasts sends position packets whose movement the
			// server reads as a fresh walk, and it closes the socket.
			for math.Abs(st.Vel[0]) > 0.003 || math.Abs(st.Vel[2]) > 0.003 {
				time.Sleep(50 * time.Millisecond)
				st = c.session.Status()
			}
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	c.ctrl.clear()
	return fmt.Errorf("never reached %v (now at %v)", target, c.session.Status().Pos)
}

func (c *checker) waitReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.session.Status().Ready {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("not ready after %s", timeout)
}

func (c *checker) waitGround(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		st := c.session.Status()
		if st.Ready && st.OnGround {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("not on the ground after %s", timeout)
}

func (c *checker) waitBlockState(pos [3]int, want int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.kicked() {
			return fmt.Errorf("connection closed while waiting for block %v", pos)
		}
		state, ok := c.session.BlockAt(pos[0], pos[1], pos[2])
		if ok && state == want {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("server did not report block state %d at %v", want, pos)
}

func (c *checker) setBlockAndWait(pos [3]int, name string) error {
	want, ok := player.BlockState(name)
	if !ok {
		return fmt.Errorf("unknown block state %s", name)
	}
	if err := c.command(fmt.Sprintf("setblock %d %d %d minecraft:%s", pos[0], pos[1], pos[2], name)); err != nil {
		return err
	}
	return c.waitBlockState(pos, want, 5*time.Second)
}

func (c *checker) syncTestBlock(pos [3]int, original map[[3]int]int) error {
	current, ok := c.session.BlockAt(pos[0], pos[1], pos[2])
	if !ok {
		return fmt.Errorf("canary block at %v is not loaded", pos)
	}
	originalState := -1
	if original != nil {
		originalState = original[pos]
	}
	for _, name := range []string{"bedrock", "obsidian", "stone", "dirt"} {
		want, ok := player.BlockState(name)
		if !ok {
			return fmt.Errorf("unknown block state %s", name)
		}
		if want == current || want == originalState {
			continue
		}
		return c.setBlockAndWait(pos, name)
	}
	return fmt.Errorf("no distinct canary block at %v", pos)
}

func (c *checker) waitBlockNonAir(pos [3]int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.kicked() {
			return fmt.Errorf("connection closed: %v; server: %s", c.run.error(), c.session.Status().KickReason)
		}
		if state, ok := c.session.BlockAt(pos[0], pos[1], pos[2]); ok && state != 0 {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("no block at %v", pos)
}

func (c *checker) waitBlockChanged(pos [3]int, old int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.kicked() {
			return fmt.Errorf("connection closed: %v; server: %s", c.run.error(), c.session.Status().KickReason)
		}
		if state, ok := c.session.BlockAt(pos[0], pos[1], pos[2]); ok && state != 0 && state != old {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("block at %v did not change from %d", pos, old)
}

func (c *checker) hasInventory(name string) bool {
	for _, it := range c.session.Inventory() {
		if it != nil && it.Name() == name {
			return true
		}
	}
	return false
}

func (c *checker) waitInventory(name string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.hasInventory(name) {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("no %s in the inventory", name)
}

func (c *checker) waitFoodBelow(n int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.session.Status().Food < n {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("food never fell below %d", n)
}

func (c *checker) waitFoodAbove(n int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.session.Status().Food > n {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("food did not rise above %d", n)
}

func (c *checker) entityByID(id int32) (player.Entity, bool) {
	for _, e := range c.session.Entities() {
		if e.ID == id {
			return e, true
		}
	}
	return player.Entity{}, false
}

func (c *checker) entityIDs() map[int32]bool {
	ids := make(map[int32]bool)
	for _, e := range c.session.Entities() {
		ids[e.ID] = true
	}
	return ids
}

func (c *checker) findNewEntity(before map[int32]bool, timeout time.Duration) (player.Entity, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var found []player.Entity
		for _, e := range c.session.Entities() {
			if !before[e.ID] {
				found = append(found, e)
			}
		}
		if len(found) == 1 {
			return found[0], nil
		}
		if len(found) > 1 {
			return player.Entity{}, fmt.Errorf("expected one new entity, found %d", len(found))
		}
		time.Sleep(50 * time.Millisecond)
	}
	return player.Entity{}, fmt.Errorf("no new entity appeared")
}

func (c *checker) itemCount(name string) int {
	count := 0
	for _, item := range c.session.Inventory() {
		if item != nil && item.Name() == name {
			count += item.Count
		}
	}
	return count
}

// putAway selects an empty hotbar slot, so the player holds nothing. Used
// after a dig: the server closes the socket when an item is picked up while
// a damaged tool is selected, so the tool goes away before the walk.
func (c *checker) putAway() {
	for slot, it := range c.session.Inventory() {
		if slot > 8 {
			break
		}
		if it == nil {
			_ = c.session.SelectSlot(slot)
			return
		}
	}
}

func (c *checker) prepareDig(name string) (map[int32]bool, map[int32]bool, int, error) {
	if err := c.command("clear @s"); err != nil {
		return nil, nil, 0, err
	}
	if err := c.waitInventoryEmpty(5 * time.Second); err != nil {
		return nil, nil, 0, err
	}
	before := c.entityIDs()
	oldDrops := make(map[int32]bool)
	for _, e := range c.session.Entities() {
		if before[e.ID] && e.Item != nil && e.Item.Name() == name {
			oldDrops[e.ID] = true
		}
	}
	return before, oldDrops, c.itemCount(name), nil
}

// waitForDrop walks to the dropped item entity until it is picked up.
func (c *checker) waitForDrop(name string, before, oldDrops map[int32]bool, beforeCount int, origin [3]int, timeout time.Duration) error {
	c.session.StopLooking()
	deadline := time.Now().Add(timeout)
	var dropID int32
	haveDrop := false
	for time.Now().Before(deadline) {
		if c.kicked() {
			c.ctrl.clear()
			return fmt.Errorf("connection closed while waiting for %s drop", name)
		}
		for _, e := range c.session.Entities() {
			if before[e.ID] || e.Item == nil || e.Item.Name() != name {
				continue
			}
			if math.Hypot(e.Pos[0]-float64(origin[0])-0.5, e.Pos[2]-float64(origin[2])-0.5) > 6 {
				continue
			}
			if haveDrop && dropID != e.ID {
				c.ctrl.clear()
				return fmt.Errorf("multiple new %s drops near the dig", name)
			}
			dropID, haveDrop = e.ID, true
			c.ownDrops[e.ID] = e.UUID
			c.ctrl.setTarget(e.Pos, 0.5)
		}
		if c.itemCount(name) > beforeCount && (haveDrop || len(oldDrops) == 0) {
			if haveDrop {
				if _, ok := c.entityByID(dropID); ok {
					time.Sleep(10 * time.Millisecond)
					continue
				}
			}
			c.ctrl.clear()
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	c.ctrl.clear()
	return fmt.Errorf("no new %s drop found near the dig", name)
}

// waitInReach walks toward the entity until it is close enough to hit.
func (c *checker) waitInReach(id int32, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if e, ok := c.entityByID(id); ok {
			c.ctrl.setTarget(e.Pos, 3.5)
			if math.Hypot(e.Pos[0]-c.session.Status().Pos[0], e.Pos[2]-c.session.Status().Pos[2]) < 3.5 {
				c.ctrl.clear()
				return nil
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	c.ctrl.clear()
	return fmt.Errorf("entity %d never came into reach", id)
}

// stepDigDirt digs a dirt block by hand and picks the drop up.
func (c *checker) stepDigDirt() error {
	if err := c.goTo(c.baseXZ()); err != nil {
		return err
	}
	front := c.frontPos()
	before, oldDrops, beforeCount, err := c.prepareDig("dirt")
	if err != nil {
		return err
	}
	if err := c.command(fmt.Sprintf("setblock %d %d %d minecraft:dirt", front[0], front[1], front[2])); err != nil {
		return err
	}
	if err := c.waitBlockNonAir(front, 5*time.Second); err != nil {
		return err
	}
	op, err := c.session.Dig(front, 3)
	if err != nil {
		return err
	}
	if err := op.Wait(); err != nil {
		return err
	}
	if err := c.waitForDrop("dirt", before, oldDrops, beforeCount, front, 10*time.Second); err != nil {
		return err
	}
	_ = c.command("clear @s")
	return c.goTo(c.baseXZ())
}

// stepDigStone digs a stone block with a wooden pickaxe and ends holding
// the cobblestone.
func (c *checker) stepDigStone() error {
	if err := c.goTo(c.baseXZ()); err != nil {
		return err
	}
	front := c.frontPos()
	before, oldDrops, beforeCount, err := c.prepareDig("cobblestone")
	if err != nil {
		return err
	}
	if err := c.command("give @s minecraft:wooden_pickaxe 1"); err != nil {
		return err
	}
	if err := c.waitInventory("wooden_pickaxe", 5*time.Second); err != nil {
		return err
	}
	if err := c.session.Hold("wooden_pickaxe"); err != nil {
		return err
	}
	if err := c.command(fmt.Sprintf("setblock %d %d %d minecraft:stone", front[0], front[1], front[2])); err != nil {
		return err
	}
	if err := c.waitBlockNonAir(front, 5*time.Second); err != nil {
		return err
	}
	op, err := c.session.Dig(front, 3)
	if err != nil {
		return err
	}
	if err := op.Wait(); err != nil {
		return err
	}
	if err := c.waitForDrop("cobblestone", before, oldDrops, beforeCount, front, 10*time.Second); err != nil {
		return err
	}
	if err := c.session.Hold("cobblestone"); err != nil {
		return err
	}
	if held := c.session.HeldItem(); held == nil || held.Name() != "cobblestone" {
		return fmt.Errorf("holding %v, want cobblestone", held)
	}
	_ = c.command("clear @s")
	return c.goTo(c.baseXZ())
}

// stepHitCow summons a cow and hits it until the server removes it.
func (c *checker) stepHitCow() error {
	if err := c.goTo(c.baseXZ()); err != nil {
		return err
	}
	before := c.entityIDs()
	front := c.frontPos()
	uuid, uuidNBT, err := newEntityUUID()
	if err != nil {
		return fmt.Errorf("create cow UUID: %w", err)
	}
	c.cowUUID = uuid
	c.cowTag = "flycheck-handcheck-" + uuid
	c.cowSummoned = true
	selector := fmt.Sprintf("@e[tag=%s,limit=1]", c.cowTag)
	cmd := fmt.Sprintf("summon minecraft:cow %d %d %d {UUID:%s,Tags:[\"%s\"],DeathLootTable:\"minecraft:empty\"}",
		front[0], front[1], front[2], uuidNBT, c.cowTag)
	if err := c.command(cmd); err != nil {
		return err
	}
	cow, err := c.findNewEntity(before, 5*time.Second)
	if err != nil {
		return err
	}
	if math.Hypot(cow.Pos[0]-float64(front[0])-0.5, cow.Pos[2]-float64(front[2])-0.5) > 3 || math.Abs(cow.Pos[1]-float64(front[1])) > 2 {
		return fmt.Errorf("new entity %d is not at the summoned cow position", cow.ID)
	}
	c.cowID = cow.ID
	if err := c.command("effect give " + selector + " minecraft:slowness 9999 255 true"); err != nil {
		return err
	}
	for hits := 0; hits < 30; hits++ {
		if _, ok := c.entityByID(cow.ID); !ok {
			for _, e := range c.session.Entities() {
				if !before[e.ID] && e.Item != nil {
					c.ownDrops[e.ID] = e.UUID
				}
			}
			c.ctrl.clear()
			_ = c.command("clear @s")
			return nil
		}
		if err := c.waitInReach(cow.ID, 10*time.Second); err != nil {
			c.ctrl.clear()
			return err
		}
		op, err := c.session.Hit(cow.ID)
		if err != nil {
			c.ctrl.clear()
			continue
		}
		_ = op.Wait()
		c.ctrl.clear()
	}
	c.ctrl.clear()
	_ = c.command("kill " + selector)
	return fmt.Errorf("cow still alive after 30 hits")
}

// stepEat makes the player hungry, then eats bread and checks the food
// level rises.
func (c *checker) stepEat() error {
	if err := c.goTo(c.baseXZ()); err != nil {
		return err
	}
	if err := c.command("give @s minecraft:bread 1"); err != nil {
		return err
	}
	if err := c.waitInventory("bread", 5*time.Second); err != nil {
		return err
	}
	if err := c.command("effect give @s minecraft:hunger 60 255 true"); err != nil {
		return err
	}
	if err := c.waitFoodBelow(10, 30*time.Second); err != nil {
		return err
	}
	if err := c.command("effect clear @s minecraft:hunger"); err != nil {
		return err
	}
	if err := c.session.Hold("bread"); err != nil {
		return err
	}
	before := c.session.Status().Food
	op, err := c.session.Eat()
	if err != nil {
		return err
	}
	if err := op.Wait(); err != nil {
		return err
	}
	if err := c.waitFoodAbove(before, 5*time.Second); err != nil {
		return err
	}
	_ = c.command("clear @s")
	return nil
}

// stepCraftChain makes planks, a crafting table, places it, then sticks
// and a wooden pickaxe, starting from three logs.
func (c *checker) stepCraftChain() error {
	if err := c.goTo(c.baseXZ()); err != nil {
		return err
	}
	if err := c.command("give @s minecraft:oak_log 3"); err != nil {
		return err
	}
	if err := c.waitInventory("oak_log", 5*time.Second); err != nil {
		return err
	}
	for range 3 {
		if err := c.session.Craft("oak_planks"); err != nil {
			return fmt.Errorf("planks: %w", err)
		}
	}
	if err := c.waitInventory("oak_planks", 5*time.Second); err != nil {
		return err
	}
	if err := c.session.Craft("crafting_table"); err != nil {
		return fmt.Errorf("table: %w", err)
	}
	if err := c.waitInventory("crafting_table", 5*time.Second); err != nil {
		return err
	}
	front := c.frontPos()
	if err := c.session.Hold("crafting_table"); err != nil {
		return err
	}
	op, err := c.session.Place([3]int{front[0], front[1] - 1, front[2]}, 1)
	if err != nil {
		return fmt.Errorf("place table: %w", err)
	}
	if err := op.Wait(); err != nil {
		return fmt.Errorf("place table: %w", err)
	}
	c.session.StopLooking()
	if state, ok := c.session.BlockAt(front[0], front[1], front[2]); !ok || state == 0 {
		return fmt.Errorf("no table at %v (state %d, loaded %v)", front, state, ok)
	}
	if err := c.session.Craft("stick"); err != nil {
		return fmt.Errorf("sticks: %w", err)
	}
	if err := c.waitInventory("stick", 5*time.Second); err != nil {
		return err
	}
	if err := c.session.CraftAt("wooden_pickaxe", front, 3); err != nil {
		return fmt.Errorf("pickaxe: %w", err)
	}
	if !c.hasInventory("wooden_pickaxe") {
		return fmt.Errorf("no wooden_pickaxe in the inventory")
	}
	_ = c.command(fmt.Sprintf("setblock %d %d %d air", front[0], front[1], front[2]))
	_ = c.command("clear @s")
	return nil
}

// stepCancelDig digs a dirt block by hand, stops half way through, and
// checks the block is still there.
func (c *checker) stepCancelDig() error {
	if err := c.goTo(c.baseXZ()); err != nil {
		return err
	}
	front := c.frontPos()
	if _, _, _, err := c.prepareDig("dirt"); err != nil {
		return err
	}
	old, ok := c.session.BlockAt(front[0], front[1], front[2])
	if !ok {
		return fmt.Errorf("no block at %v", front)
	}
	if err := c.command(fmt.Sprintf("setblock %d %d %d minecraft:dirt", front[0], front[1], front[2])); err != nil {
		return err
	}
	if err := c.waitBlockChanged(front, old, 5*time.Second); err != nil {
		return err
	}
	before, ok := c.session.BlockAt(front[0], front[1], front[2])
	if !ok || before == 0 || before == old {
		return fmt.Errorf("no dirt at %v", front)
	}
	op, err := c.session.Dig(front, 3)
	if err != nil {
		return err
	}
	// Dirt by hand takes 16 ticks; stop after about half of them.
	time.Sleep(450 * time.Millisecond)
	op.Cancel()
	c.session.StopLooking()
	if state, ok := c.session.BlockAt(front[0], front[1], front[2]); !ok || state != before {
		return fmt.Errorf("block at %v changed to %d (was %d)", front, state, before)
	}
	_ = c.command(fmt.Sprintf("setblock %d %d %d air", front[0], front[1], front[2]))
	return nil
}
