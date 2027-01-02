const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const growth = require('./growth.js');

class ClassList {
  constructor(element) { this.element = element; }
  values() { return new Set(this.element.className.split(/\s+/).filter(Boolean)); }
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
  }
  appendChild(child) { this.children.push(child); return child; }
  replaceChildren(...children) { this.children = children; this.textContent = ''; }
  setAttribute(name, value) { this.attributes[name] = String(value); }
}

class Document {
  constructor() {
    this.elements = {
      'growth-events': new Element('ol'),
      'growth-status': new Element('p'),
    };
  }
  createElement(tag) { return new Element(tag); }
  getElementById(id) { return this.elements[id] || null; }
}

function linkEvent(sequence, operation = 'add', generation = 1, newLife = false) {
  return {
    sequence: sequence,
    generation: generation,
    new_life: newLife,
    operation: operation,
    kind: 'link',
    link_id: 8001,
    source: 7001,
    destination: 7002,
    origin: 'grown',
    creation_id: 8001,
    creation_sequence: 1,
    time_ms: 300,
    reason: 'made-up link ' + operation,
    trigger: 'made-up trigger',
  };
}

function neuronEvent(sequence, operation = 'add', generation = 1, newLife = false) {
  return {
    sequence: sequence,
    generation: generation,
    new_life: newLife,
    operation: operation,
    kind: 'neuron',
    neuron_id: 9001,
    origin: 'grown',
    creation_id: 9001,
    creation_sequence: 1,
    time_ms: 500,
    reason: 'made-up neuron ' + operation,
  };
}

function assertStale(operation) {
  assert.throws(operation, function (error) { return error && error.code === 'STALE_EVENT'; });
}

function stateJSON(model) {
  return JSON.stringify({ generation: model.generation, latest: model.latest, events: model.events, sequences: Array.from(model.sequences.entries()), awaitingLife: model.awaitingLife });
}

function assertSnapshotRejected(model, snapshot, pattern) {
  const before = stateJSON(model);
  assert.throws(() => model.acceptSnapshot(snapshot), pattern);
  assert.equal(stateJSON(model), before);
}

test('growth page, stream, classes, and explicit labels are present', () => {
  const page = fs.readFileSync(__dirname + '/page.html', 'utf8');
  const pageJS = fs.readFileSync(__dirname + '/page.js', 'utf8');
  const css = fs.readFileSync(__dirname + '/page.css', 'utf8');
  assert.match(page, /id="growth-pane"/);
  assert.match(page, /id="growth-events"/);
  assert.match(page, /%%FLYVIEW_GROWTH_JS%%/);
  assert.match(pageJS, /EventSource\('\/growth'\)/);
  for (const className of ['growth-added', 'growth-removed', 'growth-neuron', 'growth-link']) assert.match(css, new RegExp('\\.' + className));
  const renderer = fs.readFileSync(__dirname + '/growth.js', 'utf8');
  assert.match(renderer, /ADDED/);
  assert.match(renderer, /REMOVED/);
  assert.match(renderer, /NEURON/);
  assert.match(renderer, /LINK/);
});

test('added/removed and neuron/link events have distinct classes and text labels', () => {
  const document = new Document();
  const current = new growth.GrowthModel();
  current.accept(neuronEvent(1));
  current.accept(neuronEvent(2, 'remove'));
  current.accept(linkEvent(3));
  current.accept(linkEvent(4, 'remove'));
  growth.renderGrowth(document, current);
  const events = document.getElementById('growth-events').children;
  assert.equal(events.length, 4);
  assert.equal(events[0].classList.contains('growth-added'), true);
  assert.equal(events[0].classList.contains('growth-neuron'), true);
  assert.equal(events[1].classList.contains('growth-removed'), true);
  assert.equal(events[1].classList.contains('growth-neuron'), true);
  assert.equal(events[2].classList.contains('growth-added'), true);
  assert.equal(events[2].classList.contains('growth-link'), true);
  assert.equal(events[3].classList.contains('growth-removed'), true);
  assert.equal(events[3].classList.contains('growth-link'), true);
  assert.deepEqual(events.map(function (event) { return event.children[0].textContent; }), ['ADDED NEURON', 'REMOVED NEURON', 'ADDED LINK', 'REMOVED LINK']);
  assert.match(events[0].children[1].textContent, /neuron ID=9001/);
  assert.match(events[2].children[1].textContent, /link ID=8001 source=7001 destination=7002/);
  assert.match(events[3].children[1].textContent, /reason=made-up link remove/);
});

