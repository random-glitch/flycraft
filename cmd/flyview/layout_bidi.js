const fs = require('node:fs');
const path = require('node:path');

const pageUrl = process.argv[2];
const remotePort = process.argv[3];
const screenshotDirectory = process.argv[4] || '';
const viewports = [
  { width: 1280, height: 720 },
  { width: 1600, height: 900 },
  { width: 1024, height: 768 },
  { width: 390, height: 844 },
];

function delay(milliseconds) {
  return new Promise((resolve) => setTimeout(resolve, milliseconds));
}

function openSocket() {
  return new Promise((resolve, reject) => {
    const socket = new WebSocket(`ws://127.0.0.1:${remotePort}/session`);
    let settled = false;
    socket.onopen = () => {
      settled = true;
      resolve(socket);
    };
    socket.onerror = () => {
      if (!settled) {
        settled = true;
        reject(new Error('Firefox WebSocket handshake failed'));
      }
    };
    socket.onclose = () => {
      if (!settled) {
        settled = true;
        reject(new Error('Firefox WebSocket closed during handshake'));
      }
    };
  });
}

async function connect() {
  let lastError;
  for (let attempt = 0; attempt < 100; attempt++) {
    try {
      return await openSocket();
    } catch (error) {
      lastError = error;
      await delay(100);
    }
  }
  throw new Error(`could not connect to Firefox: ${lastError.message}`);
}

function pageGeometry() {
  const box = function (rectangle) {
    return {
      left: rectangle.left,
      top: rectangle.top,
      right: rectangle.right,
      bottom: rectangle.bottom,
      width: rectangle.width,
      height: rectangle.height,
    };
  };
  const rectangle = function (element) {
    return box(element.getBoundingClientRect());
  };
  const style = function (element) {
    const value = getComputedStyle(element);
    return {
      display: value.display,
      visibility: value.visibility,
      opacity: value.opacity,
      overflowX: value.overflowX,
      overflowY: value.overflowY,
      textOverflow: value.textOverflow,
      whiteSpace: value.whiteSpace,
    };
  };
  const layout = document.querySelector('.layout');
  const gamePanel = document.querySelector('#game-panel');
  const brainPanel = document.querySelector('.brain-panel');
  const brainGroups = document.querySelector('.brain-groups');
  const memoryGroup = document.querySelector('.kind-group.kind-memory');
  const cells = Array.from(document.querySelectorAll('.cell')).map(function (cell) {
    const name = cell.querySelector('.cell-name');
    const count = cell.querySelector('.cell-count');
    const range = document.createRange();
    range.selectNodeContents(name);
    return {
      name: name.textContent,
      count: count.textContent,
      memory: Boolean(cell.closest('.kind-group.kind-memory')),
      cellRect: rectangle(cell),
      nameRect: rectangle(name),
      countRect: rectangle(count),
      textRects: Array.from(range.getClientRects()).map(box),
      cellStyle: style(cell),
      nameStyle: style(name),
      countStyle: style(count),
      nameClient: { width: name.clientWidth, height: name.clientHeight },
      nameScroll: { width: name.scrollWidth, height: name.scrollHeight },
    };
  });
  return JSON.stringify({
    viewport: { width: window.innerWidth, height: window.innerHeight },
    document: {
      clientWidth: document.documentElement.clientWidth,
      scrollWidth: document.documentElement.scrollWidth,
      bodyScrollWidth: document.body.scrollWidth,
      scrollHeight: document.documentElement.scrollHeight,
    },
    layoutNoGame: layout.classList.contains('no-game'),
    gamePanelHidden: gamePanel.hidden,
    layoutColumns: getComputedStyle(layout).gridTemplateColumns,
    brainPanel: rectangle(brainPanel),
    brainGroups: rectangle(brainGroups),
    memoryGroup: memoryGroup ? rectangle(memoryGroup) : null,
    memoryCells: memoryGroup ? Array.from(memoryGroup.querySelectorAll('.cells')).map(rectangle) : [],
    cells: cells,
  });
}

function check(condition, message) {
  if (!condition) throw new Error(message);
}

function inside(inner, outer, tolerance) {
  return inner.left >= outer.left - tolerance && inner.right <= outer.right + tolerance &&
    inner.top >= outer.top - tolerance && inner.bottom <= outer.bottom + tolerance;
}

