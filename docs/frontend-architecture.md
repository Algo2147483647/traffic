# Desktop frontend boundaries

`app` owns service orchestration and stream lifecycle. `api` owns generated contracts and pure HTTP/SSE transport; it never imports state, features or React. `features` owns business interaction and form drafts. `scene` owns spatial compilation, drawing, camera and gestures. Gesture business callbacks are injected by app. `ui` holds reusable panels, and `platform` owns preference access.

State storage is split between city, simulation and workspace. The existing `scene` object is an accessor facade for the drawing implementation, not duplicate storage. Notifications have independent channels. Static panel shells subscribe only to city/workspace; live inspectors and statistics subscribe to simulation too. Duplicate city payloads retain object identity and compiled mesh caches. A changed city clears route results and cancels pending route work.

SSE is the authoritative city stream. Preset commands no longer race it with an extra city GET. Connection cleanup closes SSE, aborts initial HTTP requests and prevents their late responses from changing state. Route requests start only with both endpoints and use cancellation plus a revision guard.

The frame scheduler coalesces invalidations and cancels pending work on disposal. Existing draw routines, markup and stylesheet remain unchanged except import wiring and injected callbacks. This change does not introduce a new 3D engine or alter backend geometry.

Focused checks cover channel isolation, duplicate city identity, collapse persistence, gesture cleanup, scheduler disposal and spatial surface fidelity.
