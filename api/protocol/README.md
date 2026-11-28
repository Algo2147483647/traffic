# API protocol boundary

API owns strict decoding, document versions, wire adaptation, external manifest validation, command validation and input defaults. Domain types and non-mutating physical/business constraints remain in core/config. Defaults are passed into graph/runtime construction explicitly, including the initial metro and taxi configuration.

The core import guard prevents protocol and I/O implementation from returning to runtime packages. See docs/core-api-boundary.md and docs/core-boundary-inventory.json for ownership and audit evidence.
