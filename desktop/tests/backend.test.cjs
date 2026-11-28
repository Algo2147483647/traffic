const { test } = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const { startBackend } = require('../backend.cjs');

test('bundled engine authenticates, simulates, switches presets, streams, and exits with parent', { timeout: 90000 }, async t => {
  const platform = process.platform === 'win32' ? 'win' : process.platform === 'darwin' ? 'mac' : 'linux';
  const backend = await startBackend({ runtime: path.resolve(__dirname, '../runtime', `${platform}-${process.arch}`), configs: path.resolve(__dirname, '../../public/example') });
  t.after(() => backend.stop());
  const headers = { 'X-Traffic-Token': backend.token, 'Content-Type': 'application/json' };
  const get = async route => {
    const r = await fetch(backend.url + route, { headers });
    assert.equal(r.status, 200); return r.json();
  };
  const control = async body => {
    const r = await fetch(backend.url + '/api/control', { method: 'POST', headers, body: JSON.stringify(body) });
    assert.equal(r.status, 200); return r.json();
  };
  assert.equal((await fetch(backend.url + '/api/health')).status, 401);
  assert.equal((await get('/api/health')).status, 'ok');
  const html = await fetch(backend.url, { headers });
  assert.match(html.headers.get('content-security-policy'), /frame-ancestors 'none'/);
  assert.match(await html.text(), /id="root"/);
  await control({ action: 'pause' });
  const paused = await get('/api/snapshot');
  assert.equal(paused.paused, true);
  const radio=await get('/api/communications');
  assert.equal(radio.layout.deployment.radius_m,256);
  assert.equal(radio.layout.sites.length,739);
  assert.equal(radio.observation.cells.length,2217);
  assert.equal(radio.observation.connected+radio.observation.outage+radio.observation.unsupported,radio.observation.terminals.length);
  assert.equal(radio.observation.cells.reduce((n,c)=>n+c.associated,0),radio.observation.connected);
  assert.ok(Math.abs(radio.observation.time_us-Math.round(paused.time*1e6)) <= 100001);
  await control({ action: 'step', delta: 0.05 });
  assert.ok((await get('/api/snapshot')).time > paused.time);
  const presets = await get('/api/presets');
  assert.equal(presets.presets.length, 1);
  assert.equal(presets.current_preset_id,'preset-3');
  await control({action:'set_preset',preset_id:'preset-3'});
  await control({action:'pause'});
  const city3=await get('/api/city');
  assert.equal(city3.interchanges[0].type,'stack');
  assert.equal(city3.interchanges[0].routes.length,12);
  await control({action:'step',delta:1});
  const map3=await get('/api/snapshot');
  assert.equal(map3.metro.lines.length,33);
  assert.ok(map3.communications.conserved);
  assert.ok(map3.communications.delivered_bits>0);
  assert.equal(map3.communications.cells.length,2217);
  await control({action:'set_communications',communications_enabled:false});
  await control({action:'step',delta:1});
  const off=await get('/api/snapshot');
  assert.equal(off.communications_enabled,false);assert.equal(off.communications,undefined);
  const offExport=await get('/api/communications');assert.equal(offExport.enabled,false);assert.equal(offExport.observation,null);
  await control({action:'set_communications',communications_enabled:true});
  await control({action:'step',delta:.1});
  const resumed=await get('/api/snapshot');assert.equal(resumed.communications_enabled,true);assert.ok(resumed.communications.conserved);assert.ok(resumed.communications.interval_s<.101);
  const abort = new AbortController();
  const stream = await fetch(backend.url + '/api/stream', { headers, signal: abort.signal });
  const { value } = await stream.body.getReader().read();
  assert.match(new TextDecoder().decode(value), /event: city/);
  abort.abort();
  // EOF also occurs when the owning Electron process crashes. No HTTP shutdown
  // endpoint or OS-specific process-tree utilities should be needed.
  backend.child.stdin.end();
  await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('Engine survived parent pipe closure')), 5000);
    backend.child.once('exit', () => { clearTimeout(timer); resolve(); });
  });
  await backend.stop();
  assert.notEqual(backend.child.exitCode, null);
  await assert.rejects(fetch(backend.url + '/api/health', { headers }));
});

test('missing engine rejects startup without hanging', async () => {
  await assert.rejects(startBackend({ runtime: path.join(__dirname, 'missing'), configs: __dirname }), /ENOENT/);
});
