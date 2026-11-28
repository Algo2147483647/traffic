# Desktop architecture

The only product entry is Electron (`desktop`). React lives in `desktop/frontend`; city resources live in `public/example`. Root npm start/dev launch Electron.

`api/traffic`, `api/road-build`, `api/interchange`, and `api/experiment` are executable adapters. `api/app` assembles domain services and injects native experiment closures. `api/server` serves the embedded desktop frontend and local HTTP/SSE transport. `api/typegen` generates frontend types.

`api/road.BuildGraph` normalizes external city and way settings, then calls the core compiler. `core` must not import `api`, desktop code, or concrete experiments. Core owns domain value types, state invariants and execution contracts. API protocol adapters refer inward to those types. Geometry, topology, runtime envelope consistency and domain safety remain core responsibilities.

`experiments` implements core-defined capabilities. Application assembly selects implementations; map configurations never introduce an executable map-specific path.

The standalone Web preview, worker, migration CLI, root scripts and legacy testdata were retired. Some historical tests still refer to the removed legacy fixtures; these need replacement with generated fixtures before a full regression run. This change validates compilation and targeted desktop/API/Map3 paths only.