test('growth IDs, endpoints, and reasons render as escaped text', () => {
  const document = new Document();
  const current = new growth.GrowthModel();
  const injected = linkEvent(1);
  injected.reason = '<img src=x onerror=alert(1)> & <b>reason</b>';
  current.accept(injected);
  growth.renderGrowth(document, current);
  const item = document.getElementById('growth-events').children[0];
  const details = item.children[1];
  assert.equal(details.tagName, 'SPAN');
  assert.equal(details.children.length, 0);
  assert.match(details.textContent, /<img src=x onerror=alert\(1\)>/);
  assert.match(details.textContent, /source=7001 destination=7002/);
  assert.equal(growth.escapeHTML('<b>&"\''), '&lt;b&gt;&amp;&quot;&#39;');
});

test('malformed, duplicate, and older growth events preserve the last good state', () => {
  const current = new growth.GrowthModel();
  current.accept(linkEvent(1));
  current.accept(linkEvent(2));
  const before = stateJSON(current);
  assert.throws(() => current.accept('{not json'), /malformed growth event JSON/);
  const missingReason = linkEvent(3);
  missingReason.reason = '';
  assert.throws(() => current.accept(missingReason), /reason is required/);
  const badKind = linkEvent(3);
  badKind.kind = 'synapse';
  assert.throws(() => current.accept(badKind), /invalid growth kind/);
  const unsafe = linkEvent(3);
  unsafe.sequence = Number.MAX_SAFE_INTEGER + 1;
  assert.throws(() => current.accept(unsafe), /invalid growth sequence/);
  assertStale(() => current.accept(linkEvent(2)));
  assertStale(() => current.accept(linkEvent(1)));
  assert.equal(stateJSON(current), before);
  assert.throws(() => current.acceptSnapshot({ growth_generation: 2, replay_growth: [linkEvent(1, 'add', 1, true)] }), /old-life|generation/);
  assert.equal(stateJSON(current), before);
  assert.throws(() => current.acceptSnapshot({ growth_generation: 1, replay_growth: [linkEvent(3, 'add', 1, true)] }), /new_life/);
  assert.equal(stateJSON(current), before);
  assert.throws(() => current.acceptSnapshot({ growth_generation: 1, replay_growth: [linkEvent(1), linkEvent(2, 'add', 1, true)] }), /new_life/);
  assert.equal(stateJSON(current), before);
});

test('growth snapshot replay rejects duplicates and accepts a bounded current-life replay', () => {
  const current = new growth.GrowthModel();
  current.acceptSnapshot({ growth_generation: 1, replay_growth: [linkEvent(1), linkEvent(2)] });
  assert.equal(current.events.length, 2);
  assert.equal(current.latest.sequence, 2);
  const before = stateJSON(current);
  assertStale(() => current.accept(linkEvent(2)));
  assertStale(() => current.accept(linkEvent(1)));
  assert.equal(stateJSON(current), before);
});

test('growth new life clears old events and reset prevents old-life replay', () => {
  const current = new growth.GrowthModel();
  current.accept(linkEvent(1));
  current.accept(linkEvent(2));
  const next = linkEvent(1, 'add', 2, true);
  current.accept(next);
  assert.equal(current.generation, 2);
  assert.equal(current.events.length, 1);
  assert.equal(current.latest.generation, 2);
  const before = stateJSON(current);
  assertStale(() => current.accept(linkEvent(3, 'add', 1, false)));
  assert.equal(stateJSON(current), before);
  current.reset();
  assert.equal(current.events.length, 0);
  assert.equal(current.latest, null);
  assertStale(() => current.accept(linkEvent(3, 'add', 2, false)));
  const fresh = new growth.GrowthModel();
  fresh.acceptSnapshot({ growth_generation: 2, replay_growth: [next] });
  assert.equal(fresh.events.length, 1);
  assert.equal(fresh.latest.generation, 2);
  assertStale(() => fresh.accept(linkEvent(1, 'add', 1, false)));
  const oldReplay = stateJSON(fresh);
  assert.throws(() => fresh.acceptSnapshot({ growth_generation: 2, replay_growth: [linkEvent(1, 'add', 1, true)] }), /old-life|generation/);
  assert.equal(stateJSON(fresh), oldReplay);
});

