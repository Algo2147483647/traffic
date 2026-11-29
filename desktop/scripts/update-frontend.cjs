const fs = require('node:fs');
const path = require('node:path');
const project = path.resolve(__dirname, '../..');
const source = path.join(project, 'desktop/frontend/dist');
function publish(destination) {
  fs.mkdirSync(destination, { recursive: true });
  // Assets first, then index; retain old hashed assets for already-open windows.
  for (const entry of fs.readdirSync(source)) {
    if (entry !== 'index.html') fs.cpSync(path.join(source, entry), path.join(destination, entry), { recursive: true });
  }
  const temporary = path.join(destination, 'index.html.tmp');
  fs.copyFileSync(path.join(source, 'index.html'), temporary);
  fs.renameSync(temporary, path.join(destination, 'index.html'));
  console.log('Updated frontend: ' + destination);
}
publish(path.join(project, 'frontend'));
const packaged = path.join(project, 'desktop/dist/win-unpacked/resources');
if (fs.existsSync(packaged)) publish(path.join(packaged, 'frontend'));