function intersects(first, second) {
  return Math.min(first.right, second.right) - Math.max(first.left, second.left) > 0.01 &&
    Math.min(first.bottom, second.bottom) - Math.max(first.top, second.top) > 0.01;
}

function checkGeometry(geometry, viewport) {
  const label = `${viewport.width}x${viewport.height}`;
  check(geometry.viewport.width === viewport.width && geometry.viewport.height === viewport.height,
    `${label}: browser viewport is ${geometry.viewport.width}x${geometry.viewport.height}`);
  check(geometry.cells.length === 64, `${label}: rendered ${geometry.cells.length} cells, want 64`);
  const memory = geometry.cells.filter((cell) => cell.memory);
  check(memory.length === 48, `${label}: rendered ${memory.length} memory cells, want 48`);
  check(memory.every((cell) => cell.name.length >= 40), `${label}: memory fixture names are not long`);
  check(memory.some((cell) => !/\s/.test(cell.name)), `${label}: unbroken name fixture is missing`);
  const counts = geometry.cells.map((cell) => cell.count);
  check(counts.includes('0'), `${label}: zero count is missing`);
  check(counts.some((count) => /^\d$/.test(count)), `${label}: single-digit count is missing`);
  check(counts.some((count) => /^\d{5}$/.test(count)), `${label}: five-digit count is missing`);
  check(counts.some((count) => /^\d{6}$/.test(count)), `${label}: six-digit count is missing`);
  check(!geometry.layoutNoGame && !geometry.gamePanelHidden, `${label}: recorded extras did not render the game panel`);
  check(geometry.document.scrollWidth <= geometry.document.clientWidth + 1,
    `${label}: document horizontal overflow ${geometry.document.scrollWidth}/${geometry.document.clientWidth}`);
  check(geometry.document.bodyScrollWidth <= geometry.document.clientWidth + 1,
    `${label}: body horizontal overflow ${geometry.document.bodyScrollWidth}/${geometry.document.clientWidth}`);
  for (const cell of geometry.cells) {
    const prefix = `${label} ${cell.name}`;
    check(cell.count !== '—', `${prefix}: count was not rendered`);
    check(cell.nameStyle.textOverflow !== 'ellipsis', `${prefix}: ellipsis is enabled`);
    check(cell.nameStyle.whiteSpace !== 'nowrap', `${prefix}: name cannot wrap`);
    check(cell.nameStyle.overflowX !== 'hidden' && cell.nameStyle.overflowY !== 'hidden', `${prefix}: name clips overflow`);
    check(cell.cellStyle.overflowX !== 'hidden' && cell.cellStyle.overflowY !== 'hidden', `${prefix}: cell clips overflow`);
    check(cell.nameStyle.display !== 'none' && cell.nameStyle.visibility !== 'hidden' && Number(cell.nameStyle.opacity) > 0,
      `${prefix}: name is not visible`);
    check(cell.countStyle.display !== 'none' && cell.countStyle.visibility !== 'hidden' && Number(cell.countStyle.opacity) > 0,
      `${prefix}: count is not visible`);
    check(inside(cell.nameRect, cell.cellRect, 1), `${prefix}: name rectangle leaves its cell`);
    check(inside(cell.countRect, cell.cellRect, 1), `${prefix}: count rectangle leaves its cell`);
    check(!intersects(cell.nameRect, cell.countRect), `${prefix}: name and count rectangles intersect`);
    check(cell.nameScroll.width <= cell.nameClient.width + 1, `${prefix}: name has horizontal clipped content`);
    check(cell.nameScroll.height <= cell.nameClient.height + 2, `${prefix}: name has vertical clipped content`);
    for (const textRect of cell.textRects) {
      check(inside(textRect, cell.cellRect, 2), `${prefix}: text rectangle leaves its cell`);
      check(inside(textRect, cell.nameRect, 2), `${prefix}: text rectangle leaves its name rectangle`);
    }
  }
  if (viewport.width > 850) {
    check(geometry.layoutColumns.split(/\s+/).filter(Boolean).length === 3,
      `${label}: expected three layout columns, got ${geometry.layoutColumns}`);
    check(geometry.memoryGroup !== null, `${label}: memory group is missing`);
    check(geometry.memoryGroup.width >= geometry.brainGroups.width - 2,
      `${label}: memory group uses ${geometry.memoryGroup.width}px of ${geometry.brainGroups.width}px available`);
    check(geometry.memoryCells.length > 0, `${label}: memory cells are missing`);
    for (const cells of geometry.memoryCells) {
      check(cells.width >= geometry.brainGroups.width * 0.75,
        `${label}: memory cells use ${cells.width}px of ${geometry.brainGroups.width}px available`);
    }
  }
}

