# Interchange Atlas

Open `index.html` to inspect the Map3 snapshot offline. To edit inputs and regenerate the network, run `start-editor.cmd` or start the editor from the project root:

    go run ./api/interchange-atlas -serve

The editor listens at http://127.0.0.1:8767/. To refresh the offline snapshot, run:

    go run ./api/interchange-atlas

The input and output tables follow the interchange generator's JSON contract. Each row shows its full path. Click an object or collection name to fold its descendants. Drag the divider to resize the sidebar, or use its arrow button to collapse and restore it.

Port pairs move together on three-arm interchanges. Hold Shift to move one port. Changes to shared diamond terminals translate their entrance and exit positions. Edits affect the preview only. If the generator rejects an input, the map and output table retain the last successful result.

`POST /generate` accepts the generator input and returns its result. `POST /preview` also returns sampled geometry for the map.

Coordinates and vectors use ordered triples `[x, y, z]`. Lengths are in metres, times in seconds, and speeds in metres per second. A speed limit of 20 means 72 km/h.

`conditions` supplies the required design inputs. Diamond cross streets use `terminals` to locate their directed entrance and exit mouths. `boundary_ways` can supply existing roads for lane-connection assembly. A trailing question mark marks an optional JSON field in the table.
