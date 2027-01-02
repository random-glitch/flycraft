(function () {
  'use strict';

  const logic = globalThis.FlyviewLogic;
  const data = JSON.parse(document.getElementById('flyview-data').textContent);
  const recording = data.recording || {};
  const ticks = Array.isArray(data.ticks) ? data.ticks : [];
  const readout = Array.isArray(data.readout) ? data.readout : [];
  const inputs = Array.isArray(data.inputs) ? data.inputs : [];
  const durations = logic.tickDurations(ticks.map(function (tick) { return tick.steps_done; }));
  const timeIndex = logic.makeTimeIndex(durations);
  const totalDuration = timeIndex.total;

  const byId = function (id) { return document.getElementById(id); };
  const setText = function (element, value) { element.textContent = String(value); };
  const make = function (tag, className, value) {
    const element = document.createElement(tag);
    if (className) element.className = className;
    if (value !== undefined) element.textContent = value;
    return element;
  };
  const finiteNumber = function (value) {
    return typeof value === 'number' && Number.isFinite(value);
  };
  const owns = function (object, key) {
    return object !== null && typeof object === 'object' && Object.prototype.hasOwnProperty.call(object, key);
  };
  const formatNumber = function (value) {
    if (!finiteNumber(value)) return '—';
    return value.toLocaleString(undefined, { maximumFractionDigits: 3 });
  };
  const formatExtra = function (value) {
    if (typeof value === 'string') return value;
    if (value === undefined) return 'undefined';
    try {
      const encoded = JSON.stringify(value);
      return encoded === undefined ? String(value) : encoded;
    } catch (error) {
      return String(value);
    }
  };
  const formatKeys = function (value) {
    if (value !== null && typeof value === 'object' && !Array.isArray(value)) {
      return Object.keys(value).sort().map(function (key) {
        return key + ': ' + formatExtra(value[key]);
      }).join('\n');
    }
    return formatExtra(value);
  };
  const formatBrainTime = function (milliseconds) {
    if (milliseconds < 1000) return milliseconds.toFixed(1) + ' ms';
    return (milliseconds / 1000).toFixed(3) + ' s';
  };
  const tickStart = function (index) {
    if (index <= 0) return 0;
    if (index >= timeIndex.ends.length) return totalDuration;
    return timeIndex.ends[index - 1];
  };

  const reducedMotion = window.matchMedia ? window.matchMedia('(prefers-reduced-motion: reduce)') : { matches: false };
  let current = -1;
  let playing = false;
  let speed = 1;
  let brainPosition = 0;
  let lastFrame = 0;
  let frameRequest = 0;
  const cellViews = [];
  const senseViews = [];

  const source = recording.brain === 'card' ? 'FPGA card' : recording.brain === 'software' ? 'software brain' : 'unknown brain source';
  setText(byId('recording-summary'), 'Recording · ' + source + ' · ' + ticks.length + ' recorded ticks');
  let startText = 'start time not recorded';
  if (recording.start_time) {
    const started = new Date(recording.start_time);
    if (!Number.isNaN(started.getTime())) startText = started.toISOString();
  }
  setText(byId('recording-status'), 'Started ' + startText + ' · ' + formatNumber(recording.neurons) + ' neuron brain');

  const warnings = byId('warnings');
  warnings.replaceChildren();
  if (recording.cut) {
    warnings.appendChild(make('p', '', 'Recording is cut; the end of the life is missing.'));
  }
  if (Number(recording.lost) > 0) {
    warnings.appendChild(make('p', '', formatNumber(recording.lost) + ' lost ticks; the recording is incomplete.'));
  }
  warnings.hidden = warnings.childElementCount === 0;

  const shown = readout.length;
  const neurons = Number(recording.neurons) || 0;
  setText(byId('neuron-coverage'), 'Showing ' + shown + ' of ' + formatNumber(neurons) + ' neurons individually; ' + formatNumber(Math.max(0, neurons - shown)) + ' not drawn.');

  const kindOrder = ['escape', 'turn', 'walk', 'feed', 'memory', 'other'];
  const kindLabels = { escape: 'Escape', turn: 'Turn', walk: 'Walk', feed: 'Feed', memory: 'Memory', other: 'Other' };
  const brainGroups = byId('brain-groups');
  kindOrder.forEach(function (kind) {
    const entries = readout.map(function (entry, index) { return { entry: entry, index: index }; }).filter(function (item) {
      return item.entry.kind === kind;
    });
    if (!entries.length) return;
    const group = make('section', 'kind-group kind-' + kind);
    const heading = make('div', 'kind-heading');
    heading.appendChild(make('h3', '', kindLabels[kind] || kind));
    heading.appendChild(make('span', '', entries.length + (entries.length === 1 ? ' cell' : ' cells')));
    group.appendChild(heading);
    ['left', 'right', ''].forEach(function (side) {
      const sideEntries = entries.filter(function (item) { return item.entry.side === side; });
      if (!sideEntries.length) return;
      const sideGroup = make('div', 'side-group');
      if (side) sideGroup.appendChild(make('p', 'side-label', side + ' side'));
      const cells = make('div', 'cells');
      sideEntries.forEach(function (item) {
        const entry = item.entry;
        const name = typeof entry.name === 'string' && entry.name ? entry.name : 'cell ' + (item.index + 1);
        const cell = make('div', 'cell' + (kind === 'escape' ? ' escape' : ''));
        cell.title = 'ID ' + entry.id + ' · ' + name;
        cell.setAttribute('aria-label', cell.title);
        cell.appendChild(make('span', 'cell-name', name));
        const count = make('span', 'cell-count', '—');
        const light = make('span', 'cell-light');
        cell.appendChild(count);
        cell.appendChild(light);
        cells.appendChild(cell);
        cellViews[item.index] = { root: cell, count: count, light: light, kind: kind };
      });
      sideGroup.appendChild(cells);
      group.appendChild(sideGroup);
    });
    brainGroups.appendChild(group);
  });
  if (!readout.length) brainGroups.appendChild(make('p', 'summary', 'No readout cells were recorded.'));

  let senseMaximum = 1;
  ticks.forEach(function (tick) {
    (tick.inputs || []).forEach(function (value) {
      if (finiteNumber(value) && value > senseMaximum) senseMaximum = value;
    });
  });
  const senseBars = byId('sense-bars');
  inputs.forEach(function (input, index) {
    const sense = make('div', 'sense');
    const heading = make('div', 'sense-heading');
    const name = make('span', '', input.name);
    name.title = input.name;
    heading.appendChild(name);
    const output = make('output', '', '—');
    heading.appendChild(output);
    const track = make('div', 'sense-track');
    const fill = make('div', 'sense-fill');
    track.appendChild(fill);
    sense.appendChild(heading);
    sense.appendChild(track);
    senseBars.appendChild(sense);
    senseViews[index] = { output: output, fill: fill, width: '', text: '' };
  });
  if (!inputs.length) senseBars.appendChild(make('p', 'summary', 'No inputs were recorded.'));

  const activity = byId('activity');
  const activityCursor = byId('activity-cursor');
  const activityContext = activity.getContext('2d');
  const activityCursorContext = activityCursor.getContext('2d');
  const activityBase = document.createElement('canvas');
  const activityBaseContext = activityBase.getContext('2d');
  const trail = byId('trail');
  const trailCursor = byId('trail-cursor');
  const trailContext = trail.getContext('2d');
  const trailCursorContext = trailCursor.getContext('2d');
  const trailBase = document.createElement('canvas');
  const trailBaseContext = trailBase.getContext('2d');
  let activityWidth = 1;
  let activityHeight = 1;
  let activityRatio = 1;
  let trailWidth = 1;
  let trailHeight = 1;
  let trailRatio = 1;
  const canvasFallbacks = new WeakMap();
  let activityPeak = 0;
  ticks.forEach(function (tick) {
    if (finiteNumber(tick.tick_spikes) && tick.tick_spikes > activityPeak) activityPeak = tick.tick_spikes;
  });
  setText(byId('activity-summary'), 'whole-brain spikes per tick · log scale · peak ' + formatNumber(activityPeak));

  function positionFromValue(value) {
    return logic.positionFromValue(value);
  }

  function positionFromExtras(extras) {
    if (!extras) return null;
    if (owns(extras, 'position')) return positionFromValue(extras.position);
    if (owns(extras, 'pos')) return positionFromValue(extras.pos);
    return null;
  }

  const positions = ticks.map(function (tick) { return positionFromExtras(tick.extras); });
  const trailPositions = positions.filter(function (position) { return position !== null; });
  const hasPositions = trailPositions.length > 0;
  const hasAnyExtras = ticks.some(function (tick) { return tick.extras && Object.keys(tick.extras).length > 0; });
  let trailTransform = null;
  let trailPoints = [];
  byId('game-panel').hidden = !hasAnyExtras;
  byId('position-card').hidden = !hasPositions;
  document.querySelector('.layout').classList.toggle('no-game', !hasAnyExtras);

  function sizeCanvas(canvas, context) {
    if (!canvasFallbacks.has(canvas)) canvasFallbacks.set(canvas, { width: canvas.width, height: canvas.height });
    const fallback = canvasFallbacks.get(canvas);
    const bounds = canvas.getBoundingClientRect();
    const width = Math.max(1, Math.round(bounds.width || fallback.width || 1));
    const height = Math.max(1, Math.round(bounds.height || fallback.height || 1));
    const ratio = Math.min(2, window.devicePixelRatio || 1);
    canvas.width = Math.max(1, Math.round(width * ratio));
    canvas.height = Math.max(1, Math.round(height * ratio));
    context.setTransform(ratio, 0, 0, ratio, 0, 0);
    return { width: width, height: height, ratio: ratio };
  }

  function copyBase(base, visible, context, size) {
    context.setTransform(1, 0, 0, 1, 0, 0);
    context.clearRect(0, 0, visible.width, visible.height);
    context.drawImage(base, 0, 0);
    context.setTransform(size.ratio, 0, 0, size.ratio, 0, 0);
  }

  function activityLayout() {
    const left = 34;
    const right = 6;
    const base = activityHeight - 14;
    const top = 18;
    return {
      left: left,
      right: right,
      base: base,
      top: top,
      usable: Math.max(1, base - top),
      plotWidth: Math.max(1, activityWidth - left - right)
    };
  }

  function axisNumber(value) {
    if (value >= 1000000) return (value / 1000000).toFixed(value % 1000000 ? 1 : 0) + 'm';
    if (value >= 1000) return (value / 1000).toFixed(value % 1000 ? 1 : 0) + 'k';
    if (value < 1) return String(Math.round(value * 100) / 100);
    return String(value);
  }

  function drawActivityBase() {
    const context = activityBaseContext;
    const width = activityWidth;
    const height = activityHeight;
    const layout = activityLayout();
    context.clearRect(0, 0, width, height);
    context.fillStyle = '#11171c';
    context.fillRect(0, 0, width, height);
    context.font = '9px system-ui';
    context.textBaseline = 'middle';
    context.fillStyle = '#9aaab5';
    if (!ticks.length) {
      context.fillText('No recorded ticks', layout.left + 4, 24);
      return;
    }
    const maximum = activityPeak > 0 ? activityPeak : 1;
    context.strokeStyle = '#26323b';
    context.lineWidth = 1;
    logic.activityGridlines(maximum).forEach(function (line) {
      const y = Math.round(layout.base - line.level * layout.usable) + 0.5;
      context.beginPath();
      context.moveTo(layout.left, y);
      context.lineTo(width - layout.right, y);
      context.stroke();
      context.fillStyle = '#9aaab5';
      context.fillText(axisNumber(line.value), 3, y);
    });
    const slot = layout.plotWidth / ticks.length;
    for (let index = 0; index < ticks.length; index++) {
      const tick = ticks[index];
      const value = finiteNumber(tick.tick_spikes) ? Math.max(0, tick.tick_spikes) : 0;
      const level = logic.logActivityLevel(value, maximum);
      const x = layout.left + index * slot;
      if (value > 0 && level > 0) {
        context.fillStyle = '#536773';
        context.fillRect(x, layout.base - level * layout.usable, Math.max(1, slot), level * layout.usable);
      }
      if (tick.learn) {
        context.fillStyle = '#8bd5c2';
        context.fillRect(x, 2, Math.max(1, slot), 3);
      }
      if (tick.forget) {
        context.fillStyle = '#e5b56d';
        context.fillRect(x, 7, Math.max(1, slot), 3);
      }
      if (tick.new_life) {
        context.fillStyle = '#b7a4f4';
        context.fillRect(x, 12, Math.max(1, slot), 3);
      }
    }
  }

  function drawActivityCursor() {
    const context = activityCursorContext;
    context.clearRect(0, 0, activityWidth, activityHeight);
    if (current < 0 || !ticks.length) return;
    const layout = activityLayout();
    const x = layout.left + (current + 0.5) * layout.plotWidth / ticks.length;
    context.strokeStyle = '#e7edf0';
    context.lineWidth = 1;
    context.beginPath();
    context.moveTo(x, 0);
    context.lineTo(x, activityHeight);
    context.stroke();
  }

  function drawTrailBase() {
    const context = trailBaseContext;
    context.clearRect(0, 0, trailWidth, trailHeight);
    context.fillStyle = '#12181d';
    context.fillRect(0, 0, trailWidth, trailHeight);
    if (!trailPositions.length || !trailTransform) {
      context.fillStyle = '#697b88';
      context.font = '11px system-ui';
      context.fillText('No recorded positions', 10, 20);
      return;
    }
    context.strokeStyle = '#6f9e96';
    context.lineWidth = 1.5;
    context.beginPath();
    let started = false;
    trailPoints.forEach(function (point) {
      if (!point) {
        started = false;
        return;
      }
      if (!started) {
        context.moveTo(point.x, point.y);
        started = true;
      } else {
        context.lineTo(point.x, point.y);
      }
    });
    context.stroke();
    const stride = Math.max(1, Math.floor(trailPoints.length / 300));
    context.fillStyle = '#8bd5c2';
    for (let index = 0; index < trailPoints.length; index += stride) {
      const point = trailPoints[index];
      if (!point) continue;
      context.beginPath();
      context.arc(point.x, point.y, 1.5, 0, Math.PI * 2);
      context.fill();
    }
  }

  function drawTrailCursor() {
    const context = trailCursorContext;
    context.clearRect(0, 0, trailWidth, trailHeight);
    const point = current >= 0 ? trailPoints[current] : null;
    if (!point) return;
    context.fillStyle = '#e7edf0';
    context.beginPath();
    context.arc(point.x, point.y, 4, 0, Math.PI * 2);
    context.fill();
  }

  function resizeCanvases() {
    const activitySize = sizeCanvas(activity, activityContext);
    activityWidth = activitySize.width;
    activityHeight = activitySize.height;
    activityRatio = activitySize.ratio;
    sizeCanvas(activityCursor, activityCursorContext);
    activityBase.width = activity.width;
    activityBase.height = activity.height;
    activityBaseContext.setTransform(activityRatio, 0, 0, activityRatio, 0, 0);
    drawActivityBase();
    copyBase(activityBase, activity, activityContext, activitySize);

    const trailSize = sizeCanvas(trail, trailContext);
    trailWidth = trailSize.width;
    trailHeight = trailSize.height;
    trailRatio = trailSize.ratio;
    sizeCanvas(trailCursor, trailCursorContext);
    trailBase.width = trail.width;
    trailBase.height = trail.height;
    trailBaseContext.setTransform(trailRatio, 0, 0, trailRatio, 0, 0);
    trailTransform = logic.trailScale(trailPositions, trailWidth, trailHeight, 12);
    trailPoints = positions.map(function (position) {
      return position && trailTransform ? logic.trailPoint(position, trailTransform) : null;
    });
    drawTrailBase();
    copyBase(trailBase, trail, trailContext, trailSize);
  }

  function extraValue(extras, primary, alternate) {
    if (owns(extras, primary)) return { present: true, value: extras[primary] };
    if (alternate && owns(extras, alternate)) return { present: true, value: extras[alternate] };
    return { present: false, value: undefined };
  }

  function recognizedExtra(key, value) {
    if ((key === 'health' || key === 'hunger' || key === 'food') && finiteNumber(value)) return true;
    if (key === 'keys' || key === 'key_presses') {
      if (Array.isArray(value)) return value.every(function (item) { return typeof item === 'string'; });
      return value !== null && typeof value === 'object';
    }
    if ((key === 'position' || key === 'pos') && positionFromValue(value)) return true;
    return false;
  }

  function renderKeys(value) {
    const container = byId('keys-value');
    container.replaceChildren();
    if (Array.isArray(value) && value.every(function (item) { return typeof item === 'string'; })) {
      if (!value.length) {
        setText(container, 'none');
        return;
      }
      value.forEach(function (key) { container.appendChild(make('span', 'key-label', key)); });
      return;
    }
    setText(container, formatKeys(value));
  }

  function renderPreTick(state) {
    const card = byId('pre-tick-card');
    const list = byId('pre-tick-list');
    list.replaceChildren();
    card.hidden = state === null;
    if (state === null) return;
    const add = function (key, label, value) {
      const row = make('div', 'pre-tick-field');
      row.setAttribute('data-field', key);
      const description = make('dd', '', value);
      description.id = 'pre-tick-' + key + '-value';
      row.appendChild(make('dt', '', label));
      row.appendChild(description);
      list.appendChild(row);
    };
    if (state.position) {
      add('position', 'Position', 'x ' + formatNumber(state.position.x) + ' · y ' + formatNumber(state.position.y) + ' · z ' + formatNumber(state.position.z));
    }
    if (state.health !== null) add('health', 'Health', formatNumber(state.health));
    if (state.hunger !== null) add('hunger', 'Hunger', formatNumber(state.hunger));
    if (state.yaw !== null) add('yaw', 'Sensory yaw', formatNumber(state.yaw));
  }

  function renderGame() {
    const extras = current >= 0 && ticks[current] ? ticks[current].extras : null;
    const hasExtras = extras && Object.keys(extras).length > 0;
    const preTick = extras && owns(extras, 'pre_tick') ? logic.preTickState(extras.pre_tick) : null;
    byId('game-panel').hidden = !hasAnyExtras;
    renderPreTick(preTick);
    if (!hasExtras) {
      byId('health-card').hidden = true;
      byId('hunger-card').hidden = true;
      byId('keys-card').hidden = true;
      byId('extra-card').hidden = true;
      setText(byId('position-value'), '—');
      return;
    }
    const health = extraValue(extras, 'health');
    const hunger = extraValue(extras, 'hunger', 'food');
    const keys = extraValue(extras, 'keys', 'key_presses');
    byId('health-card').hidden = !health.present || !finiteNumber(health.value);
    if (!byId('health-card').hidden) setText(byId('health-value'), formatNumber(health.value));
    byId('hunger-card').hidden = !hunger.present || !finiteNumber(hunger.value);
    if (!byId('hunger-card').hidden) setText(byId('hunger-value'), formatNumber(hunger.value));
    byId('keys-card').hidden = !keys.present;
    if (!byId('keys-card').hidden) renderKeys(keys.value);
    const position = positionFromExtras(extras);
    setText(byId('position-value'), position ? 'x ' + formatNumber(position.x) + ' · y ' + formatNumber(position.y) + ' · z ' + formatNumber(position.z) : '—');
    const list = byId('extra-list');
    list.replaceChildren();
    Object.keys(extras).forEach(function (key) {
      if (key === 'pre_tick' && preTick) {
        preTick.generic.forEach(function (entry) {
          list.appendChild(make('dt', '', entry.key));
          list.appendChild(make('dd', '', formatExtra(entry.value)));
        });
        return;
      }
      if (recognizedExtra(key, extras[key])) return;
      list.appendChild(make('dt', '', key));
      list.appendChild(make('dd', '', formatExtra(extras[key])));
    });
    byId('extra-card').hidden = list.childElementCount === 0;
  }

  function renderCells() {
    const tick = current >= 0 ? ticks[current] : null;
    const counts = tick && Array.isArray(tick.counts) ? tick.counts : [];
    cellViews.forEach(function (view, index) {
      if (!view) return;
      const currentCount = index < counts.length && finiteNumber(counts[index]) ? counts[index] : null;
      let sourceCount = currentCount;
      let age = 0;
      if (!(sourceCount > 0)) {
        for (let previous = current - 1; previous >= 0 && current - previous <= 3; previous--) {
          const priorCounts = Array.isArray(ticks[previous].counts) ? ticks[previous].counts : [];
          const prior = index < priorCounts.length && finiteNumber(priorCounts[index]) ? priorCounts[index] : null;
          if (prior > 0) {
            sourceCount = prior;
            age = current - previous;
            break;
          }
        }
      }
      const level = sourceCount > 0 ? logic.fadeLevel(age) : 0;
      const opacity = String(level);
      if (view.light.style.opacity !== opacity) view.light.style.opacity = opacity;
      const countText = sourceCount === null ? '—' : String(sourceCount);
      if (view.count.textContent !== countText) view.count.textContent = countText;
      const active = currentCount > 0 && (view.kind !== 'escape' || !reducedMotion.matches);
      if (view.root.classList.contains('active') !== active) view.root.classList.toggle('active', active);
    });
  }

  function renderSenses() {
    const tick = current >= 0 ? ticks[current] : null;
    senseViews.forEach(function (view, index) {
      const value = tick && Array.isArray(tick.inputs) && index < tick.inputs.length ? tick.inputs[index] : null;
      if (!finiteNumber(value)) {
        if (view.text !== '—') {
          view.output.textContent = '—';
          view.text = '—';
        }
        if (view.width !== '0') {
          view.fill.style.width = '0';
          view.fill.hidden = true;
          view.width = '0';
        }
        return;
      }
      view.fill.hidden = false;
      const text = formatNumber(value);
      if (view.text !== text) {
        view.output.textContent = text;
        view.text = text;
      }
      const width = Math.max(0, Math.min(100, value / senseMaximum * 100)) + '%';
      if (view.width !== width) {
        view.fill.style.width = width;
        view.width = width;
      }
    });
  }

  function renderActivityReadout() {
    const tick = current >= 0 ? ticks[current] : null;
    if (!tick || !finiteNumber(tick.tick_spikes)) {
      setText(byId('activity-current'), '—');
      setText(byId('activity-average'), '');
      return;
    }
    setText(byId('activity-current'), formatNumber(tick.tick_spikes) + ' spikes');
    const duration = finiteNumber(tick.steps_done) && tick.steps_done > 0 ? tick.steps_done * 0.1 : 0;
    if (neurons > 0 && duration > 0) {
      const average = tick.tick_spikes * 1000 / (neurons * duration);
      setText(byId('activity-average'), 'avg ' + formatNumber(average) + ' spikes/neuron/s');
    } else {
      setText(byId('activity-average'), 'average unavailable');
    }
  }

  function render() {
    const tick = current >= 0 ? ticks[current] : null;
    if (!tick) {
      setText(byId('tick-label'), 'No ticks');
      setText(byId('time-label'), '');
    } else {
      setText(byId('tick-label'), 'tick ' + tick.tick + ' · recorded ' + (current + 1) + '/' + ticks.length);
      setText(byId('time-label'), 'brain time ' + formatBrainTime(tickStart(current)) + ' · 0.1 ms per step');
    }
    renderCells();
    renderSenses();
    renderGame();
    renderActivityReadout();
    drawActivityCursor();
    drawTrailCursor();
  }

  function seek(index) {
    if (!ticks.length) {
      current = -1;
      brainPosition = 0;
      render();
      return;
    }
    current = Math.max(0, Math.min(ticks.length - 1, index));
    brainPosition = tickStart(current);
    render();
  }

  function setPlaying(value) {
    if (!ticks.length) return;
    const next = Boolean(value);
    if (next && brainPosition >= totalDuration) {
      brainPosition = 0;
      current = 0;
      render();
    }
    playing = next;
    setText(byId('play'), playing ? 'Pause' : 'Play');
    if (playing) {
      lastFrame = performance.now();
      frameRequest = requestAnimationFrame(frame);
    } else if (frameRequest) {
      cancelAnimationFrame(frameRequest);
      frameRequest = 0;
    }
  }

  function frame(now) {
    if (!playing) return;
    const elapsed = Math.max(0, now - lastFrame);
    lastFrame = now;
    brainPosition += elapsed * speed;
    if (brainPosition >= totalDuration) {
      current = ticks.length - 1;
      brainPosition = totalDuration;
      render();
      setPlaying(false);
      return;
    }
    const index = logic.tickIndexAtEnds(brainPosition, timeIndex.ends, 1);
    if (index !== current) {
      current = index;
      render();
    }
    frameRequest = requestAnimationFrame(frame);
  }

  function step(delta) {
    setPlaying(false);
    seek(current + delta);
  }

  let scrubbing = false;
  function scrub(event) {
    const bounds = activity.getBoundingClientRect();
    const fraction = logic.scrubFractionFromClient(event.clientX, bounds.left, bounds.width);
    const index = logic.scrubIndexFromFraction(fraction, ticks.length);
    if (index >= 0) seek(index);
  }
  activity.addEventListener('pointerdown', function (event) {
    if (!ticks.length) return;
    scrubbing = true;
    setPlaying(false);
    activity.setPointerCapture(event.pointerId);
    scrub(event);
  });
  activity.addEventListener('pointermove', function (event) {
    if (scrubbing) scrub(event);
  });
  activity.addEventListener('pointerup', function () { scrubbing = false; });
  activity.addEventListener('pointercancel', function () { scrubbing = false; });

  byId('play').addEventListener('click', function () { setPlaying(!playing); });
  byId('step-back').addEventListener('click', function () { step(-1); });
  byId('step-forward').addEventListener('click', function () { step(1); });
  byId('speed').addEventListener('change', function (event) {
    speed = Number(event.target.value);
    if (!Number.isFinite(speed)) speed = 1;
    speed = Math.max(0.25, Math.min(8, speed));
    lastFrame = performance.now();
  });
  window.addEventListener('keydown', function (event) {
    const tag = event.target && event.target.tagName;
    if (tag === 'INPUT' || tag === 'SELECT' || tag === 'TEXTAREA') return;
    if (event.code === 'Space') {
      if (tag === 'BUTTON') return;
      event.preventDefault();
      setPlaying(!playing);
    } else if (event.key === 'ArrowRight' || event.key === 'ArrowUp') {
      event.preventDefault();
      step(1);
    } else if (event.key === 'ArrowLeft' || event.key === 'ArrowDown') {
      event.preventDefault();
      step(-1);
    }
  });
  window.addEventListener('resize', function () {
    resizeCanvases();
    render();
  });
  if (reducedMotion.addEventListener) {
    reducedMotion.addEventListener('change', render);
  } else if (reducedMotion.addListener) {
    reducedMotion.addListener(render);
  }

  byId('play').disabled = !ticks.length;
  byId('step-back').disabled = !ticks.length;
  byId('step-forward').disabled = !ticks.length;
  resizeCanvases();
  seek(ticks.length ? 0 : -1);
}());
