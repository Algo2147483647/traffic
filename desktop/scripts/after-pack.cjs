const path = require('node:path');
const fs = require('node:fs');
const { spawnSync } = require('node:child_process');

module.exports = async context => {
  if (context.electronPlatformName !== 'win32' || process.platform !== 'win32') return;
  const project = path.resolve(__dirname, '../..');
  const executable = path.join(context.appOutDir, 'Meridian Traffic.exe');
  const result = spawnSync('powershell.exe', ['-NoProfile', '-NonInteractive', '-Command', `
    $shortcut = (New-Object -ComObject WScript.Shell).CreateShortcut($env:TRAFFIC_SHORTCUT)
    $shortcut.TargetPath = $env:TRAFFIC_EXECUTABLE
    $shortcut.WorkingDirectory = Split-Path -LiteralPath $env:TRAFFIC_EXECUTABLE
    $shortcut.IconLocation = $env:TRAFFIC_EXECUTABLE + ',0'
    $shortcut.Description = 'Launch Meridian Traffic'
    $shortcut.Save()
  `], { windowsHide: true, encoding: 'utf8', env: { ...process.env,
    TRAFFIC_SHORTCUT: path.join(project, 'Traffic.lnk'), TRAFFIC_EXECUTABLE: executable } });
  if (result.error || result.status !== 0) throw result.error || new Error(result.stderr);
  fs.copyFileSync(path.join(context.appOutDir, 'resources/traffic-runtime/traffic.exe'), path.join(project, 'traffic.exe'));
  require('./update-frontend.cjs');
};
