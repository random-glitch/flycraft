const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const live = require('./live.js');

class ClassList {
  constructor(element) { this.element = element; }
  values() { return new Set(this.element.className.split(/\s+/).filter(Boolean)); }
  toggle(name, force) {
    const values = this.values();
    if (force) values.add(name); else values.delete(name);
    this.element.className = Array.from(values).join(' ');
  }
  contains(name) { return this.values().has(name); }
}

class Element {
  constructor(tag) {
    this.tagName = tag.toUpperCase();
    this.children = [];
    this.attributes = {};
    this.className = '';
    this.classList = new ClassList(this);
    this.textContent = '';
    this.hidden = false;
  }
  appendChild(child) { this.children.push(child); return child; }
  replaceChildren(...children) { this.children = children; this.textContent = ''; }
  setAttribute(name, value) { this.attributes[name] = String(value); }
  removeAttribute(name) { delete this.attributes[name]; delete this[name]; }
}

class Document {
  constructor() {
    this.elements = {
      'brain-cells': new Element('div'),
      'game-frame': new Element('img'),
      'game-state': new Element('pre'),
      'view-status': new Element('p'),
    };
  }
  createElement(tag) { return new Element(tag); }
  getElementById(id) { return this.elements[id] || null; }
}

function state(jump) {
  return { position: [1, 2, 3], health: 20, hunger: 10, yaw: 4, keys: { jump: jump, forward: true } };
}

function tick(sequence, jump, escapeCount, generation = 1) {
  return {
    sequence: sequence,
    generation: generation,
    readout_ids: [7001, 7002],
    counts: [escapeCount, 7],
    sensors: [0, 2.5],
    pre: state(false),
    post: state(jump),
  };
}

function frame(sequence, generation = 1) {
  return { sequence: sequence, generation: generation, image: 'data:image/png;base64,AA==', width: 1, height: 1 };
}

const groups = [[], [9001]];
const readout = [
  { id: 7001, name: '<img src=x onerror=alert(1)> escape', kind: 'escape' },
  { id: 7002, name: 'made-up walk', kind: 'walk' },
];

function model() {
  return new live.LiveModel(readout, groups);
}

function assertStale(operation) {
  assert.throws(operation, function (error) { return error && error.code === 'STALE_EVENT'; });
}

