const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const winners = require('./winners.js');

const fixtureText = fs.readFileSync(__dirname + '/winners_demo.json', 'utf8');

class Element {
  constructor(tag) {
    this.tagName = tag.toUpperCase();
    this.children = [];
    this.attributes = {};
    this.className = '';
    this.textContent = '';
    this.value = '';
    this.onchange = null;
  }
  appendChild(child) { this.children.push(child); return child; }
  replaceChildren(...children) { this.children = children; this.textContent = ''; }
  setAttribute(name, value) {
    this.attributes[name] = String(value);
    if (name === 'class') this.className = String(value);
  }
  getAttribute(name) { return this.attributes[name]; }
}

class Document {
  constructor() {
    this.elements = {
      'winner-left-generation': new Element('select'),
      'winner-right-generation': new Element('select'),
      'winner-comparison': new Element('div'),
      'winners-status': new Element('p'),
    };
  }
  createElement(tag) { return new Element(tag); }
  getElementById(id) { return this.elements[id] || null; }
}

function cloneFixture() {
  return JSON.parse(fixtureText);
}

function best(root, arm, generation) {
  return root.arms[arm].generations[generation - 1].best;
}

function encode(value) {
  return JSON.stringify(value);
}

function tableParts(document) {
  const table = document.getElementById('winner-comparison').children[0];
  return {
    headings: table.children[1].children[0].children.slice(1).map(function (cell) { return cell.textContent; }),
    firstRow: table.children[2].children[0].children.slice(1).map(function (cell) { return cell.textContent; }),
  };
}

