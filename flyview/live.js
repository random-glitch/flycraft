(function (root, factory) {
  const api = factory();
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  root.FlyviewLive = api;
}(typeof globalThis !== 'undefined' ? globalThis : this, function () {
  'use strict';

  const maxUint32 = 4294967295;

  function finite(value) {
    return typeof value === 'number' && Number.isFinite(value);
  }

  function object(value) {
    return value !== null && typeof value === 'object' && !Array.isArray(value);
  }

  function parseObject(raw) {
    let value = raw;
    if (typeof raw === 'string') {
      try { value = JSON.parse(raw); } catch (error) { throw new Error('malformed event JSON'); }
    }
    if (!object(value)) throw new Error('event must be an object');
    return value;
  }

  function safeID(value) {
    return Number.isSafeInteger(value) && value >= 0 && value <= maxUint32;
  }

  function safeSequence(value) {
    return Number.isSafeInteger(value) && value > 0 && value <= Number.MAX_SAFE_INTEGER;
  }

  function stale(message) {
    const error = new Error(message);
    error.code = 'STALE_EVENT';
    return error;
  }

  function validState(state, requireJump) {
    if (!object(state) || !Array.isArray(state.position) || state.position.length !== 3 || !state.position.every(finite)) return false;
    if (!finite(state.health) || !finite(state.hunger) || !finite(state.yaw)) return false;
    if (state.keys !== undefined && (!object(state.keys) || !Object.values(state.keys).every(function (value) { return typeof value === 'boolean'; }))) return false;
    if (requireJump && (!object(state.keys) || typeof state.keys.jump !== 'boolean')) return false;
    return true;
  }

  function parseGroups(raw) {
    if (!Array.isArray(raw) || raw.length === 0) throw new Error('missing or empty group catalogue');
    const groups = raw.map(function (group, index) {
      if (!Array.isArray(group)) throw new Error('group ' + index + ' must be an array');
      if (!group.every(safeID)) throw new Error('invalid cell ID in group ' + index);
      return group.slice();
    });
    if (groups[0].length !== 0) throw new Error('input group 0 must be empty');
    return groups;
  }

  function parseReadout(raw) {
    if (!Array.isArray(raw)) throw new Error('missing readout catalogue');
    const seen = new Set();
    const kinds = new Set(['escape', 'turn', 'walk', 'feed', 'memory', 'other']);
    return raw.map(function (cell, index) {
      if (!object(cell) || !safeID(cell.id)) throw new Error('invalid readout cell ' + index);
      if (seen.has(cell.id)) throw new Error('duplicate readout cell ID ' + cell.id);
      seen.add(cell.id);
      const kind = cell.kind === undefined ? 'other' : cell.kind;
      if (!kinds.has(kind)) throw new Error('invalid readout kind ' + kind);
      if (cell.name !== undefined && typeof cell.name !== 'string') throw new Error('invalid readout name ' + index);
      if (cell.side !== undefined && cell.side !== '' && cell.side !== 'left' && cell.side !== 'right') throw new Error('invalid readout side ' + index);
      const parsed = { id: cell.id, name: cell.name || 'cell ' + (index + 1), kind: kind };
      if (cell.side !== undefined) parsed.side = cell.side;
      return parsed;
    });
  }

  function validateTickCatalogue(tick, readout, groups) {
    const cells = parseReadout(readout);
    const catalogue = parseGroups(groups);
    if (tick.readout_ids.length !== cells.length) throw new Error('readout count does not match catalogue');
    for (let index = 0; index < cells.length; index++) {
      if (tick.readout_ids[index] !== cells[index].id) throw new Error('readout ID order does not match catalogue at ' + index);
    }
    if (tick.sensors.length !== catalogue.length) throw new Error('strength count does not match group catalogue');
    return { readout: cells, groups: catalogue };
  }

  function parseTick(raw, readout, groups) {
    const tick = parseObject(raw);
    if (!Array.isArray(tick.readout_ids) || !Array.isArray(tick.counts) || tick.readout_ids.length !== tick.counts.length) throw new Error('readout ID/count mismatch');
    if (!Number.isSafeInteger(tick.sequence) || tick.sequence <= 0 || tick.sequence > Number.MAX_SAFE_INTEGER) throw new Error('invalid tick sequence');
    if (!safeSequence(tick.generation)) throw new Error('invalid tick generation');
    if (!tick.readout_ids.every(safeID)) throw new Error('invalid readout ID');
    if (!tick.counts.every(function (count) { return Number.isSafeInteger(count) && count >= 0 && count <= maxUint32; })) throw new Error('invalid readout count');
    if (!Array.isArray(tick.sensors) || tick.sensors.length === 0 || tick.sensors[0] !== 0 || !tick.sensors.every(function (value) { return finite(value) && value >= 0; })) throw new Error('invalid sensor values or nonzero group 0');
    if (tick.new_life !== undefined && typeof tick.new_life !== 'boolean') throw new Error('invalid new-life flag');
    if (!validState(tick.pre, false) || !validState(tick.post, true)) throw new Error('missing or malformed pre/post state');
    if (readout !== undefined || groups !== undefined) validateTickCatalogue(tick, readout, groups);
    return tick;
  }

  function safeImage(image) {
    if (typeof image !== 'string') return false;
    const prefixes = ['data:image/png;base64,', 'data:image/jpeg;base64,', 'data:image/webp;base64,'];
    const prefix = prefixes.find(function (candidate) { return image.startsWith(candidate); });
    if (!prefix) return false;
    const encoded = image.slice(prefix.length);
    return encoded.length > 0 && encoded.length <= 16777216 && encoded.length % 4 === 0 && /^[A-Za-z0-9+/]*={0,2}$/.test(encoded);
  }

  function parseFrame(raw) {
    const frame = parseObject(raw);
    if (!Number.isSafeInteger(frame.sequence) || frame.sequence <= 0 || frame.sequence > Number.MAX_SAFE_INTEGER) throw new Error('invalid frame sequence');
    if (!safeImage(frame.image)) throw new Error('unsafe or malformed frame image');
    if ((frame.width === undefined && frame.height !== undefined) || (frame.height === undefined && frame.width !== undefined)) throw new Error('incomplete frame dimensions');
    if (frame.width !== undefined && (!Number.isSafeInteger(frame.width) || frame.width <= 0 || !Number.isSafeInteger(frame.height) || frame.height <= 0)) throw new Error('invalid frame dimensions');
    if (!safeSequence(frame.generation)) throw new Error('invalid frame generation');
    return frame;
  }

  function LiveModel(readout, groups) {
    this.readout = readout === undefined ? [] : parseReadout(readout);
    this.groups = groups === undefined ? null : parseGroups(groups);
    this.tick = null;
    this.frame = null;
    this.generation = 0;
    this.minGeneration = 1;
    this.tickSequences = new Map();
    this.frameSequences = new Map();
    this.awaitingLife = false;
  }

  LiveModel.prototype.validateTick = function (tick) {
    return validateTickCatalogue(tick, this.readout, this.groups);
  };

  LiveModel.prototype.acceptTick = function (raw) {
    const tick = parseTick(raw);
    this.validateTick(tick);
    if (tick.generation < this.minGeneration || (this.generation !== 0 && tick.generation < this.generation)) throw stale('older tick generation ' + tick.generation);
    if (this.awaitingLife && !tick.new_life) throw stale('waiting for an explicit new-life tick');
    if (tick.generation > this.generation && this.generation !== 0 && !tick.new_life) throw new Error('tick generation changed without new_life');
    const hasPriorLife = this.tick !== null || this.frame !== null || this.tickSequences.has(tick.generation) || this.frameSequences.has(tick.generation);
    if (tick.new_life && hasPriorLife && tick.generation <= this.generation) throw new Error('new_life must mark a later generation');
    const previousSequence = this.tickSequences.get(tick.generation) || 0;
    if (tick.sequence <= previousSequence) throw stale('duplicate or older tick sequence ' + tick.sequence);
    if (tick.new_life && this.tickSequences.has(tick.generation)) throw new Error('new_life repeated within generation ' + tick.generation);
    if (tick.generation > this.generation) {
      this.generation = tick.generation;
      this.frame = null;
    }
    this.tickSequences.set(tick.generation, tick.sequence);
    this.tick = tick;
    if (tick.new_life) this.awaitingLife = false;
    return tick;
  };

  LiveModel.prototype.acceptFrame = function (raw) {
    const frame = parseFrame(raw);
    if (frame.generation < this.minGeneration || (this.generation !== 0 && frame.generation < this.generation)) throw stale('older frame generation ' + frame.generation);
    if (this.awaitingLife) throw stale('waiting for an explicit new-life tick');
    const previousSequence = this.frameSequences.get(frame.generation) || 0;
    if (frame.sequence <= previousSequence) throw stale('duplicate or older frame sequence ' + frame.sequence);
    if (frame.generation > this.generation) {
      if (this.generation !== 0 && (this.tick || this.tickSequences.has(this.generation))) throw new Error('frame generation changed without a new-life tick');
      this.generation = frame.generation;
      this.tick = null;
    }
    this.frameSequences.set(frame.generation, frame.sequence);
    this.frame = frame;
    return frame;
  };

  LiveModel.prototype.acceptSnapshot = function (raw) {
    const snapshot = parseObject(raw);
    const readout = parseReadout(snapshot.readout);
    const groups = parseGroups(snapshot.groups);
    if (snapshot.closed !== undefined && typeof snapshot.closed !== 'boolean') throw new Error('invalid closed flag');
    const hasGeneration = snapshot.generation !== undefined;
    let tick = null;
    let frame = null;
    if (snapshot.tick !== undefined && snapshot.tick !== null) {
      tick = parseTick(snapshot.tick, readout, groups);
    }
    if (snapshot.frame !== undefined && snapshot.frame !== null) frame = parseFrame(snapshot.frame);
    let generation = hasGeneration ? snapshot.generation : 0;
    if (!hasGeneration) {
      if (tick && frame && tick.generation !== frame.generation) throw new Error('snapshot tick and frame generations differ');
      generation = tick ? tick.generation : (frame ? frame.generation : 0);
    } else {
      if ((tick && tick.generation !== generation) || (frame && frame.generation !== generation)) throw new Error('snapshot generation does not match its events');
    }
    const initialEmpty = !tick && !frame && generation === 0 && this.generation === 0 &&
      !this.awaitingLife && this.tick === null && this.frame === null &&
      this.tickSequences.size === 0 && this.frameSequences.size === 0 && this.minGeneration === 1;
    if (hasGeneration && snapshot.generation === 0) {
      if (!initialEmpty) throw new Error('invalid snapshot generation');
    } else if (hasGeneration && !safeSequence(snapshot.generation)) {
      throw new Error('invalid snapshot generation');
    }
    const next = new LiveModel(readout, groups);
    next.tick = this.tick;
    next.frame = this.frame;
    next.generation = this.generation;
    next.minGeneration = this.minGeneration;
    next.awaitingLife = this.awaitingLife;
    next.tickSequences = new Map(this.tickSequences);
    next.frameSequences = new Map(this.frameSequences);
    if (tick) next.acceptTick(tick);
    if (frame) next.acceptFrame(frame);
    if (!tick) next.tick = null;
    if (!frame) next.frame = null;
    if (!tick && !frame) {
      if (!initialEmpty) {
        if (generation < next.minGeneration || (next.generation !== 0 && generation < next.generation)) throw stale('older snapshot generation ' + generation);
        if (generation > next.generation) {
          if (next.generation !== 0 && next.tick) throw new Error('snapshot generation changed without a new-life tick');
          next.generation = generation;
          next.awaitingLife = true;
        }
      }
      next.tick = null;
      next.frame = null;
    }
    this.readout = readout;
    this.groups = groups;
    this.tick = next.tick;
    this.frame = next.frame;
    this.generation = next.generation;
    this.minGeneration = next.minGeneration;
    this.tickSequences = next.tickSequences;
    this.frameSequences = next.frameSequences;
    this.awaitingLife = next.awaitingLife;
    return this.tick;
  };

  LiveModel.prototype.reset = function () {
    const previous = this.generation;
    this.tick = null;
    this.frame = null;
    this.generation = 0;
    this.minGeneration = previous >= Number.MAX_SAFE_INTEGER ? Number.MAX_SAFE_INTEGER + 1 : Math.max(this.minGeneration, previous + 1);
    this.awaitingLife = true;
  };

  function countForCell(tick, cell) {
    if (!tick || !cell || !Array.isArray(tick.readout_ids) || !Array.isArray(tick.counts)) return null;
    const index = tick.readout_ids.indexOf(cell.id);
    return index >= 0 && index < tick.counts.length ? tick.counts[index] : null;
  }

  function cellFlashes(tick, cell, index) {
    if (!tick || !cell || cell.kind !== 'escape' || !tick.post || !object(tick.post.keys) || tick.post.keys.jump !== true) return false;
    const count = countForCell(tick, cell);
    return finite(count) && count > 0;
  }

  function make(document, tag, className, text) {
    const element = document.createElement(tag);
    if (className) element.className = className;
    if (text !== undefined) element.textContent = String(text);
    return element;
  }

  function renderBrain(document, root, readout, tick) {
    root.replaceChildren();
    const cells = Array.isArray(readout) ? readout.slice() : [];
    if (!cells.length && tick && Array.isArray(tick.readout_ids)) {
      tick.readout_ids.forEach(function (id, index) { cells.push({ id: id, name: 'cell ' + (index + 1), kind: 'other' }); });
    }
    cells.forEach(function (cell, index) {
      const rootCell = make(document, 'div', 'cell' + (cell.kind === 'escape' ? ' escape' : ''));
      rootCell.setAttribute('data-cell-id', String(cell.id));
      const name = make(document, 'span', 'cell-name', cell.name || 'cell ' + (index + 1));
      const countValue = tick ? countForCell(tick, cell) : null;
      const count = make(document, 'span', 'cell-count', countValue === null ? '—' : countValue);
      const light = make(document, 'span', 'cell-light');
      rootCell.appendChild(name);
      rootCell.appendChild(count);
      rootCell.appendChild(light);
      const active = finite(countValue) && countValue > 0;
      rootCell.classList.toggle('active', active);
      rootCell.classList.toggle('escape-flash', cellFlashes(tick, cell, index));
      root.appendChild(rootCell);
    });
    if (!cells.length) root.appendChild(make(document, 'p', 'summary', 'No readout cells.'));
  }

  function stateText(state) {
    if (!state) return 'missing';
    return 'position=' + state.position.join(',') + ' health=' + state.health + ' hunger=' + state.hunger + ' yaw=' + state.yaw;
  }

  function renderGame(document, model) {
    const image = document.getElementById('game-frame');
    const state = document.getElementById('game-state');
    if (model.frame && safeImage(model.frame.image)) {
      image.src = model.frame.image;
      image.hidden = false;
    } else {
      image.removeAttribute('src');
      image.hidden = true;
    }
    if (!model.tick) {
      state.textContent = model.frame ? 'Game frame ' + model.frame.sequence + '; no brain tick yet.' : 'No game frame or brain tick yet.';
      return;
    }
    const jump = model.tick.post.keys.jump ? 'true' : 'false';
    state.textContent = 'tick ' + model.tick.sequence + ' · post-tick jump=' + jump + '\npre  ' + stateText(model.tick.pre) + '\npost ' + stateText(model.tick.post);
  }

  function render(document, model) {
    renderBrain(document, document.getElementById('brain-cells'), model.readout, model.tick);
    renderGame(document, model);
  }

  function report(document, error) {
    const status = document.getElementById('view-status');
    if (status) status.textContent = 'Stream error: ' + (error && error.message ? error.message : String(error));
  }

  function escapeHTML(value) {
    return String(value).replace(/[&<>"']/g, function (character) {
      return {'&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'}[character];
    });
  }

  return {
    LiveModel: LiveModel,
    parseTick: parseTick,
    parseFrame: parseFrame,
    parseGroups: parseGroups,
    parseReadout: parseReadout,
    cellFlashes: cellFlashes,
    renderBrain: renderBrain,
    renderGame: renderGame,
    render: render,
    report: report,
    safeImage: safeImage,
    escapeHTML: escapeHTML
  };
}));
