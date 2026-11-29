# Meridian Traffic

Desktop traffic simulation with a Go core and React/Electron UI.

## Structure

- `api/`: executable entrypoints, input adapters, application assembly and local HTTP/SSE.
- `core/`: infrastructure, operations, simulation, schedulers, algorithm execution and utilities.
- `experiments/`: replaceable Go and Python algorithms implementing core contracts.
- `desktop/frontend/`: React application served externally with an embedded fallback.
- `desktop/`: Electron lifecycle and packaging.
- `public/example/`: map, facility and startup configuration.
- `docs/architecture.md`: dependency boundaries and verification limitations.

## Run and package

Requires Go 1.24+ and Node 22.13+ for development.

```sh
npm ci
npm --prefix desktop ci
npm run build
npm start
# Full package, only when needed:
npm run desktop:pack
```

Packaging replaces `desktop/dist/win-unpacked`, root `traffic.exe`, and `Traffic.lnk`. Launch the shortcut for the desktop application. There is no independent Web preview.

## Update the interface without rebuilding EXEs

After the initial EXE upgrade that adds external resource support:

```sh
npm run frontend:update
```

This builds React/TypeScript and publishes assets to root `frontend/` and,
when present, `desktop/dist/win-unpacked/resources/frontend/`. It does not
compile Go or repackage Electron. Refresh the desktop window using View > Reload.
The development desktop reads `desktop/frontend/dist/` directly.

The standalone backend reads `frontend/` beside its executable, regardless of
the working directory. Override this with `-frontend-dir <directory>`.
Packaged Electron reads `resources/frontend/` (macOS: inside the app's
Contents/Resources directory). For installed copies, copy the complete built
frontend directory there; the update command only updates this checkout's Windows
package, not other installed copies.

If the external directory or index.html is absent, the embedded frontend is used.
A missing asset in an external bundle returns 404 rather than mixing versions.
Updates publish assets before index.html and retain older hashed assets for open
windows. Static responses disable caching so a reload sees the update.
Frontend changes requiring new backend APIs still require a backend upgrade.
A full desktop package rebuild refreshes the embedded fallback as well.

## Independent update commands

| Change | Command | Effect |
| --- | --- | --- |
| Interface | npm run frontend:update | Builds and publishes frontend only; reload window |
| Go backend | npm run backend:update | Compiles runtime, copies root backend and existing local Windows package backend; restart application |
| Electron shell / full release | npm run desktop:pack | Builds frontend and backend, then packages Electron |
| Both interface and backend | Run both update commands | No Electron repackaging |

npm run desktop:update remains a compatibility alias for full packaging.
npm start now launches the existing development runtime without rebuilding.
For a fresh checkout, run npm run build once before npm start.
Backend-only updates require an existing desktop/frontend/dist/index.html for the
embedded fallback. They do not regenerate frontend types or build React.
When backend API types change, also regenerate/check and update the frontend as needed.
Close the application before backend updates on Windows; restarting interrupts
the current simulation. Other installed copies and macOS app bundles must be
updated separately; these commands do not modify installed/signed app bundles.
