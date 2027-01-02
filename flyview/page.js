(function () {
  'use strict';
  const api = globalThis.FlyviewLive;
  const model = new api.LiveModel([]);
  let tickSource = null;
  let frameSource = null;
  let closed = false;

  function draw() { api.render(document, model); }
  function fail(error) { api.report(document, error); }
  function closeSources() {
    closed = true;
    if (tickSource) tickSource.close();
    if (frameSource) frameSource.close();
  }
  function streamError(event) {
    if (event && typeof event.data === 'string') fail(new Error(event.data));
  }
  function eventError(error) {
    if (!error || error.code !== 'STALE_EVENT') fail(error);
  }
  function connect() {
    if (closed) return;
    tickSource = new EventSource('/events');
    frameSource = new EventSource('/frames');
    tickSource.addEventListener('tick', function (event) {
      try { model.acceptTick(event.data); draw(); } catch (error) { eventError(error); }
    });
    frameSource.addEventListener('frame', function (event) {
      try { model.acceptFrame(event.data); draw(); } catch (error) { eventError(error); }
    });
    [tickSource, frameSource].forEach(function (source) {
      source.addEventListener('gap', function (event) {
        try { fail(new Error(event.data)); } catch (error) { fail(error); }
      });
      source.addEventListener('error', streamError);
      source.addEventListener('close', function (event) {
        try { fail(new Error(event.data)); } catch (error) { fail(error); }
        closeSources();
      });
    });
  }

  fetch('/snapshot', { cache: 'no-store' }).then(function (response) {
    if (!response.ok) throw new Error('snapshot HTTP ' + response.status);
    return response.json();
  }).then(function (snapshot) {
    model.acceptSnapshot(snapshot);
    draw();
    if (!snapshot.closed) connect();
  }).catch(function (error) {
    fail(error);
  });
}());
