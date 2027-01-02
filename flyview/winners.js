(function (root, factory) {
  const api = factory(root);
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  root.FlyviewWinners = api;
}(typeof globalThis !== 'undefined' ? globalThis : this, function (root) {
  'use strict';

  const VERSION = 1;
  const MAX_INPUT_BYTES = 4194304;
  const MAX_ROWS = 4096;
  const MAX_LABEL_BYTES = 256;
  const MAX_LINKS = 4096;
  const MAX_MUTATION_EVENTS = 256;
  const MAX_SAFE_INTEGER = 9007199254740991;
  const ARMS = ['selection', 'random_parents'];
  const REWARD_CATEGORIES = ['demo-reward-a', 'demo-reward-b', 'demo-reward-c'];
  const MUTATION_FIELDS = ['appetite', 'learning', 'forgetting_recovery', 'reward_category', 'reward_magnitude', 'growth_probability', 'growth_rate', 'grown_link'];
  const EXPORT_FIELDS = ['version', 'arms'];
  const ARM_FIELDS = ['arm', 'generations'];
  const GENERATION_FIELDS = ['generation', 'best'];
  const BEST_FIELDS = ['genome', 'parent_label', 'mutation_log', 'practice_mean', 'unseen_mean', 'practice_outcomes', 'unseen_outcomes'];
  const GENOME_FIELDS = ['label', 'appetite', 'learning', 'forgetting_recovery', 'reward_category', 'reward_magnitude', 'growth_probability', 'growth_rate', 'grown_links', 'boundary', 'valid', 'invalid_reason'];
  const LINK_FIELDS = ['link_id', 'source', 'destination', 'strength'];
  const BOUNDARY_FIELDS = ['original_wiring', 'body_identity', 'added_neurons', 'present_neurons', 'max_added_neurons', 'lifetime_new_links', 'present_new_links', 'firing_stop_disabled'];
  const MUTATION_FIELDS_JSON = ['field', 'link_id', 'before', 'after', 'delta', 'applied_delta', 'category_before', 'category_after', 'before_int', 'after_int', 'int_delta', 'applied_int_delta'];
  const OUTCOME_FIELDS = ['total', 'completed', 'failed', 'cut'];

  function JsonNumber(raw) {
    this.raw = raw;
    this.value = Number(raw);
  }

  function numberSafe(raw) {
    const match = /^(-?)([0-9]+)(?:\.([0-9]+))?(?:[eE]([+-]?[0-9]+))?$/.exec(raw);
    if (!match) return false;
    const exponent = Number(match[4] || '0');
    if (!Number.isSafeInteger(exponent)) return false;
    const fraction = match[3] || '';
    const digits = (match[2] + fraction).replace(/^0+/, '');
    const value = Number(raw);
    if (!Number.isFinite(value)) return false;
    if (digits === '') return true;
    if (value === 0) return false;
    const integerDigits = digits.length + exponent - fraction.length;
    const maximum = '9007199254740991';
    if (integerDigits > maximum.length) return false;
    if (integerDigits < maximum.length) return true;
    const integer = digits.slice(0, maximum.length).padEnd(maximum.length, '0');
    if (integer > maximum) return false;
    if (integer < maximum) return true;
    return !/[1-9]/.test(digits.slice(maximum.length));
  }

  function object(value) {
    return value !== null && typeof value === 'object' && !Array.isArray(value) && !(value instanceof JsonNumber);
  }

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

  function inputText(raw) {
    if (typeof raw === 'string') return raw;
    if (typeof Uint8Array !== 'undefined' && raw instanceof Uint8Array) {
      if (typeof TextDecoder === 'undefined') throw new Error('winner JSON bytes require TextDecoder');
      try { return new TextDecoder('utf-8', { fatal: true }).decode(raw); } catch (error) { throw new Error('winner JSON is not valid UTF-8'); }
    }
    if (object(raw)) {
      let text;
      try { text = JSON.stringify(raw); } catch (error) { throw new Error('winner JSON object cannot be encoded'); }
      if (typeof text === 'string') return text;
    }
    throw new Error('winner JSON input must be text, bytes, or an object');
  }

  function WinnerParser(text) {
    this.text = text;
    this.index = 0;
  }

  WinnerParser.prototype.skip = function () {
    while (this.index < this.text.length && /[ \t\r\n]/.test(this.text[this.index])) this.index++;
  };

  WinnerParser.prototype.parse = function () {
    this.skip();
    const value = this.value(0);
    if (this.index !== this.text.length) throw new Error('winner JSON has trailing data');
    return value;
  };

  WinnerParser.prototype.value = function (depth) {
    if (depth > 64) throw new Error('winner JSON nesting is too deep');
    this.skip();
    const character = this.text[this.index];
    if (character === '{') return this.objectValue(depth + 1);
    if (character === '[') return this.arrayValue(depth + 1);
    if (character === '"') return this.stringValue();
    if (character === '-' || (character >= '0' && character <= '9')) return this.numberValue();
    if (this.text.startsWith('true', this.index)) { this.index += 4; return true; }
    if (this.text.startsWith('false', this.index)) { this.index += 5; return false; }
    if (this.text.startsWith('null', this.index)) { this.index += 4; return null; }
    throw new Error('malformed winner JSON value');
  };

  WinnerParser.prototype.objectValue = function (depth) {
    this.index++;
    const result = Object.create(null);
    this.skip();
    if (this.text[this.index] === '}') { this.index++; return result; }
    while (this.index < this.text.length) {
      this.skip();
      if (this.text[this.index] !== '"') throw new Error('winner JSON object key is required');
      const key = this.stringValue();
      this.skip();
      if (this.text[this.index] !== ':') throw new Error('winner JSON colon is required');
      this.index++;
      const value = this.value(depth);
      if (Object.prototype.hasOwnProperty.call(result, key)) throw new Error('duplicate winner JSON field ' + key);
      result[key] = value;
      this.skip();
      if (this.text[this.index] === ',') { this.index++; continue; }
      if (this.text[this.index] === '}') { this.index++; return result; }
      throw new Error('unterminated winner JSON object');
    }
    throw new Error('unterminated winner JSON object');
  };

  WinnerParser.prototype.arrayValue = function (depth) {
    this.index++;
    const result = [];
    this.skip();
    if (this.text[this.index] === ']') { this.index++; return result; }
    while (this.index < this.text.length) {
      result.push(this.value(depth));
      this.skip();
      if (this.text[this.index] === ',') { this.index++; continue; }
      if (this.text[this.index] === ']') { this.index++; return result; }
      throw new Error('unterminated winner JSON array');
    }
    throw new Error('unterminated winner JSON array');
  };

  WinnerParser.prototype.stringValue = function () {
    this.index++;
    let value = '';
    while (this.index < this.text.length) {
      const character = this.text[this.index++];
      if (character === '"') {
        if (utf8Length(value) < 0) throw new Error('winner JSON string is not valid Unicode');
        return value;
      }
      if (character === '\\') {
        if (this.index >= this.text.length) throw new Error('unterminated winner JSON escape');
        const escape = this.text[this.index++];
        const simple = { '"': '"', '\\': '\\', '/': '/', b: '\b', f: '\f', n: '\n', r: '\r', t: '\t' };
        if (Object.prototype.hasOwnProperty.call(simple, escape)) {
          value += simple[escape];
          continue;
        }
        if (escape !== 'u' || this.index + 4 > this.text.length) throw new Error('invalid winner JSON escape');
        const hexadecimal = this.text.slice(this.index, this.index + 4);
        if (!/^[0-9a-fA-F]{4}$/.test(hexadecimal)) throw new Error('invalid winner JSON Unicode escape');
        value += String.fromCharCode(parseInt(hexadecimal, 16));
        this.index += 4;
        continue;
      }
      if (character.charCodeAt(0) < 0x20) throw new Error('control character in winner JSON string');
      value += character;
    }
    throw new Error('unterminated winner JSON string');
  };

  WinnerParser.prototype.numberValue = function () {
    const start = this.index;
    if (this.text[this.index] === '-') this.index++;
    if (this.text[this.index] === '0') {
      this.index++;
    } else if (this.text[this.index] >= '1' && this.text[this.index] <= '9') {
      while (this.text[this.index] >= '0' && this.text[this.index] <= '9') this.index++;
    } else {
      throw new Error('invalid winner JSON number');
    }
    if (this.text[this.index] === '.') {
      this.index++;
      if (!(this.text[this.index] >= '0' && this.text[this.index] <= '9')) throw new Error('invalid winner JSON fraction');
      while (this.text[this.index] >= '0' && this.text[this.index] <= '9') this.index++;
    }
    if (this.text[this.index] === 'e' || this.text[this.index] === 'E') {
      this.index++;
      if (this.text[this.index] === '+' || this.text[this.index] === '-') this.index++;
      if (!(this.text[this.index] >= '0' && this.text[this.index] <= '9')) throw new Error('invalid winner JSON exponent');
      while (this.text[this.index] >= '0' && this.text[this.index] <= '9') this.index++;
    }
    return new JsonNumber(this.text.slice(start, this.index));
  };

  function strictObject(value, fields) {
    if (!object(value)) throw new Error('expected winner JSON object');
    const keys = Object.keys(value);
    keys.forEach(function (key) {
      if (!fields.includes(key)) throw new Error('unknown winner JSON field ' + key);
    });
    fields.forEach(function (field) {
      if (!Object.prototype.hasOwnProperty.call(value, field)) throw new Error('missing winner JSON field ' + field);
      if (value[field] === null) throw new Error('winner JSON field ' + field + ' is null');
    });
    return value;
  }

  function strictArray(value, maximum) {
    if (!Array.isArray(value)) throw new Error('expected winner JSON array');
    if (value.length > maximum) throw new Error('winner JSON array exceeds ' + maximum + ' rows');
    return value;
  }

  function stringValue(value) {
    if (typeof value !== 'string') throw new Error('winner JSON string field is required');
    return value;
  }

  function booleanValue(value) {
    if (typeof value !== 'boolean') throw new Error('winner JSON boolean field is required');
    return value;
  }

  function integerValue(value) {
    if (!(value instanceof JsonNumber) || !/^-?(0|[1-9][0-9]*)$/.test(value.raw)) throw new Error('winner JSON integer field is required');
    if (!Number.isSafeInteger(value.value) || Math.abs(value.value) > MAX_SAFE_INTEGER) throw new Error('winner JSON integer is unsafe');
    return value.value;
  }

  function floatValue(value) {
    if (!(value instanceof JsonNumber)) throw new Error('winner JSON number field is required');
    if (!numberSafe(value.raw)) throw new Error('winner JSON number is non-finite or unsafe');
    return value.value;
  }

  function validLabel(value, allowEmpty) {
    const length = utf8Length(value);
    if (length < 0 || length > MAX_LABEL_BYTES || /[<>]/.test(value) || value.includes('\x00')) return false;
    return allowEmpty || value.length !== 0;
  }

  function requireLabel(value, allowEmpty, name) {
    if (!validLabel(value, allowEmpty)) throw new Error('invalid winner label in ' + name);
  }

  function validateGenome(genome) {
    requireLabel(genome.label, false, 'genome');
    requireLabel(genome.reward_category, true, 'reward category');
    requireLabel(genome.boundary.original_wiring, true, 'original wiring');
    requireLabel(genome.boundary.body_identity, true, 'body identity');
    requireLabel(genome.invalid_reason, true, 'invalid reason');
    if (genome.valid && !REWARD_CATEGORIES.includes(genome.reward_category)) throw new Error('invalid reward category');
    if (genome.valid && genome.invalid_reason !== '') throw new Error('valid genome has an invalid reason');
    if (!genome.valid && genome.invalid_reason === '') throw new Error('invalid genome has no reason');
    const scalars = [genome.appetite, genome.learning, genome.forgetting_recovery, genome.reward_magnitude, genome.growth_probability, genome.growth_rate];
    scalars.forEach(function (value) {
      if (!Number.isFinite(value) || Math.abs(value) > MAX_SAFE_INTEGER) throw new Error('unsafe genome scalar');
      if (genome.valid && (value < 0 || value > 1)) throw new Error('genome scalar is outside [0,1]');
    });
    const boundary = genome.boundary;
    const integers = [boundary.added_neurons, boundary.present_neurons, boundary.max_added_neurons, boundary.lifetime_new_links, boundary.present_new_links];
    integers.forEach(function (value) {
      if (!Number.isSafeInteger(value)) throw new Error('invalid genome boundary count');
    });
    if (genome.valid) {
      if (integers.some(function (value) { return value < 0; })) throw new Error('invalid genome boundary count');
      if (boundary.added_neurons > 625 || boundary.present_neurons > 625 || boundary.max_added_neurons > 625 || boundary.added_neurons > boundary.max_added_neurons || boundary.present_neurons > boundary.added_neurons) throw new Error('invalid neuron boundary');
      if (boundary.lifetime_new_links > MAX_LINKS || boundary.present_new_links > boundary.lifetime_new_links || boundary.present_new_links !== genome.grown_links.length) throw new Error('invalid link boundary');
      if (boundary.firing_stop_disabled) throw new Error('valid genome has firing stop disabled');
    }
    if (genome.grown_links.length > MAX_LINKS) throw new Error('too many grown links');
    const ids = new Set();
    const pairs = new Set();
    const degree = new Map();
    genome.grown_links.forEach(function (link) {
      if (!Number.isSafeInteger(link.link_id) || !Number.isSafeInteger(link.strength)) throw new Error('invalid grown link');
      requireLabel(link.source, !genome.valid, 'link source');
      requireLabel(link.destination, !genome.valid, 'link destination');
      if (!genome.valid) return;
      if (link.strength < 0 || link.strength > 255) throw new Error('invalid grown link');
      if (ids.has(link.link_id)) throw new Error('duplicate grown link ID');
      ids.add(link.link_id);
      const pair = link.source + '\x00' + link.destination;
      if (pairs.has(pair)) throw new Error('duplicate grown link endpoints');
      pairs.add(pair);
      degree.set(link.source, (degree.get(link.source) || 0) + 1);
      degree.set(link.destination, (degree.get(link.destination) || 0) + 1);
      if (degree.get(link.source) > 8 || degree.get(link.destination) > 8) throw new Error('grown link endpoint degree exceeds eight');
    });
  }

  function validateMutation(event, valid) {
    if (!MUTATION_FIELDS.includes(event.field)) throw new Error('unknown mutation field');
    const floats = [event.before, event.after, event.delta, event.applied_delta];
    floats.forEach(function (value) {
      if (!Number.isFinite(value) || Math.abs(value) > MAX_SAFE_INTEGER) throw new Error('unsafe mutation number');
    });
    const integers = [event.link_id, event.before_int, event.after_int, event.int_delta, event.applied_int_delta];
    integers.forEach(function (value) {
      if (!Number.isSafeInteger(value)) throw new Error('unsafe mutation integer');
    });
    if (event.field === 'reward_category') {
      requireLabel(event.category_before, true, 'category before');
      requireLabel(event.category_after, true, 'category after');
    }
    if (event.field === 'grown_link') {
      if (floats.some(function (value) { return value !== 0; }) || event.category_before !== '' || event.category_after !== '') throw new Error('invalid grown-link mutation');
      if (event.after_int < 0 || event.after_int > 255 || valid && (event.before_int < 0 || event.before_int > 255)) throw new Error('invalid grown-link mutation counts');
      if (event.applied_int_delta !== event.after_int - event.before_int) throw new Error('invalid grown-link mutation applied delta');
      if (event.int_delta === 0 || event.int_delta < -8 || event.int_delta > 8) throw new Error('invalid grown-link requested delta');
      return;
    }
    if (event.field === 'reward_category') {
      if (event.link_id !== 0 || floats.some(function (value) { return value !== 0; }) || [event.before_int, event.after_int, event.int_delta, event.applied_int_delta].some(function (value) { return value !== 0; })) throw new Error('invalid category mutation');
      if (!REWARD_CATEGORIES.includes(event.category_after) || event.category_before === event.category_after) throw new Error('invalid category mutation labels');
      if (valid && !REWARD_CATEGORIES.includes(event.category_before)) throw new Error('invalid category mutation labels');
      return;
    }
    if (event.link_id !== 0 || event.category_before !== '' || event.category_after !== '' || [event.before_int, event.after_int, event.int_delta, event.applied_int_delta].some(function (value) { return value !== 0; })) throw new Error('scalar mutation has unrelated fields');
    const limit = event.field === 'appetite' ? 0.05 : 0.01;
    if (event.delta < -limit || event.delta > limit) throw new Error('invalid scalar requested delta');
    if (event.applied_delta !== event.after - event.before) throw new Error('scalar mutation applied delta does not match before and after');
    if (event.after < 0 || event.after > 1 || valid && (event.before < 0 || event.before > 1)) throw new Error('scalar mutation value is outside [0,1]');
  }

  function validateCounts(counts) {
    const values = [counts.total, counts.completed, counts.failed, counts.cut];
    values.forEach(function (value) {
      if (!Number.isSafeInteger(value) || value < 0) throw new Error('invalid outcome count');
    });
    if (counts.completed > counts.total || counts.failed > counts.total || counts.completed !== counts.total - counts.failed || counts.cut > counts.total || counts.cut > counts.failed) throw new Error('inconsistent outcome counts');
  }

  function validateBest(best) {
    validateGenome(best.genome);
    requireLabel(best.parent_label, false, 'parent');
    if (best.mutation_log.length > MAX_MUTATION_EVENTS) throw new Error('too many mutation events');
    best.mutation_log.forEach(function (event) { validateMutation(event, best.genome.valid); });
    [best.practice_mean, best.unseen_mean].forEach(function (value) {
      if (!Number.isFinite(value) || value < 0 || Math.abs(value) > MAX_SAFE_INTEGER) throw new Error('invalid winner mean');
    });
    validateCounts(best.practice_outcomes);
    validateCounts(best.unseen_outcomes);
  }

  function parseLink(value) {
    strictObject(value, LINK_FIELDS);
    return { link_id: integerValue(value.link_id), source: stringValue(value.source), destination: stringValue(value.destination), strength: integerValue(value.strength) };
  }

  function parseBoundary(value) {
    strictObject(value, BOUNDARY_FIELDS);
    return {
      original_wiring: stringValue(value.original_wiring), body_identity: stringValue(value.body_identity),
      added_neurons: integerValue(value.added_neurons), present_neurons: integerValue(value.present_neurons),
      max_added_neurons: integerValue(value.max_added_neurons), lifetime_new_links: integerValue(value.lifetime_new_links),
      present_new_links: integerValue(value.present_new_links), firing_stop_disabled: booleanValue(value.firing_stop_disabled),
    };
  }

  function parseGenome(value) {
    strictObject(value, GENOME_FIELDS);
    const genome = {
      label: stringValue(value.label), appetite: floatValue(value.appetite), learning: floatValue(value.learning),
      forgetting_recovery: floatValue(value.forgetting_recovery), reward_category: stringValue(value.reward_category),
      reward_magnitude: floatValue(value.reward_magnitude), growth_probability: floatValue(value.growth_probability),
      growth_rate: floatValue(value.growth_rate), grown_links: strictArray(value.grown_links, MAX_LINKS).map(parseLink),
      boundary: parseBoundary(value.boundary), valid: booleanValue(value.valid), invalid_reason: stringValue(value.invalid_reason),
    };
    validateGenome(genome);
    return genome;
  }

  function parseMutation(value) {
    strictObject(value, MUTATION_FIELDS_JSON);
    const event = {
      field: stringValue(value.field), link_id: integerValue(value.link_id), before: floatValue(value.before),
      after: floatValue(value.after), delta: floatValue(value.delta), applied_delta: floatValue(value.applied_delta),
      category_before: stringValue(value.category_before), category_after: stringValue(value.category_after),
      before_int: integerValue(value.before_int), after_int: integerValue(value.after_int),
      int_delta: integerValue(value.int_delta), applied_int_delta: integerValue(value.applied_int_delta),
    };
    return event;
  }

  function parseCounts(value) {
    strictObject(value, OUTCOME_FIELDS);
    const counts = { total: integerValue(value.total), completed: integerValue(value.completed), failed: integerValue(value.failed), cut: integerValue(value.cut) };
    validateCounts(counts);
    return counts;
  }

  function parseBest(value) {
    strictObject(value, BEST_FIELDS);
    const best = {
      genome: parseGenome(value.genome), parent_label: stringValue(value.parent_label),
      mutation_log: strictArray(value.mutation_log, MAX_MUTATION_EVENTS).map(parseMutation),
      practice_mean: floatValue(value.practice_mean), unseen_mean: floatValue(value.unseen_mean),
      practice_outcomes: parseCounts(value.practice_outcomes), unseen_outcomes: parseCounts(value.unseen_outcomes),
    };
    validateBest(best);
    return best;
  }

  function parseGeneration(value) {
    strictObject(value, GENERATION_FIELDS);
    return { generation: integerValue(value.generation), best: parseBest(value.best) };
  }

  function parseArm(value) {
    strictObject(value, ARM_FIELDS);
    return { arm: stringValue(value.arm), generations: strictArray(value.generations, MAX_ROWS).map(parseGeneration) };
  }

  function parseExport(value) {
    strictObject(value, EXPORT_FIELDS);
    const version = integerValue(value.version);
    if (version !== VERSION) throw new Error('unsupported winner JSON version');
    const armValues = strictArray(value.arms, 2);
    if (armValues.length !== 2) throw new Error('winner export requires exactly two arms');
    const arms = armValues.map(parseArm);
    if (arms[0].arm !== ARMS[0] || arms[1].arm !== ARMS[1]) throw new Error('winner arms are missing, duplicated, or misidentified');
    if (arms[0].generations.length !== arms[1].generations.length) throw new Error('arms have misaligned generation counts');
    let previous = 0;
    arms[0].generations.forEach(function (generation, index) {
      const other = arms[1].generations[index];
      if (generation.generation <= 0 || other.generation <= 0 || generation.generation !== other.generation || (index > 0 && generation.generation <= previous)) throw new Error('duplicate, non-increasing, or misaligned generation');
      previous = generation.generation;
    });
    return { version: version, arms: arms };
  }

  function parseWinnerJSON(raw) {
    const text = inputText(raw);
    const length = utf8Length(text);
    if (length < 0) throw new Error('winner JSON is not valid Unicode');
    if (length === 0) throw new Error('winner JSON is empty');
    if (length > MAX_INPUT_BYTES) throw new Error('winner JSON exceeds ' + MAX_INPUT_BYTES + ' bytes');
    return parseExport(new WinnerParser(text).parse());
  }

  function copyExport(value) {
    return parseWinnerJSON(value);
  }

  function WinnerModel() {
    this.value = null;
  }

  WinnerModel.prototype.accept = function (raw) {
    const parsed = parseWinnerJSON(raw);
    this.value = parsed;
    return this.export();
  };

  WinnerModel.prototype.replace = function (value) {
    this.value = copyExport(value);
  };

  WinnerModel.prototype.export = function () {
    return this.value ? copyExport(this.value) : null;
  };

  function madeUpWinnerJSON() {
    if (root && typeof root.FlyviewWinnerDemo === 'string') return root.FlyviewWinnerDemo;
    if (typeof require === 'function' && typeof __dirname !== 'undefined') {
      return require('node:fs').readFileSync(__dirname + '/winners_demo.json', 'utf8');
    }
    return null;
  }

  function make(document, tag, className, text) {
    const element = document.createElement(tag);
    if (className) element.className = className;
    if (text !== undefined) element.textContent = String(text);
    return element;
  }

  function textList(document, values, emptyText) {
    if (!values.length) return make(document, 'p', 'winner-empty', emptyText);
    const list = make(document, 'ul', 'winner-list');
    values.forEach(function (value) { list.appendChild(make(document, 'li', 'winner-list-item', value)); });
    return list;
  }

  function countsText(counts) {
    return 'total=' + counts.total + ' completed=' + counts.completed + ' failed=' + counts.failed + ' cut=' + counts.cut;
  }

  function mutationText(event) {
    return 'field=' + event.field + ' link_id=' + event.link_id + ' before=' + event.before + ' after=' + event.after + ' delta=' + event.delta + ' applied_delta=' + event.applied_delta + ' category_before=' + event.category_before + ' category_after=' + event.category_after + ' before_int=' + event.before_int + ' after_int=' + event.after_int + ' int_delta=' + event.int_delta + ' applied_int_delta=' + event.applied_int_delta;
  }

  function winnerRows(document, best) {
    const genome = best.genome;
    const boundary = genome.boundary;
    const links = genome.grown_links.map(function (link) {
      return 'link_id=' + link.link_id + ' source=' + link.source + ' destination=' + link.destination + ' strength=' + link.strength;
    });
    const events = best.mutation_log.map(mutationText);
    return [
      ['Genome label', genome.label],
      ['Parent label', best.parent_label],
      ['Appetite', genome.appetite],
      ['Learning', genome.learning],
      ['Forgetting/recovery', genome.forgetting_recovery],
      ['Reward category', genome.reward_category],
      ['Reward magnitude', genome.reward_magnitude],
      ['Growth probability', genome.growth_probability],
      ['Growth rate', genome.growth_rate],
      ['Valid', genome.valid],
      ['Invalid reason', genome.invalid_reason || 'none'],
      ['Boundary original wiring', boundary.original_wiring || 'none'],
      ['Boundary body identity', boundary.body_identity || 'none'],
      ['Boundary added neurons', boundary.added_neurons],
      ['Boundary present neurons', boundary.present_neurons],
      ['Boundary maximum added neurons', boundary.max_added_neurons],
      ['Boundary lifetime new links', boundary.lifetime_new_links],
      ['Boundary present new links', boundary.present_new_links],
      ['Boundary firing stop disabled', boundary.firing_stop_disabled],
      ['Grown links', textList(document, links, 'none')],
      ['Mutation events', textList(document, events, 'none')],
      ['Practice mean', best.practice_mean],
      ['Unseen mean', best.unseen_mean],
      ['Practice outcome counts', countsText(best.practice_outcomes)],
      ['Unseen outcome counts', countsText(best.unseen_outcomes)],
    ];
  }

  function armLabel(arm) {
    return arm === 'selection' ? 'Selection (practice-selected parents)' : 'Random parents';
  }

  function renderWinnerComparison(document, model) {
    const root = document.getElementById('winner-comparison');
    const leftSelect = document.getElementById('winner-left-generation');
    const rightSelect = document.getElementById('winner-right-generation');
    const status = document.getElementById('winners-status');
    if (!root || !leftSelect || !rightSelect) return;
    const value = model && model.value;
    if (!value || !value.arms || value.arms.length !== 2) {
      root.replaceChildren();
      if (status) status.textContent = 'No made-up winner demonstration data.';
      return;
    }
    const leftGeneration = Number(leftSelect.value);
    const rightGeneration = Number(rightSelect.value);
    const leftSelection = value.arms[0].generations.find(function (generation) { return generation.generation === leftGeneration; });
    const leftRandom = value.arms[1].generations.find(function (generation) { return generation.generation === leftGeneration; });
    const rightSelection = value.arms[0].generations.find(function (generation) { return generation.generation === rightGeneration; });
    const rightRandom = value.arms[1].generations.find(function (generation) { return generation.generation === rightGeneration; });
    if (!leftSelection || !leftRandom || !rightSelection || !rightRandom) {
      root.replaceChildren();
      if (status) status.textContent = 'Select two available made-up generations.';
      return;
    }
    const selected = [
      { side: 'Left', generation: leftGeneration, best: leftSelection.best, arm: value.arms[0] },
      { side: 'Left', generation: leftGeneration, best: leftRandom.best, arm: value.arms[1] },
      { side: 'Right', generation: rightGeneration, best: rightSelection.best, arm: value.arms[0] },
      { side: 'Right', generation: rightGeneration, best: rightRandom.best, arm: value.arms[1] },
    ];
    const table = make(document, 'table', 'winner-table');
    table.appendChild(make(document, 'caption', 'winner-caption', 'Made-up saved-winner comparison; demonstration data only, not a training result.'));
    const head = make(document, 'thead');
    const headingRow = make(document, 'tr');
    headingRow.appendChild(make(document, 'th', '', 'Field'));
    selected.forEach(function (item) {
      const heading = make(document, 'th', '', item.side + ' generation ' + item.generation + ' — ' + armLabel(item.arm.arm));
      heading.setAttribute('scope', 'col');
      headingRow.appendChild(heading);
    });
    head.appendChild(headingRow);
    table.appendChild(head);
    const body = make(document, 'tbody');
    const rows = selected.map(function (item) { return winnerRows(document, item.best); });
    rows[0].forEach(function (row, index) {
      const tableRow = make(document, 'tr', 'winner-row');
      const heading = make(document, 'th', '', row[0]);
      heading.setAttribute('scope', 'row');
      tableRow.appendChild(heading);
      rows.forEach(function (rowSet) {
        const cell = make(document, 'td', 'winner-value');
        const cellValue = rowSet[index][1];
        if (cellValue && typeof cellValue === 'object') cell.appendChild(cellValue);
        else cell.textContent = String(cellValue);
        tableRow.appendChild(cell);
      });
      body.appendChild(tableRow);
    });
    table.appendChild(body);
    root.replaceChildren(table);
    if (status) status.textContent = 'Made-up three-generation demonstration data; not a training result. Left=' + leftGeneration + ', right=' + rightGeneration + '.';
  }

  function renderWinners(document, model) {
    const leftSelect = document.getElementById('winner-left-generation');
    const rightSelect = document.getElementById('winner-right-generation');
    if (!leftSelect || !rightSelect) return;
    const value = model && model.value;
    if (!value || !value.arms || !value.arms[0].generations.length) {
      renderWinnerComparison(document, model);
      return;
    }
    const generations = value.arms[0].generations;
    function setup(select, defaultGeneration) {
      const previous = select.value;
      const options = generations.map(function (generation) {
        const option = make(document, 'option', '', 'Generation ' + generation.generation);
        option.value = String(generation.generation);
        return option;
      });
      select.replaceChildren.apply(select, options);
      const available = generations.some(function (generation) { return String(generation.generation) === String(previous); });
      select.value = String(available ? previous : defaultGeneration);
      select.onchange = function () { renderWinnerComparison(document, model); };
    }
    setup(leftSelect, generations[0].generation);
    setup(rightSelect, generations[generations.length - 1].generation);
    renderWinnerComparison(document, model);
  }

  function updateWinners(document, model, raw) {
    const parsed = parseWinnerJSON(raw);
    const next = new WinnerModel();
    next.replace(parsed);
    renderWinners(document, next);
    model.replace(parsed);
    return model.export();
  }

  function reportWinners(document, error) {
    const status = document.getElementById('winners-status');
    if (status) status.textContent = 'Winner JSON error: ' + (error && error.message ? error.message : String(error)) + '; last good comparison retained.';
  }

  return {
    VERSION: VERSION,
    MAX_INPUT_BYTES: MAX_INPUT_BYTES,
    MAX_ROWS: MAX_ROWS,
    MAX_LABEL_BYTES: MAX_LABEL_BYTES,
    MAX_LINKS: MAX_LINKS,
    MAX_MUTATION_EVENTS: MAX_MUTATION_EVENTS,
    ARMS: ARMS.slice(),
    get madeUpWinnerJSON() { return madeUpWinnerJSON(); },
    WinnerModel: WinnerModel,
    parseWinnerJSON: parseWinnerJSON,
    parseWinnerExport: parseWinnerJSON,
    renderWinners: renderWinners,
    renderWinnerComparison: renderWinnerComparison,
    updateWinners: updateWinners,
    reportWinners: reportWinners,
  };
}));
