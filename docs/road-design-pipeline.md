# Building a road scene

Start with the [road scene protocol](standard/road-protocol.md). Place the source geometry in road.json, optional baseline generation steps in generation.json and simulation settings in simulation.json.

The application resolves external road endpoints, expands the interchange anchors, builds intersection surfaces and derives traffic controls. The [backend architecture standard](standard/core-backend-architecture.md) lists the packages responsible for each stage.

Use the same pipeline from the offline compiler:

```powershell
go run ./api/road-build -config public/example/Map3/road.json -check
go run ./api/road-build -config public/example/Map3/road.json -output expanded.json
```

The first command compiles the scene in memory. The second also writes the expanded compiler input through a temporary file in the destination directory. Keep the source road.json for editing and loading a preset.
