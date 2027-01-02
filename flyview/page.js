(function () {
  'use strict';
  const api = globalThis.FlyviewLive;
  const growthApi = globalThis.FlyviewGrowth;
  const curveApi = globalThis.FlyviewCurves;
  const winnerApi = globalThis.FlyviewWinners;
  const model = new api.LiveModel([]);
  const growthModel = growthApi ? new growthApi.GrowthModel() : null;
  const winnerModel = winnerApi ? new winnerApi.WinnerModel() : null;
  let tickSource = null;
  let frameSource = null;
  let growthSource = null;
  let closed = false;

  if (curveApi) {
    const curveModel = new curveApi.CurvesModel();
    curveModel.accept(curveApi.madeUpCSV);
    curveApi.renderCurves(document, curveModel);
  }
  if (winnerApi && winnerModel) {
    try {
      const demo = winnerApi.madeUpWinnerJSON;
      if (typeof demo === 'string') {
        winnerModel.accept(demo);
        winnerApi.renderWinners(document, winnerModel);
      }
    } catch (error) {
      winnerApi.reportWinners(document, error);
    }
  }

  function draw() {
    api.render(document, model);
    if (growthApi) growthApi.renderGrowth(document, growthModel);
  }
  function fail(error) { api.report(document, error); }
  function growthFail(error) { if (growthApi) growthApi.reportGrowth(document, error); }
  function closeSources() {
    closed = true;
    if (tickSource) tickSource.close();
    if (frameSource) frameSource.close();
    if (growthSource) growthSource.close();
  }
  function streamError(event) {
    if (event && typeof event.data === 'string') fail(new Error(event.data));
  }
  function eventError(error) {
    if (!error || error.code !== 'STALE_EVENT') fail(error);
  }
  function growthEventError(error) {
    if (!error || error.code !== 'STALE_EVENT') growthFail(error);
  }
  function connect() {
    if (closed) return;
    tickSource = new EventSource('/events');
    frameSource = new EventSource('/frames');
    if (growthApi) growthSource = new EventSource('/growth');
    tickSource.addEventListener('tick', function (event) {
      try { model.acceptTick(event.data); draw(); } catch (error) { eventError(error); }
    });
    frameSource.addEventListener('frame', function (event) {
      try { model.acceptFrame(event.data); draw(); } catch (error) { eventError(error); }
    });
    if (growthSource) {
      growthSource.addEventListener('growth', function (event) {
        try { growthModel.accept(event.data); draw(); } catch (error) { growthEventError(error); }
      });
      growthSource.addEventListener('gap', function (event) {
        try { growthFail(new Error(event.data)); } catch (error) { growthFail(error); }
      });
      growthSource.addEventListener('error', function (event) {
        if (event && typeof event.data === 'string') growthFail(new Error(event.data));
      });
      growthSource.addEventListener('close', function (event) {
        try { growthFail(new Error(event.data)); } catch (error) { growthFail(error); }
        closeSources();
      });
    }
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
    let growthSnapshotError = null;
    if (growthApi) {
      try { growthModel.acceptSnapshot(snapshot); } catch (error) { growthSnapshotError = error; }
    }
    model.acceptSnapshot(snapshot);
    draw();
    if (growthSnapshotError) growthFail(growthSnapshotError);
    if (!snapshot.closed) connect();
  }).catch(function (error) {
    fail(error);
  });
}());
