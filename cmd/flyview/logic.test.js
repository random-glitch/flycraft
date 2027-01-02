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
