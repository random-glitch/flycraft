(function (root, factory) {
  const api = factory();
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  root.FlyviewGrowth = api;
}(typeof globalThis !== 'undefined' ? globalThis : this, function () {
  'use strict';

  function finiteInteger(value) {
    return Number.isSafeInteger(value);
  }

  function object(value) {
    return value !== null && typeof value === 'object' && !Array.isArray(value);
  }

  function parseObject(raw) {
    let value = raw;
    if (typeof raw === 'string') {
      try { value = JSON.parse(raw); } catch (error) { throw new Error('malformed growth event JSON'); }
    }
    if (!object(value)) throw new Error('growth event must be an object');
    return value;
  }

  function safeSequence(value) {
    return finiteInteger(value) && value > 0 && value <= Number.MAX_SAFE_INTEGER;
  }

  function safeID(value) {
    return safeSequence(value);
  }

  function stale(message) {
    const error = new Error(message);
    error.code = 'STALE_EVENT';
    return error;
  }

  function parseGrowthAuditEvent(raw) {
    const event = parseObject(raw);
    if (!safeSequence(event.sequence)) throw new Error('invalid growth sequence');
    if (!safeSequence(event.generation)) throw new Error('invalid growth generation');
    if (typeof event.new_life !== 'boolean') throw new Error('growth new_life flag is required');
    if (event.operation !== 'add' && event.operation !== 'remove') throw new Error('invalid growth operation');
    if (event.kind !== 'neuron' && event.kind !== 'link') throw new Error('invalid growth kind');
    if (!['original', 'learned_original', 'grown'].includes(event.origin)) throw new Error('invalid growth origin');
    if (typeof event.reason !== 'string' || event.reason.length === 0) throw new Error('growth reason is required');
    if (event.trigger !== undefined && typeof event.trigger !== 'string') throw new Error('invalid growth trigger');
    if (!finiteInteger(event.time_ms) || event.time_ms < 0) throw new Error('invalid growth time');
    if (!safeID(event.creation_id) || !safeSequence(event.creation_sequence)) throw new Error('invalid growth creation identity');
    const neuronID = event.neuron_id === undefined ? 0 : event.neuron_id;
    const linkID = event.link_id === undefined ? 0 : event.link_id;
    const source = event.source === undefined ? 0 : event.source;
    const destination = event.destination === undefined ? 0 : event.destination;
    const parsed = {
      sequence: event.sequence,
      generation: event.generation,
      new_life: event.new_life,
      operation: event.operation,
      kind: event.kind,
      origin: event.origin,
      creation_id: event.creation_id,
      creation_sequence: event.creation_sequence,
      time_ms: event.time_ms,
      reason: event.reason,
    };
    if (event.trigger !== undefined) parsed.trigger = event.trigger;
    if (event.kind === 'neuron') {
      if (!safeID(neuronID) || linkID !== 0 || source !== 0 || destination !== 0) throw new Error('malformed neuron growth event');
      if (event.creation_id !== neuronID) throw new Error('neuron creation identity does not match');
      parsed.neuron_id = neuronID;
    } else {
      if (!safeID(linkID) || neuronID !== 0 || !safeID(source) || !safeID(destination)) throw new Error('malformed link growth event');
      if (event.creation_id !== linkID) throw new Error('link creation identity does not match');
      parsed.link_id = linkID;
      parsed.source = source;
      parsed.destination = destination;
    }
    return parsed;
  }

  function copyEvent(event) {
    return parseGrowthAuditEvent(event);
  }

  function sameEvent(left, right) {
    return JSON.stringify(left) === JSON.stringify(right);
  }

  function GrowthModel() {
    this.generation = 0;
    this.minGeneration = 1;
    this.latest = null;
    this.events = [];
    this.sequences = new Map();
    this.awaitingLife = false;
  }

  GrowthModel.prototype.copy = function () {
    const next = new GrowthModel();
    next.generation = this.generation;
    next.minGeneration = this.minGeneration;
    next.latest = this.latest ? copyEvent(this.latest) : null;
    next.events = this.events.map(copyEvent);
    next.sequences = new Map(this.sequences);
    next.awaitingLife = this.awaitingLife;
    return next;
  };

  GrowthModel.prototype.replace = function (next) {
    this.generation = next.generation;
    this.minGeneration = next.minGeneration;
    this.latest = next.latest;
    this.events = next.events;
    this.sequences = next.sequences;
    this.awaitingLife = next.awaitingLife;
  };

  GrowthModel.prototype.accept = function (raw) {
    const event = parseGrowthAuditEvent(raw);
    const priorGeneration = this.generation;
    if (event.generation < this.minGeneration || (priorGeneration !== 0 && event.generation < priorGeneration)) throw stale('older growth generation ' + event.generation);
    if (this.awaitingLife && !event.new_life) throw stale('waiting for an explicit new-life growth event');
    const hasPriorLife = priorGeneration !== 0 || this.events.length !== 0 || this.sequences.size !== 0 || this.awaitingLife || this.minGeneration > 1;
    if (event.new_life && hasPriorLife && event.generation <= priorGeneration) throw new Error('growth new_life must mark a later generation');
    if (event.generation > priorGeneration && priorGeneration !== 0 && !event.new_life) throw new Error('growth generation changed without new_life');
    const previousSequence = this.sequences.get(event.generation) || 0;
    if (event.sequence <= previousSequence) throw stale('duplicate or older growth sequence ' + event.sequence);
    if (event.new_life && this.sequences.has(event.generation)) throw new Error('growth new_life repeated within generation ' + event.generation);
    const next = this.copy();
    if (event.generation > next.generation) {
      next.generation = event.generation;
      next.latest = null;
      next.events = [];
    }
    next.sequences.set(event.generation, event.sequence);
    next.events.push(copyEvent(event));
    next.latest = next.events[next.events.length - 1];
    next.awaitingLife = false;
    this.replace(next);
    return this.latest;
  };

  GrowthModel.prototype.acceptSnapshot = function (raw) {
    const snapshot = parseObject(raw);
    const hasGeneration = snapshot.growth_generation !== undefined;
    let generation = hasGeneration ? snapshot.growth_generation : 0;
    if (hasGeneration && generation !== 0 && !safeSequence(generation)) throw new Error('invalid growth snapshot generation');
    let latest = null;
    if (snapshot.growth !== undefined && snapshot.growth !== null) latest = parseGrowthAuditEvent(snapshot.growth);
    let replay = [];
    if (snapshot.replay_growth !== undefined && snapshot.replay_growth !== null) {
      if (!Array.isArray(snapshot.replay_growth)) throw new Error('growth replay must be an array');
      replay = snapshot.replay_growth.map(parseGrowthAuditEvent);
    }
    if (!hasGeneration) {
      const generations = new Set();
      if (latest) generations.add(latest.generation);
      replay.forEach(function (event) { generations.add(event.generation); });
      if (generations.size > 1) throw new Error('growth snapshot generations differ');
      if (generations.size === 1) generation = generations.values().next().value;
    }
    if (generation === 0) {
      if (latest || replay.length) throw new Error('generation-zero growth snapshot contains events');
      const initialEmpty = this.generation === 0 && this.minGeneration === 1 && !this.awaitingLife && this.latest === null && this.events.length === 0 && this.sequences.size === 0;
      if (!initialEmpty) throw new Error('invalid empty growth snapshot');
      this.replace(new GrowthModel());
      return null;
    }
    if (!safeSequence(generation)) throw new Error('invalid growth snapshot generation');
    if (!latest && replay.length === 0) throw new Error('nonzero growth snapshot requires a latest or replay event');
    if (latest && latest.generation !== generation) throw new Error('growth snapshot generation does not match its event');
    replay.forEach(function (event) {
      if (event.generation !== generation) throw new Error('old-life growth replay is not allowed');
    });
    if (replay.length && latest) {
      const last = replay[replay.length - 1];
      if (!sameEvent(last, latest)) throw new Error('growth snapshot latest event does not equal replay tail');
    }
    if (!replay.length && latest) replay = [latest];
    if (generation < this.minGeneration || (this.generation !== 0 && generation < this.generation)) throw stale('older growth snapshot generation ' + generation);
    if (this.awaitingLife && replay.length && !replay[0].new_life) throw stale('waiting for an explicit new-life growth event');
    let previousSequence = 0;
    replay.forEach(function (event) {
      if (event.sequence <= previousSequence) throw stale('duplicate or older growth replay sequence ' + event.sequence);
      previousSequence = event.sequence;
    });
    for (let index = 1; index < replay.length; index++) {
      if (replay[index].new_life) throw new Error('growth new_life must mark a later generation');
    }
    const sameGeneration = generation === this.generation && this.generation !== 0;
    if (sameGeneration && replay.length && replay[0].new_life) {
      const initial = this.events[0];
      if (!initial || !initial.new_life || !sameEvent(replay[0], initial)) throw new Error('growth new_life must mark a later generation');
    }
    if (generation > this.generation && this.generation !== 0 && replay.length && !replay[0].new_life) throw new Error('growth snapshot generation changed without new_life');
    if (sameGeneration && this.events.length) {
      if (!replay.length) throw stale('growth snapshot would clear current events');
      const currentSequence = this.latest ? this.latest.sequence : 0;
      const incoming = replay[replay.length - 1];
      if (incoming.sequence < currentSequence) throw stale('older growth snapshot');
      const currentEvents = this.events;
      const currentBySequence = new Map();
      const incomingBySequence = new Map();
      currentEvents.forEach(function (event) { currentBySequence.set(event.sequence, event); });
      replay.forEach(function (event) { incomingBySequence.set(event.sequence, event); });
      incomingBySequence.forEach(function (event, sequence) {
        const current = currentBySequence.get(sequence);
        if (current && !sameEvent(event, current)) throw new Error('conflicting growth snapshot event');
      });
      for (let index = 0; index < currentEvents.length; index++) {
        const current = currentEvents[index];
        if (current.sequence < replay[0].sequence || current.sequence > incoming.sequence) continue;
        const overlap = incomingBySequence.get(current.sequence);
        if (!overlap) throw new Error('growth snapshot omits current history');
        if (!sameEvent(overlap, current)) throw new Error('conflicting growth snapshot event');
      }
    }
    const next = new GrowthModel();
    next.minGeneration = this.minGeneration;
    next.generation = generation;
    next.events = replay.map(copyEvent);
    next.latest = next.events.length ? next.events[next.events.length - 1] : null;
    next.sequences = new Map();
    next.events.forEach(function (event) { next.sequences.set(event.generation, event.sequence); });
    next.awaitingLife = replay.length === 0;
    this.replace(next);
    return this.latest;
  };

  GrowthModel.prototype.reset = function () {
    const previous = this.generation;
    this.latest = null;
    this.events = [];
    this.generation = 0;
    this.minGeneration = previous >= Number.MAX_SAFE_INTEGER ? Number.MAX_SAFE_INTEGER + 1 : Math.max(this.minGeneration, previous + 1);
    this.sequences = new Map();
    this.awaitingLife = true;
  };

  function make(document, tag, className, text) {
    const element = document.createElement(tag);
    if (className) element.className = className;
    if (text !== undefined) element.textContent = String(text);
    return element;
  }

  function renderGrowth(document, model) {
    const root = document.getElementById('growth-events');
    if (!root) return;
    root.replaceChildren();
    const events = Array.isArray(model.events) ? model.events : [];
    events.forEach(function (event) {
      const operationClass = event.operation === 'add' ? 'growth-added' : 'growth-removed';
      const kindClass = event.kind === 'neuron' ? 'growth-neuron' : 'growth-link';
      const item = make(document, 'li', 'growth-event ' + operationClass + ' ' + kindClass);
      item.setAttribute('data-sequence', String(event.sequence));
      const operationLabel = event.operation === 'add' ? 'ADDED' : 'REMOVED';
      const kindLabel = event.kind === 'neuron' ? 'NEURON' : 'LINK';
      item.appendChild(make(document, 'span', 'growth-label', operationLabel + ' ' + kindLabel));
      const identity = event.kind === 'neuron' ? 'neuron ID=' + event.neuron_id : 'link ID=' + event.link_id + ' source=' + event.source + ' destination=' + event.destination;
      let text = identity + ' sequence=' + event.sequence + ' generation=' + event.generation + ' life=' + (event.new_life ? 'new' : 'same') + ' origin=' + event.origin + ' creation ID=' + event.creation_id + ' creation sequence=' + event.creation_sequence + ' time_ms=' + event.time_ms + ' reason=' + event.reason;
      if (event.trigger !== undefined) text += ' trigger=' + event.trigger;
      item.appendChild(make(document, 'span', 'growth-details', text));
      root.appendChild(item);
    });
    const status = document.getElementById('growth-status');
    if (status) status.textContent = events.length ? events.length + ' growth event(s); generation ' + model.generation : 'No growth audit events yet.';
  }

  function reportGrowth(document, error) {
    const status = document.getElementById('growth-status');
    if (status) status.textContent = 'Growth stream error: ' + (error && error.message ? error.message : String(error));
  }

  function escapeHTML(value) {
    return String(value).replace(/[&<>"']/g, function (character) {
      return {'&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'}[character];
    });
  }

  return {
    GrowthModel: GrowthModel,
    parseGrowthAuditEvent: parseGrowthAuditEvent,
    renderGrowth: renderGrowth,
    reportGrowth: reportGrowth,
    escapeHTML: escapeHTML
  };
}));
