const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const load = require('./load-typescript.cjs');

test('map gestures pan, zoom, select visible stations and detach completely', () => {
  const listeners = new Map();
  const state = { showRadio: false, camera: { panX: 0, panY: 0, zoom: 1 }, transform: {baseScale:1}, city: { intersections: [], interchanges: [] }, snapshot: { people: [], metro: { interchanges: [{ id: 'exchange', position: { x: 20, y: 30 }, stations: [1] }], stations: [{ id: 1, position: {x:20,y:30,z:-50} }] } } };
  const canvas = {
    addEventListener: (name, fn) => listeners.set(name, fn),
    removeEventListener: (name, fn) => { if (listeners.get(name) === fn) listeners.delete(name); },
    getBoundingClientRect: () => ({ left: 10, top: 15 }),
    classList: { add() {}, remove() {} },
  };
  let selection, zoom, draws = 0;
  const { bindMapGestures } = load(path.resolve(__dirname, '../../desktop/frontend/src/scene/interaction/mapGestures.ts'), { require: () => ({ scene: state, select: s => selection = s }) });
  const detach = bindMapGestures(canvas, { draw: () => draws++, screen: p => p, zoomAt: (...args) => zoom = args, nodeVisible: () => true, levelVisible: () => true, personLevel: () => 0 });
  listeners.get('pointerdown')({ pointerId: 1, clientX: 50, clientY: 50 });
  listeners.get('pointermove')({ pointerId: 1, clientX: 70, clientY: 80 });
  listeners.get('pointerup')({ pointerId: 1 });
  assert.equal(state.camera.panX, 20);
  assert.equal(state.camera.panY, 30);
  assert.equal(draws, 1);
  listeners.get('wheel')({ clientX: 30, clientY: 45, deltaY: -100, preventDefault() {} });
  assert.ok(zoom[0] > 1);
  assert.equal(zoom[1], 20);
  listeners.get('pointerdown')({ pointerId: 2, clientX: 30, clientY: 45 });
  listeners.get('pointerup')({ pointerId: 2 });
  listeners.get('click')({ clientX: 30, clientY: 45 });
  assert.equal(selection.type, 'metro-station');
  assert.equal(selection.id, 'exchange');
  state.showRadio=true;state.city.communications={sites:[{id:'BS1',position_m:{x:20,y:30,z:0},mast_height_m:25}]};
  listeners.get('click')({clientX:30,clientY:45});assert.equal(selection.type,'radio-site');assert.equal(selection.id,'BS1');
  detach();
  assert.equal(listeners.size, 0);
});

test('Mac pinch uses responsive anchored zoom and two-finger scrolling pans', () => {
  const listeners = new Map();
  const state = { camera: { panX: 0, panY: 0, zoom: 1 } };
  let zoom;
  const canvas = {
    addEventListener: (n, f) => listeners.set(n, f), removeEventListener() {},
    getBoundingClientRect: () => ({left: 10, top: 20, height: 800}),
    classList: {add() {}, remove() {}},
  };
  const {bindMapGestures} = load(path.resolve(__dirname, '../frontend/src/scene/interaction/mapGestures.ts'), {
    navigator: {platform: 'MacIntel'}, require: () => ({scene: state}),
  });
  bindMapGestures(canvas, {draw() {}, zoomAt: (...args) => zoom = args});
  const event = {clientX: 50, clientY: 60, deltaMode: 0, deltaX: 3, deltaY: -10, preventDefault() {}};
  listeners.get('wheel')(event);
  assert.equal(state.camera.panX, -3);
  assert.equal(state.camera.panY, 10);
  assert.equal(zoom, undefined);
  listeners.get('wheel')({...event, ctrlKey: true});
  assert.ok(Math.abs(zoom[0] - Math.exp(0.1)) < 1e-12);
  assert.equal(zoom[1], 40);
  assert.equal(zoom[2], 40);
  listeners.get('gesturestart')({...event, scale: 1});
  listeners.get('gesturechange')({...event, scale: 2});
  assert.equal(zoom[0], 2);
  listeners.get('wheel')({...event, ctrlKey: true});
  assert.equal(zoom[0], 2);
  listeners.get('gesturechange')({...event, scale: 3});
  assert.equal(zoom[0], 1.5);
  listeners.get('gestureend')(event);
});

test('renderer zoom crosses former limits and preserves its anchor', () => {
  const fs = require('node:fs');
  const source = fs.readFileSync(path.resolve(__dirname, '../frontend/src/scene/renderer/renderer.ts'), 'utf8');
  const body = source.slice(source.indexOf('    if (!state.transform) return;', source.indexOf('  function zoomAt(')), source.indexOf('  function resetView()'));
  const state = {transform: {baseScale: 2, baseOx: 10, baseOy: 20}, camera: {zoom: 1, panX: 0, panY: 0}};
  const currentTransform = () => ({scale: 2 * state.camera.zoom, ox: 10 + state.camera.panX, oy: 20 + state.camera.panY});
  const zoomAt = new Function('state', 'currentTransform', 'changed', 'draw', 'factor', 'x', 'y', body.slice(0, body.lastIndexOf('}')));
  const apply = factor => zoomAt(state, currentTransform, () => {}, () => {}, factor, 110, 220);
  apply(100);
  assert.equal(state.camera.zoom, 100);
  assert.equal(50 * currentTransform().scale + currentTransform().ox, 110);
  apply(0.00001);
  assert.ok(state.camera.zoom < 0.03);
  assert.equal(100 * currentTransform().scale + currentTransform().oy, 220);
  const before = {...state.camera};
  apply(Infinity);
  assert.deepEqual(state.camera, before);
});
