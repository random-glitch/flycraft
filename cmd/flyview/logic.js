(function (root, factory) {
  const api = factory();
  if (typeof module !== 'undefined' && module.exports) {
    module.exports = api;
  }
  root.FlyviewLogic = api;
}(typeof globalThis !== 'undefined' ? globalThis : this, function () {
  'use strict';

  function tickDurations(steps) {
    return steps.map(function (value) {
      const number = Number(value);
      if (!Number.isFinite(number) || number <= 0) {
        return 0.1;
      }
      return number * 0.1;
    });
  }

  function makeTimeIndex(durations) {
    const ends = [];
    let total = 0;
    (durations || []).forEach(function (value) {
      const duration = Number.isFinite(value) ? Math.max(0, value) : 0;
      total += duration;
      ends.push(total);
    });
    return { ends: ends, total: total };
  }

  function tickIndexAtEnds(elapsedMs, ends, speed) {
    if (!ends || ends.length === 0) {
      return -1;
    }
    const rate = Number.isFinite(speed) && speed > 0 ? speed : 1;
    const elapsed = Number.isFinite(elapsedMs) ? Math.max(0, elapsedMs) : 0;
    const brainTime = elapsed * rate;
    let low = 0;
    let high = ends.length - 1;
    let result = ends.length - 1;
    while (low <= high) {
      const middle = Math.floor((low + high) / 2);
      if (brainTime < ends[middle]) {
        result = middle;
        high = middle - 1;
      } else {
        low = middle + 1;
      }
    }
    return result;
  }

  function tickIndexAtTime(elapsedMs, durations, speed) {
    if (durations && !Array.isArray(durations) && Array.isArray(durations.ends)) {
      return tickIndexAtEnds(elapsedMs, durations.ends, speed);
    }
    return tickIndexAtEnds(elapsedMs, makeTimeIndex(durations).ends, speed);
  }

  function fadeLevel(age) {
    if (!Number.isFinite(age) || age <= 0) {
      return 1;
    }
    if (age >= 3) {
      return 0;
    }
    return Math.round(Math.max(0, 1 - age * 0.35) * 100) / 100;
  }

  function scrubIndexFromFraction(fraction, count) {
    if (!Number.isFinite(count) || count <= 0) {
      return -1;
    }
    const value = Number.isFinite(fraction) ? fraction : 0;
    const clamped = Math.max(0, Math.min(1, value));
    return Math.min(count - 1, Math.floor(clamped * count));
  }

  function scrubFractionFromClient(clientX, left, width) {
    if (!Number.isFinite(width) || width <= 0) {
      return 0;
    }
    const value = (clientX - left) / width;
    if (!Number.isFinite(value)) {
      return 0;
    }
    return Math.max(0, Math.min(1, value));
  }

  function trailScale(positions, width, height, padding) {
    if (!positions || !positions.length || !Number.isFinite(width) || !Number.isFinite(height) || width <= 0 || height <= 0) {
      return null;
    }
    let minX = Infinity;
    let maxX = -Infinity;
    let minZ = Infinity;
    let maxZ = -Infinity;
    let count = 0;
    positions.forEach(function (position) {
      if (!position || !Number.isFinite(position.x) || !Number.isFinite(position.z)) return;
      minX = Math.min(minX, position.x);
      maxX = Math.max(maxX, position.x);
      minZ = Math.min(minZ, position.z);
      maxZ = Math.max(maxZ, position.z);
      count++;
    });
    if (!count) return null;
    const requestedPadding = Number.isFinite(padding) ? Math.max(0, padding) : 12;
    const pad = Math.min(requestedPadding, width / 4, height / 4);
    const availableWidth = Math.max(0, width - pad * 2);
    const availableHeight = Math.max(0, height - pad * 2);
    const rangeX = maxX - minX;
    const rangeZ = maxZ - minZ;
    let scale = Infinity;
    if (rangeX > 0) scale = Math.min(scale, availableWidth / rangeX);
    if (rangeZ > 0) scale = Math.min(scale, availableHeight / rangeZ);
    if (!Number.isFinite(scale)) scale = 1;
    scale = Math.max(0, scale);
    return {
      minX: minX, minZ: minZ, maxX: maxX, maxZ: maxZ,
      scale: scale,
      offsetX: pad + (availableWidth - rangeX * scale) / 2 - minX * scale,
      offsetY: pad + (availableHeight - rangeZ * scale) / 2 - minZ * scale,
      width: width, height: height, padding: pad
    };
  }

  function trailPoint(position, transform) {
    if (!position || !transform) return null;
    return {
      x: transform.offsetX + position.x * transform.scale,
      y: transform.offsetY + position.z * transform.scale
    };
  }

  function logActivityLevel(value, maximum) {
    const number = Number(value);
    if (!Number.isFinite(number) || number <= 0) return 0;
    const top = Number.isFinite(maximum) && maximum > 0 ? maximum : 1;
    const bounded = Math.min(number, top);
    return Math.log1p(bounded) / Math.log1p(top);
  }

  function activityGridlines(maximum) {
    const top = Number.isFinite(maximum) && maximum > 0 ? maximum : 1;
    const lines = [];
    for (let value = 1; value <= top; value *= 10) {
      lines.push({ value: value, level: logActivityLevel(value, top) });
      if (value > top / 10) break;
    }
    if (!lines.length || lines[lines.length - 1].value !== top) {
      const last = lines[lines.length - 1];
      if (last && 1 - last.level < 0.08) {
        lines[lines.length - 1] = { value: top, level: 1 };
      } else {
        lines.push({ value: top, level: 1 });
      }
    }
    return lines;
  }

  return {
    tickDurations: tickDurations,
    makeTimeIndex: makeTimeIndex,
    tickIndexAtEnds: tickIndexAtEnds,
    tickIndexAtTime: tickIndexAtTime,
    fadeLevel: fadeLevel,
    scrubIndexFromFraction: scrubIndexFromFraction,
    scrubFractionFromClient: scrubFractionFromClient,
    trailScale: trailScale,
    trailPoint: trailPoint,
    logActivityLevel: logActivityLevel,
    activityGridlines: activityGridlines
  };
}));
