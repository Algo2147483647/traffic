const path = require('node:path');
const fs = require('node:fs');
const { build } = require('./build.cjs');

const project = path.resolve(__dirname, '../..');
const folder = build(process.platform, process.arch, { frontend: false });
const filename = process.platform === 'win32' ? 'traffic.exe' : 'traffic';
const source = path.join(folder, filename);
const destinations = [path.join(project, filename)];
// Update the existing local Windows package without rebuilding the Electron shell.
const packaged = path.join(project, 'desktop/dist/win-unpacked/resources/traffic-runtime');
if (process.platform === 'win32' && process.arch === 'x64' && fs.existsSync(packaged)) {
  destinations.push(path.join(packaged, filename));
}
for (const destination of destinations) {
  try {
    fs.copyFileSync(source, destination);
    console.log('Updated backend: ' + destination);
  } catch (error) {
    throw new Error('Could not replace ' + destination + '. Close the running application, then retry. ' + error.message);
  }
}
console.log('Restart the backend/application to load the update. The running simulation is not preserved.');