test('page has separate game and brain panes and dependency-free scripts', () => {
  const page = fs.readFileSync(__dirname + '/page.html', 'utf8');
  assert.match(page, /id="game-pane"/);
  assert.match(page, /id="brain-pane"/);
  assert.match(page, /%%FLYVIEW_LIVE_JS%%/);
  assert.match(page, /%%FLYVIEW_PAGE_JS%%/);
  assert.doesNotMatch(page, /https?:\/\//);
});

test('brain rendering keeps counts separate and escapes HTML as text', () => {
  const document = new Document();
  const current = model();
  current.acceptTick(tick(1, false, 4));
  live.render(document, current);
  const cells = document.getElementById('brain-cells').children;
  assert.equal(cells.length, 2);
  assert.equal(cells[0].children[0].textContent, readout[0].name);
  assert.equal(cells[0].children[1].textContent, '4');
  assert.equal(cells[1].children[1].textContent, '7');
  assert.equal(cells[0].children[0].tagName, 'SPAN');
  assert.equal(cells[0].children[0].children.length, 0);
  assert.equal(cells[0].classList.contains('escape-flash'), false);
});

test('escape flashes only for active escape cell AND explicit post jump', () => {
  const document = new Document();
  const current = model();
  current.acceptTick(tick(1, true, 4));
  live.render(document, current);
  assert.equal(document.getElementById('brain-cells').children[0].classList.contains('escape-flash'), true);
  current.acceptTick(tick(2, false, 4));
  live.render(document, current);
  assert.equal(document.getElementById('brain-cells').children[0].classList.contains('escape-flash'), false);
  current.acceptTick(tick(3, true, 0));
  live.render(document, current);
  assert.equal(document.getElementById('brain-cells').children[0].classList.contains('escape-flash'), false);
  current.acceptTick(tick(4, true, 4));
  current.tick.counts[1] = 9;
  live.render(document, current);
  assert.equal(document.getElementById('brain-cells').children[1].classList.contains('escape-flash'), false);
  assert.equal(live.cellFlashes(current.tick, { kind: 'walk' }, 1), false);
  current.tick.post.keys.jump = 'true';
  assert.equal(live.cellFlashes(current.tick, readout[0], 0), false);
});

test('counts and flashing use cell IDs rather than slice positions', () => {
  const document = new Document();
  const reordered = tick(1, true, 0);
  reordered.readout_ids = [7002, 7001];
  reordered.counts = [9, 0];
  live.renderBrain(document, document.getElementById('brain-cells'), readout, reordered);
  let cells = document.getElementById('brain-cells').children;
  assert.equal(cells[0].children[1].textContent, '0');
  assert.equal(cells[0].classList.contains('escape-flash'), false);
  reordered.counts = [0, 4];
  live.renderBrain(document, document.getElementById('brain-cells'), readout, reordered);
  cells = document.getElementById('brain-cells').children;
  assert.equal(cells[0].children[1].textContent, '4');
  assert.equal(cells[0].classList.contains('escape-flash'), true);
});

test('new life clears the old frame and reset rejects old-life replay', () => {
  const document = new Document();
  const current = model();
  current.acceptTick(tick(1, true, 4));
  current.acceptFrame(frame(1));
  live.render(document, current);
  assert.equal(document.getElementById('game-frame').hidden, false);
  const next = tick(1, false, 0, 2);
  next.new_life = true;
  current.acceptTick(next);
  live.render(document, current);
  assert.equal(current.frame, null);
  assert.equal(document.getElementById('game-frame').hidden, true);
  assert.equal(document.getElementById('brain-cells').children[0].classList.contains('escape-flash'), false);
  current.reset();
  live.render(document, current);
  assert.equal(current.tick, null);
  assert.equal(document.getElementById('game-state').textContent, 'No game frame or brain tick yet.');
  assertStale(() => current.acceptFrame(frame(2, 1)));
  assert.equal(current.frame, null);
});

test('malformed events and catalogue mismatches preserve the last good tick', () => {
  const current = model();
  current.acceptTick(tick(1, true, 4));
  const previous = current.tick;
  assert.throws(() => current.acceptTick('{not json'), /malformed event JSON/);
  assert.throws(() => current.acceptTick({ sequence: 2 }), /readout ID\/count mismatch/);
  const wrongJump = tick(2, true, 4);
  wrongJump.post.keys.jump = 'true';
  assert.throws(() => current.acceptTick(wrongJump), /pre\/post state/);
  const wrongOrder = tick(2, true, 4);
  wrongOrder.readout_ids.reverse();
  assert.throws(() => current.acceptTick(wrongOrder), /readout ID order/);
  const wrongID = tick(2, true, 4);
  wrongID.readout_ids[1] = 7999;
  assert.throws(() => current.acceptTick(wrongID), /readout ID order/);
  const wrongStrengths = tick(2, true, 4);
  wrongStrengths.sensors = [0];
  assert.throws(() => current.acceptTick(wrongStrengths), /strength count/);
  assert.equal(current.tick, previous);
  const missingCatalogue = new live.LiveModel(readout);
  assert.throws(() => missingCatalogue.acceptTick(tick(1, true, 4)), /group catalogue/);
  assert.throws(() => new live.LiveModel(readout, [[]]).acceptTick(tick(1, true, 4)), /strength count/);
  assert.throws(() => live.parseGroups([[7003]]), /group 0 must be empty/);
  const zeroStrength = tick(1, true, 4);
  zeroStrength.sensors[0] = 0;
  assert.throws(() => new live.LiveModel([]).acceptSnapshot({ readout: readout, groups: [[7003], [9001]], generation: 1, tick: zeroStrength }), /group 0 must be empty/);
  assert.throws(() => new live.LiveModel([]).acceptSnapshot({ groups: groups, generation: 1 }), /readout catalogue/);
});

test('snapshot followed by replay rejects duplicate and older sequences', () => {
  const current = new live.LiveModel([]);
  current.acceptSnapshot({ readout: readout, groups: groups, generation: 1, tick: tick(3, true, 4), frame: frame(3) });
  const previousTick = current.tick;
  const previousFrame = current.frame;
  assertStale(() => current.acceptTick(tick(3, true, 4)));
  assertStale(() => current.acceptTick(tick(2, false, 2)));
  assertStale(() => current.acceptFrame(frame(3)));
  assertStale(() => current.acceptFrame(frame(2)));
  assert.equal(current.tick, previousTick);
  assert.equal(current.frame, previousFrame);
});

test('new-life snapshots and atomic failures cannot restore an old frame', () => {
  const current = model();
  current.acceptTick(tick(1, true, 4));
  current.acceptFrame(frame(1));
  const previousTick = current.tick;
  const previousFrame = current.frame;
  const next = tick(1, false, 0, 2);
  next.new_life = true;
  assert.throws(() => current.acceptSnapshot({ readout: readout, groups: groups, generation: 2, tick: next, frame: frame(1) }), /generation/);
  assert.equal(current.tick, previousTick);
  assert.equal(current.frame, previousFrame);
  current.acceptSnapshot({ readout: readout, groups: groups, generation: 2, tick: next });
  assert.equal(current.frame, null);
  assertStale(() => current.acceptFrame(frame(2)));
  assert.equal(current.frame, null);
  current.acceptFrame(frame(1, 2));
  assert.equal(current.frame.sequence, 1);
});

test('frame images and all rendered text reject injected markup', () => {
  const document = new Document();
  const current = model();
  assert.throws(() => current.acceptFrame({ sequence: 1, image: 'data:text/html;base64,PHNjcmlwdD4=' }), /unsafe/);
  current.acceptTick(tick(1, true, 4));
  live.render(document, current);
  assert.equal(document.getElementById('brain-cells').children[0].children[0].children.length, 0);
  assert.equal(document.getElementById('game-state').textContent.includes('<script>'), false);
  live.report(document, new Error('<img src=x onerror=alert(1)>'));
  assert.equal(document.getElementById('view-status').textContent.includes('<img'), true);
  assert.equal(document.getElementById('view-status').children.length, 0);
  assert.equal(live.escapeHTML('<b>&"\''), '&lt;b&gt;&amp;&quot;&#39;');
});

test('sequences above the JavaScript safe-integer boundary are rejected', () => {
  const maximumTickModel = model();
  const maximumTick = tick(1, true, 4);
  maximumTick.sequence = Number.MAX_SAFE_INTEGER;
  maximumTickModel.acceptTick(maximumTick);
  const maximumFrameModel = model();
  const maximumFrame = frame(1);
  maximumFrame.sequence = Number.MAX_SAFE_INTEGER;
  maximumFrameModel.acceptFrame(maximumFrame);
  const current = model();
  const unsafeTick = tick(1, true, 4);
  unsafeTick.sequence = Number.MAX_SAFE_INTEGER + 1;
  assert.throws(() => current.acceptTick(unsafeTick), /invalid tick sequence/);
  const unsafeFrame = frame(1);
  unsafeFrame.sequence = Number.MAX_SAFE_INTEGER + 1;
  assert.throws(() => current.acceptFrame(unsafeFrame), /invalid frame sequence/);
});

test('fresh generation-zero snapshot accepts first tick and frame but rejects stale or invalid empty snapshots', () => {
  const empty = {
    readout: [],
    groups: [[]],
    generation: 0,
    replay_ticks: null,
    replay_frames: null,
    metrics: {
      published_ticks: 0,
      published_frames: 0,
      dropped_oldest_ticks: 0,
      dropped_oldest_frames: 0,
      malformed_ticks: 0,
      malformed_frames: 0,
      sequence_gaps: 0,
      slow_consumers: 0,
      source_failures: 0,
      active_clients: 0,
    },
    closed: false,
  };
  const current = new live.LiveModel([], [[]]);
  current.acceptSnapshot(empty);
  const first = tick(1, false, 0);
  first.readout_ids = [];
  first.counts = [];
  first.sensors = [0];
  current.acceptTick(first);
  current.acceptFrame(frame(1));
  assert.equal(current.tick, first);
  assert.equal(current.frame.sequence, 1);
  const nullShape = new live.LiveModel([], [[]]);
  nullShape.acceptSnapshot({ ...empty, tick: null, frame: null });
  assert.throws(() => current.acceptSnapshot(empty), /generation|older/);
  const reset = model();
  reset.acceptTick(tick(1, true, 4));
  reset.reset();
  assert.throws(() => reset.acceptSnapshot({ ...empty, readout: readout, groups: groups }), /generation|older/);
  for (const generation of [-1, Number.MAX_SAFE_INTEGER + 1]) {
    const fresh = new live.LiveModel([], [[]]);
    assert.throws(() => fresh.acceptSnapshot({ ...empty, generation: generation }), /invalid snapshot generation/);
  }
  const zeroTick = tick(1, true, 4);
  zeroTick.generation = 0;
  assert.throws(() => model().acceptTick(zeroTick), /invalid tick generation/);
  const zeroFrame = frame(1);
  zeroFrame.generation = 0;
  assert.throws(() => model().acceptFrame(zeroFrame), /invalid frame generation/);
});

test('same-generation new_life is rejected with frame-only and mixed prior state', () => {
  for (const testCase of [{ mixed: false, sequence: 1 }, { mixed: true, sequence: 2 }]) {
    const current = model();
    current.acceptFrame(frame(1));
    if (testCase.mixed) current.acceptTick(tick(1, true, 4));
    const previousTick = current.tick;
    const previousFrame = current.frame;
    const rejected = tick(testCase.sequence, true, 4);
    rejected.new_life = true;
    assert.throws(() => current.acceptTick(rejected), /new_life must mark a later generation/);
    assert.equal(current.tick, previousTick);
    assert.equal(current.frame, previousFrame);
    current.acceptTick(tick(testCase.sequence, false, 4));
    const next = tick(1, false, 0, 2);
    next.new_life = true;
    current.acceptTick(next);
    assert.equal(current.frame, null);
    assert.equal(current.generation, 2);
  }
});
