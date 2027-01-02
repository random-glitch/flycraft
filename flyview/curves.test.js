const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const curves = require('./curves.js');

class Element {
  constructor(tag, namespace) {
    this.tagName = tag.toUpperCase();
    this.namespaceURI = namespace || null;
    this.children = [];
    this.attributes = {};
    this.className = '';
    this.textContent = '';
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
      'curves-plot': new Element('div'),
      'curves-readout': new Element('table'),
      'curves-status': new Element('p'),
    };
  }
  createElement(tag) { return new Element(tag); }
  createElementNS(namespace, tag) { return new Element(tag, namespace); }
  getElementById(id) { return this.elements[id] || null; }
}

const fixture = [
  curves.HEADER.join(','),
  '1,2,2,1,1,made-up-g1-selection,made-up-g1-random',
  '2,1,2,3,2,made-up-g2-selection,made-up-g2-random',
  '3,1,1,2,2,made-up-g3-selection,made-up-g3-random',
  '',
].join('\n');

function descendants(root) {
  const result = [];
  root.children.forEach(function (child) {
    result.push(child);
    result.push.apply(result, descendants(child));
  });
  return result;
}

function byClass(root, className) {
  return descendants(root).filter(function (element) {
    return element.className.split(/\s+/).includes(className);
  });
}

function readoutRows(document) {
  return document.getElementById('curves-readout').children[2].children;
}

function state(model) {
  return JSON.stringify(model.points());
}

