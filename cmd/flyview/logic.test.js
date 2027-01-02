const test = require('node:test');
const assert = require('node:assert/strict');
const logic = require('./logic.js');

test('tickIndexAtTime uses each tick duration and speed', () => {
  const durations = [50, 100, 50];
  assert.equal(logic.tickIndexAtTime(0, durations, 1), 0);
  assert.equal(logic.tickIndexAtTime(49.9, durations, 1), 0);
  assert.equal(logic.tickIndexAtTime(50, durations, 1), 1);
  assert.equal(logic.tickIndexAtTime(149, durations, 1), 1);
  assert.equal(logic.tickIndexAtTime(150, durations, 1), 2);
  assert.equal(logic.tickIndexAtTime(1000, durations, 1), 2);
  assert.equal(logic.tickIndexAtTime(25, durations, 2), 1);
  assert.equal(logic.tickIndexAtTime(75, durations, 2), 2);
  assert.equal(logic.tickIndexAtTime(0, [], 1), -1);
});

test('fadeLevel fades recent spikes and reaches zero', () => {
  assert.equal(logic.fadeLevel(0), 1);
  assert.equal(logic.fadeLevel(1), 0.65);
  assert.equal(logic.fadeLevel(2), 0.3);
  assert.equal(logic.fadeLevel(3), 0);
  assert.equal(logic.fadeLevel(-1), 1);
});

test('scrubbing is clamped and uses the whole life', () => {
  assert.equal(logic.scrubIndexFromFraction(-1, 100), 0);
  assert.equal(logic.scrubIndexFromFraction(0, 100), 0);
  assert.equal(logic.scrubIndexFromFraction(0.5, 100), 50);
  assert.equal(logic.scrubIndexFromFraction(1, 100), 99);
  assert.equal(logic.scrubIndexFromFraction(2, 100), 99);
  assert.equal(logic.scrubIndexFromFraction(0.5, 0), -1);
  assert.equal(logic.scrubFractionFromClient(50, 0, 100), 0.5);
  assert.equal(logic.scrubFractionFromClient(-5, 0, 100), 0);
  assert.equal(logic.scrubFractionFromClient(105, 0, 100), 1);
  assert.equal(logic.scrubFractionFromClient(50, 0, 0), 0);
});

test('tickDurations uses brain steps at 0.1 ms each', () => {
  assert.deepEqual(logic.tickDurations([500, 20, 0]), [50, 2, 0.1]);
});

test('time index supports binary-search tick lookup', () => {
  const index = logic.makeTimeIndex([50, 100, 50]);
  assert.deepEqual(index.ends, [50, 150, 200]);
  assert.equal(index.total, 200);
  assert.equal(logic.tickIndexAtEnds(0, index.ends, 1), 0);
  assert.equal(logic.tickIndexAtEnds(50, index.ends, 1), 1);
  assert.equal(logic.tickIndexAtEnds(149, index.ends, 1), 1);
  assert.equal(logic.tickIndexAtEnds(150, index.ends, 1), 2);
  assert.equal(logic.tickIndexAtEnds(1000, index.ends, 1), 2);
  assert.equal(logic.tickIndexAtTime(75, index, 2), 2);
  assert.equal(logic.tickIndexAtEnds(0, [], 1), -1);
});

test('trail transform uses one scale and whole-life bounds', () => {
  const positions = [{ x: 0, z: 0 }, { x: 20, z: 10 }, { x: 10, z: 5 }];
  const transform = logic.trailScale(positions, 200, 100, 10);
  assert.equal(transform.scale, 8);
  assert.deepEqual(logic.trailPoint(positions[0], transform), { x: 20, y: 10 });
  assert.deepEqual(logic.trailPoint(positions[1], transform), { x: 180, y: 90 });
  assert.equal(logic.trailScale([], 200, 100, 10), null);
  assert.equal(logic.trailPoint(null, transform), null);
});

test('activity uses a logarithmic scale and labelled gridlines', () => {
  assert.equal(logic.logActivityLevel(0, 1000000), 0);
  assert.equal(logic.logActivityLevel(-4, 1000000), 0);
  assert.equal(logic.logActivityLevel(1000000, 1000000), 1);
  assert.equal(logic.logActivityLevel(1, 1000000), Math.log1p(1) / Math.log1p(1000000));
  assert.deepEqual(logic.activityGridlines(1000).map((line) => line.value), [1, 10, 100, 1000]);
  assert.deepEqual(logic.activityGridlines(28000).map((line) => line.value), [1, 10, 100, 1000, 10000, 28000]);
  const burstLines = logic.activityGridlines(1037000);
  assert.equal(burstLines[burstLines.length - 1].value, 1037000);
  for (let index = 1; index < burstLines.length; index++) {
    assert.ok(Math.abs(burstLines[index].level - burstLines[index - 1].level) >= 0.08);
  }
});

test('pre-tick state reads array positions and all finite fields', () => {
  const html = '<b>made-up text</b>';
  const state = logic.preTickState({
    position: [1.25, 2.5, 3.75], health: 98, hunger: 17, food: 17, yaw: 90,
    unknown: html,
  });
  assert.deepEqual(state.position, { x: 1.25, y: 2.5, z: 3.75 });
  assert.equal(state.health, 98);
  assert.equal(state.hunger, 17);
  assert.equal(state.yaw, 90);
  assert.deepEqual(state.generic, [{ key: 'pre_tick.unknown', value: html }]);
});

test('pre-tick state accepts object positions and the food alias', () => {
  const state = logic.preTickState({
    position: { x: 4, y: 5, z: 6 }, food: 12,
    health: 'wrong', yaw: 'wrong', nested: { html: '<script>not markup</script>' },
  });
  assert.deepEqual(state.position, { x: 4, y: 5, z: 6 });
  assert.equal(state.health, null);
  assert.equal(state.hunger, 12);
  assert.equal(state.yaw, null);
  assert.deepEqual(state.generic.map((entry) => entry.key), ['pre_tick.health', 'pre_tick.yaw', 'pre_tick.nested']);
  assert.equal(state.generic[2].value.html, '<script>not markup</script>');
});

test('pre-tick state omits missing and non-finite fields and preserves wrong types', () => {
  const state = logic.preTickState({ health: NaN, hunger: Infinity, position: [1, 2], yaw: null, other: 0 });
  assert.equal(state.position, null);
  assert.equal(state.health, null);
  assert.equal(state.hunger, null);
  assert.equal(state.yaw, null);
  assert.deepEqual(state.generic.map((entry) => entry.key), ['pre_tick.health', 'pre_tick.hunger', 'pre_tick.position', 'pre_tick.yaw', 'pre_tick.other']);
  assert.equal(logic.preTickState('wrong'), null);
  assert.equal(logic.preTickState([]), null);
  assert.equal(logic.preTickState(null), null);
});

test('pre-tick state does not duplicate valid fields as generic JSON', () => {
  const state = logic.preTickState({ position: [1, 2, 3], health: 20, hunger: 10, food: 10, yaw: 4 });
  assert.deepEqual(state.generic, []);
  const wrongAlias = logic.preTickState({ hunger: 10, food: 'wrong' });
  assert.equal(wrongAlias.hunger, 10);
  assert.deepEqual(wrongAlias.generic, [{ key: 'pre_tick.food', value: 'wrong' }]);
});