test('growth sequence and generation safe-integer boundaries are enforced', () => {
  const maximum = new growth.GrowthModel();
  const event = linkEvent(Number.MAX_SAFE_INTEGER);
  event.generation = Number.MAX_SAFE_INTEGER;
  event.creation_sequence = Number.MAX_SAFE_INTEGER;
  maximum.accept(event);
  for (const field of ['sequence', 'generation']) {
    const current = new growth.GrowthModel();
    const unsafe = linkEvent(1);
    unsafe[field] = Number.MAX_SAFE_INTEGER + 1;
    assert.throws(() => current.accept(unsafe), /invalid growth/);
  }
  const zero = new growth.GrowthModel();
  const missingLife = linkEvent(1);
  delete missingLife.new_life;
  assert.throws(() => zero.accept(missingLife), /new_life flag is required/);
});

test('lead regression HISTORY_REWRITE_ACCEPTED is rejected without mutation', () => {
  const current = new growth.GrowthModel();
  current.accept(linkEvent(1));
  current.accept(linkEvent(2));
  const changed = linkEvent(1);
  changed.reason = 'tampered';
  assertSnapshotRejected(current, { growth_generation: 1, replay_growth: [changed, linkEvent(2)] }, /conflicting|history/);
});

test('lead regression SAME_GENERATION_LIFE_ACCEPTED is rejected without mutation', () => {
  const current = new growth.GrowthModel();
  current.accept(linkEvent(5));
  const initialLife = linkEvent(1, 'add', 1, true);
  assertSnapshotRejected(current, { growth_generation: 1, replay_growth: [initialLife, linkEvent(6)] }, /new_life|history|conflict/);
});

test('lead regression CONFLICTING_LATEST_ACCEPTED is rejected without mutation', () => {
  const current = new growth.GrowthModel();
  current.accept(linkEvent(1));
  current.accept(linkEvent(2));
  const conflictingLatest = linkEvent(2);
  conflictingLatest.reason = 'tampered latest';
  assertSnapshotRejected(current, {
    growth_generation: 1,
    growth: conflictingLatest,
    replay_growth: [linkEvent(1), linkEvent(2)],
  }, /latest|tail|conflict/);
});

test('lead regression NONZERO_EMPTY_ACCEPTED is rejected without mutation', () => {
  const current = new growth.GrowthModel();
  assertSnapshotRejected(current, { growth_generation: 1 }, /latest|replay|empty/);
});

test('valid bounded-tail, identical, and initial-life snapshots remain accepted', () => {
  const bounded = new growth.GrowthModel();
  bounded.accept(linkEvent(1));
  bounded.accept(linkEvent(2));
  bounded.accept(linkEvent(3));
  bounded.acceptSnapshot({ growth_generation: 1, replay_growth: [linkEvent(2), linkEvent(3)] });
  assert.deepEqual(bounded.events.map(function (event) { return event.sequence; }), [2, 3]);

  const extended = new growth.GrowthModel();
  extended.accept(linkEvent(1));
  extended.accept(linkEvent(2));
  extended.acceptSnapshot({ growth_generation: 1, growth: linkEvent(3), replay_growth: [linkEvent(2), linkEvent(3)] });
  assert.deepEqual(extended.events.map(function (event) { return event.sequence; }), [2, 3]);

  const identical = new growth.GrowthModel();
  identical.accept(linkEvent(1));
  identical.accept(linkEvent(2));
  const snapshot = { growth_generation: 1, growth: linkEvent(2), replay_growth: [linkEvent(1), linkEvent(2)] };
  const before = stateJSON(identical);
  identical.acceptSnapshot(snapshot);
  assert.equal(stateJSON(identical), before);
  identical.acceptSnapshot(snapshot);
  assert.equal(stateJSON(identical), before);

  const initialLife = new growth.GrowthModel();
  initialLife.accept(linkEvent(1, 'add', 1, true));
  initialLife.accept(linkEvent(2));
  const lifeSnapshot = { growth_generation: 1, replay_growth: [linkEvent(1, 'add', 1, true), linkEvent(2)] };
  const lifeBefore = stateJSON(initialLife);
  initialLife.acceptSnapshot(lifeSnapshot);
  assert.equal(stateJSON(initialLife), lifeBefore);
});