test('curve page includes an accessible made-up pane without changing existing panes', () => {
  const page = fs.readFileSync(__dirname + '/page.html', 'utf8');
  const pageJS = fs.readFileSync(__dirname + '/page.js', 'utf8');
  const renderer = fs.readFileSync(__dirname + '/curves.js', 'utf8');
  assert.match(page, /id="game-pane"/);
  assert.match(page, /id="brain-pane"/);
  assert.match(page, /id="growth-pane"/);
  assert.match(page, /id="curves-pane"/);
  assert.match(page, /aria-labelledby="curves-heading"/);
  assert.match(page, /id="curves-plot"/);
  assert.match(page, /id="curves-readout"/);
  assert.match(page, /%%FLYVIEW_CURVES_JS%%/);
  assert.match(pageJS, /FlyviewCurves/);
  assert.match(renderer, /createElementNS/);
  assert.match(renderer, /Generation/);
  assert.match(renderer, /Score/);
  assert.match(renderer, /Selection unseen/);
  assert.match(renderer, /Random parent unseen/);
  assert.match(renderer, /Selection practice/);
  assert.match(renderer, /Random parent practice/);
  assert.doesNotMatch(renderer, /innerHTML/);
  assert.doesNotMatch(page, /https?:\/\//);
});

test('fixed made-up generations preserve both arms, ties, and regressions', () => {
  const rows = curves.parseEvolverCSV(fixture);
  assert.equal(rows.length, 3);
  assert.deepEqual(rows.map(function (row) { return row.generation; }), [1, 2, 3]);
  assert.deepEqual(rows.map(function (row) { return row.selection_unseen_mean; }), [2, 1, 1]);
  assert.deepEqual(rows.map(function (row) { return row.random_parent_unseen_mean; }), [2, 2, 1]);
  assert.deepEqual(rows.map(function (row) { return row.selection_practice_mean; }), [1, 3, 2]);
  assert.deepEqual(rows.map(function (row) { return row.random_parent_practice_mean; }), [1, 2, 2]);
  assert.equal(rows[0].selection_unseen_mean, rows[0].random_parent_unseen_mean);
  assert.equal(rows[0].selection_practice_mean, rows[0].random_parent_practice_mean);
  assert.ok(rows[1].selection_unseen_mean < rows[0].selection_unseen_mean);
  assert.ok(rows[2].selection_practice_mean < rows[1].selection_practice_mean);
  assert.deepEqual(rows.map(function (row) { return row.selection_best; }), ['made-up-g1-selection', 'made-up-g2-selection', 'made-up-g3-selection']);
  assert.deepEqual(rows.map(function (row) { return row.random_parent_best; }), ['made-up-g1-random', 'made-up-g2-random', 'made-up-g3-random']);
});

test('SVG axes, four labelled styles, markers, and exact table readback are rendered', () => {
  const document = new Document();
  const model = new curves.CurvesModel();
  curves.updateCurves(document, model, fixture);
  const plot = document.getElementById('curves-plot');
  const svg = plot.children[0];
  assert.equal(svg.tagName, 'SVG');
  assert.equal(svg.getAttribute('role'), 'img');
  assert.equal(byClass(svg, 'curve-x-axis').length, 1);
  assert.equal(byClass(svg, 'curve-y-axis').length, 1);
  assert.ok(descendants(svg).some(function (element) { return element.textContent === 'Generation'; }));
  assert.ok(descendants(svg).some(function (element) { return element.textContent === 'Score'; }));
  const lines = descendants(svg).filter(function (element) { return element.tagName === 'POLYLINE'; });
  assert.deepEqual(lines.map(function (line) { return line.getAttribute('data-series'); }), [
    'selection_unseen_mean',
    'random_parent_unseen_mean',
    'selection_practice_mean',
    'random_parent_practice_mean',
  ]);
  assert.deepEqual(lines.map(function (line) { return line.getAttribute('data-line-style'); }), ['solid', '8 5', '2 4', '10 3 2 3']);
  lines.forEach(function (line) {
    assert.equal(line.getAttribute('points').split(' ').length, 3);
  });
  const markers = descendants(svg).filter(function (element) { return element.getAttribute('data-marker'); });
  assert.equal(markers.length, 12);
  assert.deepEqual(Array.from(new Set(markers.map(function (element) { return element.getAttribute('data-marker'); }))).sort(), ['circle', 'diamond', 'square', 'triangle']);
  const legend = plot.children[1];
  assert.deepEqual(legend.children.map(function (item) { return item.getAttribute('data-series'); }), [
    'selection_unseen_mean',
    'random_parent_unseen_mean',
    'selection_practice_mean',
    'random_parent_practice_mean',
  ]);
  legend.children.forEach(function (item) { assert.match(item.textContent, /line, .* markers/); });
  const tableRows = readoutRows(document);
  assert.equal(tableRows.length, 3);
  assert.deepEqual(tableRows.map(function (row) { return row.children.map(function (cell) { return cell.textContent; }); }), [
    ['1', '2', '2', '1', '1', 'made-up-g1-selection', 'made-up-g1-random'],
    ['2', '1', '2', '3', '2', 'made-up-g2-selection', 'made-up-g2-random'],
    ['3', '1', '1', '2', '2', 'made-up-g3-selection', 'made-up-g3-random'],
  ]);
  tableRows.forEach(function (row) {
    assert.equal(row.children[5].children.length, 0);
    assert.equal(row.children[6].children.length, 0);
  });
  assert.match(document.getElementById('curves-status').textContent, /made-up/);
  assert.match(document.getElementById('curves-status').textContent, /not a training result/);
});

test('quoted existing CSV labels remain text and read back exactly', () => {
  const quoted = curves.HEADER.join(',') + '\n' +
    '1,2,2,1,1,"made-up, selection","made-up ""random"" & best"\n';
  const document = new Document();
  const model = new curves.CurvesModel();
  curves.updateCurves(document, model, quoted);
  assert.equal(model.rows[0].selection_best, 'made-up, selection');
  assert.equal(model.rows[0].random_parent_best, 'made-up "random" & best');
  const cells = readoutRows(document)[0].children;
  assert.equal(cells[5].textContent, 'made-up, selection');
  assert.equal(cells[6].textContent, 'made-up "random" & best');
  assert.equal(cells[5].children.length, 0);
  assert.equal(cells[6].children.length, 0);
});

test('malformed input is rejected atomically and preserves the last good pane', () => {
  const document = new Document();
  const model = new curves.CurvesModel();
  curves.updateCurves(document, model, fixture);
  const before = state(model);
  const plotChildren = document.getElementById('curves-plot').children;
  const tableChildren = document.getElementById('curves-readout').children;
  const badInputs = [
    fixture.replace('generation,', 'generations,'),
    fixture.replace('made-up-g1-random', 'made-up-g1-random,extra'),
    fixture.replace('1,2,2,1,1', '1,not-a-number,2,1,1'),
    fixture.replace('1,2,2,1,1', '1,NaN,2,1,1'),
    fixture.replace('1,2,2,1,1', '1,Inf,2,1,1'),
    fixture.replace('1,2,2,1,1', '0,2,2,1,1'),
    fixture.replace('1,2,2,1,1', '2,2,2,1,1'),
    fixture.replace('2,1,2,3,2', '4,1,2,3,2'),
    fixture.replace('1,2,2,1,1', '9007199254740992,2,2,1,1'),
    fixture + 'trailing-record\n',
    fixture + '\n',
    fixture.replace('made-up-g1-selection', '<img src=x onerror=alert(1)>'),
    fixture.replace('made-up-g1-selection', 'x'.repeat(curves.MAX_LABEL_BYTES + 1)),
    'x'.repeat(curves.MAX_INPUT_BYTES + 1),
    fixture.replace('1,2,2,1,1,made-up-g1-selection,made-up-g1-random', '1,2,2,1,1,"unterminated,made-up-g1-random'),
  ];
  badInputs.forEach(function (input) {
    assert.throws(function () { curves.updateCurves(document, model, input); });
    assert.equal(state(model), before);
    assert.strictEqual(document.getElementById('curves-plot').children, plotChildren);
    assert.strictEqual(document.getElementById('curves-readout').children, tableChildren);
  });
  assert.throws(function () { model.accept('not csv'); });
  assert.equal(state(model), before);
});

test('row bound is enforced independently of the input byte bound', () => {
  let input = curves.HEADER.join(',') + '\n';
  for (let generation = 1; generation <= curves.MAX_ROWS + 1; generation++) {
    input += generation + ',1,1,1,1,made-up-selection,made-up-random\n';
  }
  assert.throws(function () { curves.parseEvolverCSV(input); }, /exceeds 4096 data rows/);
});

test('valid model updates replace the pane while malformed updates do not', () => {
  const document = new Document();
  const model = new curves.CurvesModel();
  model.accept(fixture);
  curves.renderCurves(document, model);
  const replacement = fixture.replace('made-up-g3-selection', 'made-up-replacement');
  curves.updateCurves(document, model, replacement);
  assert.equal(model.rows[2].selection_best, 'made-up-replacement');
  assert.equal(readoutRows(document)[2].children[5].textContent, 'made-up-replacement');
  const before = state(model);
  assert.throws(function () { curves.updateCurves(document, model, fixture + 'bad\n'); });
  assert.equal(state(model), before);
  assert.equal(readoutRows(document)[2].children[5].textContent, 'made-up-replacement');
});
