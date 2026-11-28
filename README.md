# Meridian Traffic

Desktop traffic simulation with a Go core and React/Electron UI.

## Structure

- `api/`: executable entrypoints, input adapters, application assembly and local HTTP/SSE.
- `core/`: infrastructure, operations, simulation, schedulers, algorithm execution and utilities.
- `experiments/`: replaceable Go and Python algorithms implementing core contracts.
- `desktop/frontend/`: React application embedded into the Go runtime.
- `desktop/`: Electron lifecycle and packaging.
- `public/example/`: map, facility and startup configuration.
- `docs/architecture.md`: dependency boundaries and verification limitations.

## Run and package

Requires Go 1.24+ and Node 22.13+ for development.

```sh
npm ci
npm --prefix desktop ci
npm start
npm run desktop:update
```

Packaging replaces `desktop/dist/win-unpacked`, root `traffic.exe`, and `Traffic.lnk`. Launch the shortcut for the desktop application. There is no independent Web preview.