async function run() {
  if (typeof WebSocket === 'undefined') throw new Error('Node.js WebSocket support is required');
  const socket = await connect();
  let nextId = 0;
  const pending = new Map();
  socket.onmessage = (event) => {
    const message = JSON.parse(event.data);
    const request = pending.get(message.id);
    if (!request) return;
    pending.delete(message.id);
    clearTimeout(request.timer);
    if (message.type === 'error') {
      request.reject(new Error(`${message.method || 'BiDi command'}: ${JSON.stringify(message)}`));
    } else {
      request.resolve(message.result);
    }
  };
  socket.onclose = () => {
    for (const request of pending.values()) {
      clearTimeout(request.timer);
      request.reject(new Error('Firefox WebSocket closed'));
    }
    pending.clear();
  };
  const call = (method, params) => new Promise((resolve, reject) => {
    const id = ++nextId;
    const timer = setTimeout(() => {
      pending.delete(id);
      reject(new Error(`${method} timed out`));
    }, 10000);
    pending.set(id, { resolve, reject, timer });
    socket.send(JSON.stringify({ id, method, params }));
  });
  try {
    await call('session.new', { capabilities: {} });
    const tree = await call('browsingContext.getTree', {});
    check(tree.contexts.length > 0, 'Firefox has no browsing context');
    const context = tree.contexts[0].context;
    for (const viewport of viewports) {
      await call('browsingContext.setViewport', { context, viewport });
      await call('browsingContext.navigate', { context, url: pageUrl, wait: 'complete' });
      await call('script.evaluate', {
        expression: 'new Promise(function (resolve) { requestAnimationFrame(function () { requestAnimationFrame(function () { resolve(true); }); }); })',
        target: { context },
        awaitPromise: true,
      });
      const evaluation = await call('script.evaluate', {
        expression: `(${pageGeometry.toString()})()`,
        target: { context },
        awaitPromise: true,
      });
      check(evaluation.type === 'success' && evaluation.result.type === 'string',
        `${viewport.width}x${viewport.height}: geometry evaluation failed: ${JSON.stringify(evaluation)}`);
      const geometry = JSON.parse(evaluation.result.value);
      checkGeometry(geometry, viewport);
      console.log(`${viewport.width}x${viewport.height}: ${geometry.cells.length} cells, no overflow or label/count intersection`);
      if (screenshotDirectory && (viewport.width === 1280 || viewport.width === 390)) {
        fs.mkdirSync(screenshotDirectory, { recursive: true });
        const prefix = path.join(screenshotDirectory, `flyview-${viewport.width}x${viewport.height}`);
        await call('script.evaluate', {
          expression: "document.querySelector('.brain-panel').scrollIntoView({block: 'start'}); true",
          target: { context },
          awaitPromise: false,
        });
        await call('script.evaluate', {
          expression: 'new Promise(function (resolve) { requestAnimationFrame(function () { resolve(true); }); })',
          target: { context },
          awaitPromise: true,
        });
        for (const [suffix, origin] of [['', 'viewport'], ['-full', 'document']]) {
          const screenshot = await call('browsingContext.captureScreenshot', { context, origin });
          check(screenshot && typeof screenshot.data === 'string', `${prefix}${suffix}: screenshot failed: ${JSON.stringify(screenshot)}`);
          fs.writeFileSync(`${prefix}${suffix}.png`, Buffer.from(screenshot.data, 'base64'));
        }
        console.log(`${prefix}.png and ${prefix}-full.png`);
      }
    }
  } finally {
    socket.close();
  }
}

const watchdog = setTimeout(() => {
  console.error('Firefox layout check timed out');
  process.exit(1);
}, 40000);
run().then(() => clearTimeout(watchdog), (error) => {
  clearTimeout(watchdog);
  console.error(error.stack || error);
  process.exitCode = 1;
});