test('winner page integrates the canonical demo and accessible generation selectors', () => {
  const page = fs.readFileSync(__dirname + '/page.html', 'utf8');
  const pageJS = fs.readFileSync(__dirname + '/page.js', 'utf8');
  const assets = fs.readFileSync(__dirname + '/assets.go', 'utf8');
  assert.match(page, /id="winners-pane"/);
  assert.match(page, /id="winner-left-generation"/);
  assert.match(page, /id="winner-right-generation"/);
  assert.match(page, /id="winner-comparison"/);
  assert.match(page, /id="winners-status"/);
  assert.match(page, /%%FLYVIEW_WINNERS_JS%%/);
  assert.match(page, /%%FLYVIEW_WINNERS_DEMO%%/);
  assert.match(pageJS, /FlyviewWinners/);
  assert.match(assets, /winners_demo\.json/);
  assert.doesNotMatch(page, /https?:\/\//);
});

test('fixed demo has three generations and defaults to generations one and three', () => {
  const parsed = winners.parseWinnerJSON(fixtureText);
  assert.equal(parsed.arms.length, 2);
  assert.deepEqual(parsed.arms.map(function (arm) { return arm.generations.length; }), [3, 3]);
  assert.deepEqual(parsed.arms[0].generations.map(function (generation) { return generation.generation; }), [1, 2, 3]);
  assert.deepEqual(winners.parseWinnerJSON(winners.madeUpWinnerJSON), parsed);
  const document = new Document();
  const model = new winners.WinnerModel();
  model.accept(fixtureText);
  winners.renderWinners(document, model);
  assert.equal(document.getElementById('winner-left-generation').value, '1');
  assert.equal(document.getElementById('winner-right-generation').value, '3');
});

test('aligned generation gaps retain their explicit numbers', () => {
  const value = cloneFixture();
  value.arms[0].generations.splice(1, 1);
  value.arms[1].generations.splice(1, 1);
  const parsed = winners.parseWinnerJSON(encode(value));
  assert.deepEqual(parsed.arms.map(function (arm) { return arm.generations.map(function (generation) { return generation.generation; }); }), [[1, 3], [1, 3]]);
});

test('all four comparison columns pair the correct arm and generation', () => {
  const document = new Document();
  const model = new winners.WinnerModel();
  model.accept(fixtureText);
  winners.renderWinners(document, model);
  let parts = tableParts(document);
  assert.deepEqual(parts.headings, [
    'Left generation 1 — Selection (practice-selected parents)',
    'Left generation 1 — Random parents',
    'Right generation 3 — Selection (practice-selected parents)',
    'Right generation 3 — Random parents',
  ]);
  assert.deepEqual(parts.firstRow, [
    'made-up-g001-selection',
    'made-up-g001-random_parents',
    'made-up-g003-selection',
    'made-up-g003-random_parents',
  ]);
  document.getElementById('winner-left-generation').value = '2';
  document.getElementById('winner-right-generation').value = '1';
  winners.renderWinnerComparison(document, model);
  parts = tableParts(document);
  assert.deepEqual(parts.firstRow, [
    'made-up-g002-selection',
    'made-up-g002-random_parents',
    'made-up-g001-selection',
    'made-up-g001-random_parents',
  ]);
});

test('invalid saved genomes remain readable after a Go export', () => {
  const value = cloneFixture();
  const genome = best(value, 0, 1).genome;
  genome.valid = false;
  genome.invalid_reason = 'retained invalid saved genome';
  genome.appetite = 2;
  genome.reward_category = 'invalid-saved-category';
  genome.boundary.added_neurons = -2;
  genome.boundary.present_neurons = -3;
  genome.boundary.max_added_neurons = -4;
  genome.boundary.lifetime_new_links = -5;
  genome.boundary.present_new_links = -6;
  genome.grown_links[0].link_id = -7;
  genome.grown_links[0].strength = -3;
  assert.doesNotThrow(() => winners.parseWinnerJSON(encode(value)));
});

test('unpaired Unicode surrogates are rejected', () => {
  const malformed = fixtureText.replace('"label":"made-up-g001-selection"', '"label":"\\ud800"');
  assert.notEqual(malformed, fixtureText);
  assert.throws(() => winners.parseWinnerJSON(malformed));
});

test('cut outcomes cannot exceed failed outcomes and rejection is atomic', () => {
  const value = cloneFixture();
  const outcomes = best(value, 0, 1).practice_outcomes;
  outcomes.total = 1;
  outcomes.completed = 1;
  outcomes.failed = 0;
  outcomes.cut = 1;
  const model = new winners.WinnerModel();
  model.accept(fixtureText);
  const before = encode(model.export());
  assert.throws(() => model.accept(encode(value)));
  assert.equal(encode(model.export()), before);
});

test('mutation deltas are internally consistent and clamped events remain valid', () => {
  const clamped = cloneFixture();
  const event = best(clamped, 0, 1).mutation_log[2];
  event.before_int = 253;
  event.after_int = 255;
  event.int_delta = 8;
  event.applied_int_delta = 2;
  assert.doesNotThrow(() => winners.parseWinnerJSON(encode(clamped)));
  const badScalar = cloneFixture();
  best(badScalar, 0, 1).mutation_log[0].applied_delta = 0.01;
  const badZero = cloneFixture();
  best(badZero, 0, 1).mutation_log[2].int_delta = 0;
  const badLarge = cloneFixture();
  best(badLarge, 0, 1).mutation_log[2].int_delta = 9;
  const badApplied = cloneFixture();
  best(badApplied, 0, 1).mutation_log[2].applied_int_delta = 0;
  for (const value of [badScalar, badZero, badLarge, badApplied]) {
    assert.throws(() => winners.parseWinnerJSON(encode(value)));
  }
});

test('mutation requested scalar deltas use the Mutate bounds', () => {
  const cases = [
    ['appetite', 0.05],
    ['learning', 0.01],
    ['forgetting_recovery', 0.01],
    ['reward_magnitude', 0.01],
    ['growth_probability', 0.01],
    ['growth_rate', 0.01],
  ];
  for (const [field, limit] of cases) {
    for (const delta of [-limit, limit]) {
      const value = cloneFixture();
      const event = best(value, 0, 1).mutation_log[0];
      event.field = field;
      event.before = 0.5;
      event.after = 0.5;
      event.delta = delta;
      event.applied_delta = 0;
      assert.doesNotThrow(() => winners.parseWinnerJSON(encode(value)), field + ' ' + delta);
    }
    for (const delta of [-limit - 0.001, limit + 0.001]) {
      const value = cloneFixture();
      const event = best(value, 0, 1).mutation_log[0];
      event.field = field;
      event.before = 0.5;
      event.after = 0.5;
      event.delta = delta;
      event.applied_delta = 0;
      assert.throws(() => winners.parseWinnerJSON(encode(value)), field + ' ' + delta);
    }
  }
});

test('JavaScript reader applies the same numeric safety boundaries', () => {
  const cases = [
    ['9007199254740991', true],
    ['9007199254740991.0', true],
    ['9007199254740990.9', true],
    ['1e-320', true],
    ['9007199254740991.1', false],
    ['9007199254740991.0000000000000001', false],
    ['9007199254740992', false],
    ['1e-4000', false],
    ['1e400', false],
  ];
  for (const [raw, valid] of cases) {
    const input = fixtureText.replace('"practice_mean":0.5', '"practice_mean":' + raw);
    assert.notEqual(input, fixtureText);
    if (valid) assert.doesNotThrow(() => winners.parseWinnerJSON(input), raw);
    else assert.throws(() => winners.parseWinnerJSON(input), raw);
  }
});

test('strict JavaScript reader rejects malformed and over-limit inputs atomically', () => {
  const unknown = cloneFixture();
  unknown.unexpected = true;
  const missing = cloneFixture();
  delete missing.arms;
  const duplicateGeneration = cloneFixture();
  duplicateGeneration.arms[0].generations[1].generation = 1;
  const misaligned = cloneFixture();
  misaligned.arms[1].generations[1].generation = 3;
  const invalidGenome = cloneFixture();
  best(invalidGenome, 0, 1).genome.appetite = 2;
  const invalidMutation = cloneFixture();
  best(invalidMutation, 0, 1).mutation_log[0].field = 'not-a-field';
  const badCounts = cloneFixture();
  best(badCounts, 0, 1).practice_outcomes.completed = 3;
  const unknownNested = cloneFixture();
  best(unknownNested, 0, 1).genome.unexpected = true;
  const missingNested = cloneFixture();
  delete best(missingNested, 0, 1).genome.learning;
  const longLabel = cloneFixture();
  best(longLabel, 0, 1).genome.label = 'x'.repeat(winners.MAX_LABEL_BYTES + 1);
  const overEvents = cloneFixture();
  const originalEvent = best(overEvents, 0, 1).mutation_log[0];
  best(overEvents, 0, 1).mutation_log = Array.from({ length: winners.MAX_MUTATION_EVENTS + 1 }, () => originalEvent);
  const overRows = cloneFixture();
  overRows.arms[0].generations = Array.from({ length: winners.MAX_ROWS + 1 }, () => null);
  const overLinks = cloneFixture();
  best(overLinks, 0, 1).genome.grown_links = Array.from({ length: winners.MAX_LINKS + 1 }, () => null);
  const inputs = [
    encode(unknown), encode(missing),
    fixtureText.replace('"version":1', '"version":1,"version":1'),
    fixtureText + '{}', fixtureText + '\n',
    fixtureText.replace('"appetite":0.1', '"appetite":1e400'),
    fixtureText.replace('"generation":1', '"generation":9007199254740992'),
    fixtureText.replace('"appetite":0.1', '"appetite":9007199254740991.1'),
    fixtureText.replace('"learning":0.1', '"learning": null '),
    encode(duplicateGeneration), encode(misaligned), encode(invalidGenome), encode(invalidMutation),
    encode(badCounts), encode(unknownNested), encode(missingNested), encode(longLabel),
    encode(overEvents), encode(overRows), encode(overLinks), 'x'.repeat(winners.MAX_INPUT_BYTES + 1),
  ];
  const model = new winners.WinnerModel();
  model.accept(fixtureText);
  const before = encode(model.export());
  for (const input of inputs) {
    assert.throws(() => model.accept(input));
    assert.equal(encode(model.export()), before);
  }
});

test('malformed updates preserve the last good comparison DOM', () => {
  const document = new Document();
  const model = new winners.WinnerModel();
  winners.updateWinners(document, model, fixtureText);
  const root = document.getElementById('winner-comparison');
  const children = root.children;
  const before = encode(model.export());
  const bad = cloneFixture();
  best(bad, 0, 1).practice_outcomes.cut = 2;
  assert.throws(() => winners.updateWinners(document, model, encode(bad)));
  assert.equal(encode(model.export()), before);
  assert.strictEqual(root.children, children);
});
