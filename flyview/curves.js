(function (root, factory) {
  const api = factory();
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  root.FlyviewCurves = api;
}(typeof globalThis !== 'undefined' ? globalThis : this, function () {
  'use strict';

  const MAX_INPUT_BYTES = 1048576;
  const MAX_ROWS = 4096;
  const MAX_LABEL_BYTES = 256;
  const HEADER = [
    'generation',
    'selection_unseen_mean',
    'random_parent_unseen_mean',
    'selection_practice_mean',
    'random_parent_practice_mean',
    'selection_best',
    'random_parent_best',
  ];
  const NUMBER = /^[+-]?([0-9]+(\.[0-9]*)?|\.[0-9]+)([eE][+-]?[0-9]+)?$/;
  const GENERATION = /^[1-9][0-9]*$/;
  const SVG_NS = 'http://www.w3.org/2000/svg';
  const madeUpCSV = [
    HEADER.join(','),
    '1,2,2,1,1,made-up-g1-selection,made-up-g1-random',
    '2,1,2,3,2,made-up-g2-selection,made-up-g2-random',
    '3,1,1,2,2,made-up-g3-selection,made-up-g3-random',
    '',
  ].join('\n');

  function utf8Length(value) {
    let length = 0;
    for (let index = 0; index < value.length; index++) {
      const code = value.charCodeAt(index);
      if (code <= 0x7f) {
        length += 1;
      } else if (code <= 0x7ff) {
        length += 2;
      } else if (code >= 0xd800 && code <= 0xdbff) {
        if (index + 1 >= value.length) return -1;
        const next = value.charCodeAt(index + 1);
        if (next < 0xdc00 || next > 0xdfff) return -1;
        length += 4;
        index++;
      } else if (code >= 0xdc00 && code <= 0xdfff) {
        return -1;
      } else {
        length += 3;
      }
    }
    return length;
  }

  function parseRecords(raw) {
    const inputBytes = utf8Length(raw);
    if (inputBytes < 0) throw new Error('Evolver CSV input is not valid Unicode');
    if (inputBytes === 0) throw new Error('Evolver CSV input is empty');
    if (inputBytes > MAX_INPUT_BYTES) throw new Error('Evolver CSV input exceeds ' + MAX_INPUT_BYTES + ' bytes');
    const FIELD_START = 0;
    const UNQUOTED_FIELD = 1;
    const QUOTED_FIELD = 2;
    const AFTER_QUOTE = 3;
    let state = FIELD_START;
    const records = [];
    let record = [];
    let fieldParts = [];
    let recordActive = false;
    function finishRecord() {
      if (!recordActive) throw new Error('blank CSV record');
      record.push(fieldParts.join(''));
      fieldParts = [];
      if (record.length !== HEADER.length) throw new Error('CSV record ' + (records.length + 1) + ' has ' + record.length + ' columns, want ' + HEADER.length);
      if (records.length >= MAX_ROWS + 1) throw new Error('Evolver CSV exceeds ' + MAX_ROWS + ' data rows');
      records.push(record);
      record = [];
      state = FIELD_START;
      recordActive = false;
    }
    for (let index = 0; index < raw.length;) {
      const character = raw[index];
      if (state === QUOTED_FIELD) {
        if (character === '"') {
          if (raw[index + 1] === '"') {
            fieldParts.push('"');
            index += 2;
          } else {
            state = AFTER_QUOTE;
            index++;
          }
          continue;
        }
        if (character === '\r' && raw[index + 1] === '\n') {
          fieldParts.push('\r', '\n');
          index += 2;
          continue;
        }
        fieldParts.push(character);
        index++;
        continue;
      }
      if (character === '\r') {
        if (raw[index + 1] !== '\n') throw new Error('bare carriage return in CSV');
        finishRecord();
        index += 2;
        continue;
      }
      if (character === '\n') {
        finishRecord();
        index++;
        continue;
      }
      if (state === FIELD_START) {
        recordActive = true;
        if (character === ',') {
          record.push('');
          index++;
        } else if (character === '"') {
          state = QUOTED_FIELD;
          index++;
        } else {
          fieldParts.push(character);
          state = UNQUOTED_FIELD;
          index++;
        }
      } else if (state === UNQUOTED_FIELD) {
        if (character === ',') {
          record.push(fieldParts.join(''));
          fieldParts = [];
          state = FIELD_START;
          index++;
        } else if (character === '"') {
          throw new Error('quote in unquoted CSV field');
        } else {
          fieldParts.push(character);
          index++;
        }
      } else if (state === AFTER_QUOTE) {
        if (character !== ',') throw new Error('unexpected character after quoted CSV field');
        record.push(fieldParts.join(''));
        fieldParts = [];
        state = FIELD_START;
        index++;
      }
    }
    if (state === QUOTED_FIELD) throw new Error('unterminated quoted CSV field');
    if (recordActive) finishRecord();
    if (records.length === 0) throw new Error('Evolver CSV has no records');
    return records;
  }

  function parseGeneration(text) {
    if (!GENERATION.test(text)) throw new Error('invalid generation ' + JSON.stringify(text));
    const generation = Number(text);
    if (!Number.isSafeInteger(generation) || generation <= 0) throw new Error('generation must be a positive JavaScript-safe integer');
    return generation;
  }

  function parseScore(text) {
    if (!NUMBER.test(text)) throw new Error('invalid score ' + JSON.stringify(text));
    const score = Number(text);
    if (!Number.isFinite(score)) throw new Error('score must be finite');
    return score;
  }

  function validLabel(label) {
    const length = utf8Length(label);
    return length >= 0 && length <= MAX_LABEL_BYTES && !/[<>]/.test(label) && !label.includes('\x00');
  }

  function parseEvolverCSV(raw) {
    if (typeof raw !== 'string') throw new Error('Evolver CSV input must be text');
    const records = parseRecords(raw);
    if (records.length < 2) throw new Error('Evolver CSV requires at least one data row');
    for (let index = 0; index < HEADER.length; index++) {
      if (records[0][index] !== HEADER[index]) throw new Error('malformed Evolver CSV header column ' + (index + 1));
    }
    return records.slice(1).map(function (record, index) {
      const generation = parseGeneration(record[0]);
      if (generation !== index + 1) throw new Error('data row ' + (index + 1) + ' has generation ' + generation + ', want ' + (index + 1));
      if (!validLabel(record[5]) || !validLabel(record[6])) throw new Error('data row ' + (index + 1) + ' has an invalid best label');
      return {
        generation: generation,
        selection_unseen_mean: parseScore(record[1]),
        random_parent_unseen_mean: parseScore(record[2]),
        selection_practice_mean: parseScore(record[3]),
        random_parent_practice_mean: parseScore(record[4]),
        selection_best: record[5],
        random_parent_best: record[6],
      };
    });
  }

  function copyRow(row) {
    return {
      generation: row.generation,
      selection_unseen_mean: row.selection_unseen_mean,
      random_parent_unseen_mean: row.random_parent_unseen_mean,
      selection_practice_mean: row.selection_practice_mean,
      random_parent_practice_mean: row.random_parent_practice_mean,
      selection_best: row.selection_best,
      random_parent_best: row.random_parent_best,
    };
  }

  function CurvesModel() {
    this.rows = [];
  }

  CurvesModel.prototype.accept = function (raw) {
    const rows = parseEvolverCSV(raw);
    this.rows = rows;
    return this.rows;
  };

  CurvesModel.prototype.acceptCSV = CurvesModel.prototype.accept;

  CurvesModel.prototype.replace = function (rows) {
    this.rows = rows.map(copyRow);
  };

  CurvesModel.prototype.points = function () {
    return this.rows.map(copyRow);
  };

  function make(document, tag, className, text) {
    const element = document.createElement(tag);
    if (className) element.className = className;
    if (text !== undefined) element.textContent = String(text);
    return element;
  }

  function svgMake(document, tag, className, text) {
    const element = document.createElementNS(SVG_NS, tag);
    if (className) element.setAttribute('class', className);
    if (text !== undefined) element.textContent = String(text);
    return element;
  }

  function svgAttribute(element, name, value) {
    element.setAttribute(name, String(value));
  }

  const SERIES = [
    { key: 'selection_unseen_mean', label: 'Selection unseen', className: 'curve-selection-unseen', dash: '', marker: 'circle', colour: '#8bd5c2' },
    { key: 'random_parent_unseen_mean', label: 'Random parent unseen', className: 'curve-random-unseen', dash: '8 5', marker: 'square', colour: '#9cc8ff' },
    { key: 'selection_practice_mean', label: 'Selection practice', className: 'curve-selection-practice', dash: '2 4', marker: 'triangle', colour: '#e7b5ff' },
    { key: 'random_parent_practice_mean', label: 'Random parent practice', className: 'curve-random-practice', dash: '10 3 2 3', marker: 'diamond', colour: '#ff9b85' },
  ];

  function marker(document, series, x, y, row) {
    let element;
    if (series.marker === 'circle') {
      element = svgMake(document, 'circle', 'curve-marker curve-marker-circle');
      svgAttribute(element, 'cx', x);
      svgAttribute(element, 'cy', y);
      svgAttribute(element, 'r', 4);
    } else if (series.marker === 'square') {
      element = svgMake(document, 'rect', 'curve-marker curve-marker-square');
      svgAttribute(element, 'x', x - 4);
      svgAttribute(element, 'y', y - 4);
      svgAttribute(element, 'width', 8);
      svgAttribute(element, 'height', 8);
    } else if (series.marker === 'triangle') {
      element = svgMake(document, 'polygon', 'curve-marker curve-marker-triangle');
      svgAttribute(element, 'points', x + ',' + (y - 5) + ' ' + (x - 5) + ',' + (y + 4) + ' ' + (x + 5) + ',' + (y + 4));
    } else {
      element = svgMake(document, 'polygon', 'curve-marker curve-marker-diamond');
      svgAttribute(element, 'points', x + ',' + (y - 5) + ' ' + (x + 5) + ',' + y + ' ' + x + ',' + (y + 5) + ' ' + (x - 5) + ',' + y);
    }
    svgAttribute(element, 'data-series', series.key);
    svgAttribute(element, 'data-generation', row.generation);
    svgAttribute(element, 'data-value', row[series.key]);
    svgAttribute(element, 'data-marker', series.marker);
    return element;
  }

  function buildPlot(document, rows) {
    const svg = svgMake(document, 'svg', 'curve-svg');
    svgAttribute(svg, 'viewBox', '0 0 720 360');
    svgAttribute(svg, 'role', 'img');
    svgAttribute(svg, 'aria-labelledby', 'curves-plot-title curves-plot-desc');
    const title = svgMake(document, 'title', '', 'Made-up Evolver generation and score curves');
    svgAttribute(title, 'id', 'curves-plot-title');
    const description = svgMake(document, 'desc', '', 'Generation on the x-axis and score on the y-axis. Four labelled series use different line styles and marker shapes.');
    svgAttribute(description, 'id', 'curves-plot-desc');
    svg.appendChild(title);
    svg.appendChild(description);
    const left = 64;
    const right = 700;
    const top = 30;
    const bottom = 292;
    const firstGeneration = rows.length ? rows[0].generation : 1;
    const lastGeneration = rows.length ? rows[rows.length - 1].generation : 1;
    let minimum = 0;
    let maximum = 1;
    if (rows.length) {
      minimum = Infinity;
      maximum = -Infinity;
      rows.forEach(function (row) {
        SERIES.forEach(function (series) {
          const value = row[series.key];
          minimum = Math.min(minimum, value);
          maximum = Math.max(maximum, value);
        });
      });
      if (minimum === maximum) {
        const padding = Math.abs(minimum) * 0.1 || 1;
        minimum -= padding;
        maximum += padding;
      } else {
        const padding = (maximum - minimum) * 0.1;
        minimum -= padding;
        maximum += padding;
      }
    }
    function x(generation) {
      if (lastGeneration === firstGeneration) return (left + right) / 2;
      return left + (generation - firstGeneration) / (lastGeneration - firstGeneration) * (right - left);
    }
    function y(score) {
      return bottom - (score - minimum) / (maximum - minimum) * (bottom - top);
    }
    const xAxis = svgMake(document, 'line', 'curve-axis curve-x-axis');
    svgAttribute(xAxis, 'x1', left);
    svgAttribute(xAxis, 'y1', bottom);
    svgAttribute(xAxis, 'x2', right);
    svgAttribute(xAxis, 'y2', bottom);
    svg.appendChild(xAxis);
    const yAxis = svgMake(document, 'line', 'curve-axis curve-y-axis');
    svgAttribute(yAxis, 'x1', left);
    svgAttribute(yAxis, 'y1', top);
    svgAttribute(yAxis, 'x2', left);
    svgAttribute(yAxis, 'y2', bottom);
    svg.appendChild(yAxis);
    const xLabel = svgMake(document, 'text', 'curve-axis-label curve-x-label', 'Generation');
    svgAttribute(xLabel, 'x', (left + right) / 2);
    svgAttribute(xLabel, 'y', 338);
    svgAttribute(xLabel, 'text-anchor', 'middle');
    svg.appendChild(xLabel);
    const yLabel = svgMake(document, 'text', 'curve-axis-label curve-y-label', 'Score');
    svgAttribute(yLabel, 'x', 18);
    svgAttribute(yLabel, 'y', (top + bottom) / 2);
    svgAttribute(yLabel, 'text-anchor', 'middle');
    svg.appendChild(yLabel);
    svg.appendChild(svgMake(document, 'text', 'curve-tick curve-y-tick', String(minimum)));
    const minimumLabel = svg.children[svg.children.length - 1];
    svgAttribute(minimumLabel, 'x', left - 8);
    svgAttribute(minimumLabel, 'y', bottom + 4);
    svgAttribute(minimumLabel, 'text-anchor', 'end');
    svg.appendChild(svgMake(document, 'text', 'curve-tick curve-y-tick', String(maximum)));
    const maximumLabel = svg.children[svg.children.length - 1];
    svgAttribute(maximumLabel, 'x', left - 8);
    svgAttribute(maximumLabel, 'y', top + 4);
    svgAttribute(maximumLabel, 'text-anchor', 'end');
    rows.forEach(function (row) {
      const tick = svgMake(document, 'line', 'curve-tick-mark curve-x-tick');
      svgAttribute(tick, 'x1', x(row.generation));
      svgAttribute(tick, 'y1', bottom);
      svgAttribute(tick, 'x2', x(row.generation));
      svgAttribute(tick, 'y2', bottom + 6);
      svg.appendChild(tick);
      const label = svgMake(document, 'text', 'curve-tick curve-x-tick-label', row.generation);
      svgAttribute(label, 'x', x(row.generation));
      svgAttribute(label, 'y', bottom + 22);
      svgAttribute(label, 'text-anchor', 'middle');
      svg.appendChild(label);
    });
    SERIES.forEach(function (series) {
      const line = svgMake(document, 'polyline', 'curve-line ' + series.className);
      svgAttribute(line, 'fill', 'none');
      svgAttribute(line, 'stroke', series.colour);
      if (series.dash) svgAttribute(line, 'stroke-dasharray', series.dash);
      svgAttribute(line, 'data-series', series.key);
      svgAttribute(line, 'data-line-style', series.dash || 'solid');
      svgAttribute(line, 'points', rows.map(function (row) { return x(row.generation) + ',' + y(row[series.key]); }).join(' '));
      svg.appendChild(line);
      rows.forEach(function (row) {
        svg.appendChild(marker(document, series, x(row.generation), y(row[series.key]), row));
      });
    });
    return svg;
  }

  function buildLegend(document) {
    const legend = make(document, 'ul', 'curve-legend');
    legend.setAttribute('aria-label', 'Curve series labels and styles');
    SERIES.forEach(function (series) {
      const item = make(document, 'li', 'curve-legend-item ' + series.className);
      item.setAttribute('data-series', series.key);
      item.setAttribute('data-line-style', series.dash || 'solid');
      item.setAttribute('data-marker', series.marker);
      item.textContent = series.label + ' — ' + (series.dash || 'solid') + ' line, ' + series.marker + ' markers';
      legend.appendChild(item);
    });
    return legend;
  }

  function buildTable(document, rows) {
    const caption = make(document, 'caption', 'curve-caption', 'Made-up Evolver curve readout (text only)');
    const head = make(document, 'thead');
    const headingRow = make(document, 'tr');
    ['Generation', 'Selection unseen mean', 'Random parent unseen mean', 'Selection practice mean', 'Random parent practice mean', 'Selection best (text)', 'Random parent best (text)'].forEach(function (label) {
      const heading = make(document, 'th', '', label);
      heading.setAttribute('scope', 'col');
      headingRow.appendChild(heading);
    });
    head.appendChild(headingRow);
    const body = make(document, 'tbody');
    rows.forEach(function (row) {
      const tableRow = make(document, 'tr', 'curve-readout-row');
      tableRow.setAttribute('data-generation', row.generation);
      [row.generation, row.selection_unseen_mean, row.random_parent_unseen_mean, row.selection_practice_mean, row.random_parent_practice_mean, row.selection_best, row.random_parent_best].forEach(function (value, index) {
        const cell = make(document, 'td', index >= 5 ? 'curve-best-label' : 'curve-score', value);
        cell.setAttribute('data-column', HEADER[index]);
        tableRow.appendChild(cell);
      });
      body.appendChild(tableRow);
    });
    if (!rows.length) {
      const emptyRow = make(document, 'tr');
      const emptyCell = make(document, 'td', 'curve-empty', 'No made-up curve rows.');
      emptyCell.setAttribute('colspan', '7');
      emptyRow.appendChild(emptyCell);
      body.appendChild(emptyRow);
    }
    return [caption, head, body];
  }

  function renderCurves(document, model) {
    const plotRoot = document.getElementById('curves-plot');
    const tableRoot = document.getElementById('curves-readout');
    if (!plotRoot || !tableRoot) return;
    const rows = model && Array.isArray(model.rows) ? model.rows : [];
    const plot = buildPlot(document, rows);
    const legend = buildLegend(document);
    const tableParts = buildTable(document, rows);
    plotRoot.replaceChildren(plot, legend);
    tableRoot.replaceChildren.apply(tableRoot, tableParts);
    const status = document.getElementById('curves-status');
    if (status) status.textContent = rows.length ? rows.length + ' made-up generation row(s); demonstration only, not a training result.' : 'No made-up Evolver curve rows.';
  }

  function updateCurves(document, model, raw) {
    const rows = parseEvolverCSV(raw);
    const next = new CurvesModel();
    next.replace(rows);
    renderCurves(document, next);
    model.replace(next.rows);
    return model.rows;
  }

  function reportCurves(document, error) {
    const status = document.getElementById('curves-status');
    if (status) status.textContent = 'Curve CSV error: ' + (error && error.message ? error.message : String(error)) + '; last good curves retained.';
  }

  return {
    MAX_INPUT_BYTES: MAX_INPUT_BYTES,
    MAX_ROWS: MAX_ROWS,
    MAX_LABEL_BYTES: MAX_LABEL_BYTES,
    HEADER: HEADER.slice(),
    madeUpCSV: madeUpCSV,
    CurvesModel: CurvesModel,
    parseEvolverCSV: parseEvolverCSV,
    parseCSV: parseEvolverCSV,
    renderCurves: renderCurves,
    renderCurvePane: renderCurves,
    updateCurves: updateCurves,
    reportCurves: reportCurves,
  };
}));
