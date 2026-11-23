# Map 1 communications simulation

## Implemented scope

Map 1 contains 700 sites and 2,100 directional cells. JSON defines a 256 m hexagonal deployment radius, 443.405 m nearest-site spacing and 384 m row pitch. The lattice is not drawn. Map 2 has no radio layout. Coordinates, propagation assumptions and traffic parameters live in `example/Map1/communications-generation.json`; `scripts/generate_communications.py` generates `communications.json`.

The runtime implements deterministic strongest-power association, finite downlink data queues, demand-capped max-min fair bandwidth, co-channel interference, SINR, delivered throughput and bandwidth utilization. This is an outdoor fluid model, not a standards-compliant NR packet simulator.

## Time and ownership

Infrastructure owns validation and facilities. `internal/communications_scheduling/runtime.go` owns queues, allocation and accounting. World composition supplies committed road, taxi and rail poses after the mobility tick; it advances radio every 0.1 s (configured as a multiple of the 50 ms world step). Reads and rendering never advance queues. A published radio sample may trail world time by less than one radio interval; its own timestamp and stamp identify the boundary. Reset and topology replacement create a new runtime. Without the optional traffic object, legacy configurations remain pure link-budget observations.

Stable IDs include run, topology and entity namespace. Vehicle/train passengers follow their carrier; transfers preserve identity. Completing a task retires the UE and accounts for its remaining data. Traffic passenger and task counts are never modified by radio execution.

## Channel and interference

Physical units are metres, seconds, Hz, W and bits. Friis reference loss followed by log-distance loss uses 3D distance, configured parabolic antenna gain and vehicle penetration loss. Thermal noise is k T B F. The 256 m horizontal limit restricts association only. All active cells participate in interference, including transmitters outside that radius. Underground and below-reference-distance links remain unsupported, with no invented tunnel model.

Each cell assigns contiguous, nonoverlapping subbands in stable UE-ID order. The carrier frequency is its centre; the initial band edge is frequency minus bandwidth/2. A transmitting cell uses constant power spectral density P/carrier-bandwidth; unused spectrum carries no traffic power. For each scheduled UE:

- Desired power is full-band received power times allocated/carrier bandwidth.
- Interference is the linear sum of other cells' received power times overlapping allocated bandwidth divided by the interfering carrier bandwidth.
- Noise uses the receiver's allocated bandwidth. SINR = desired/(noise + interference).
- Idle cells contribute zero interference; disjoint frequency bands do not interfere. Other sectors of the same site are independent interfering cells.

The resulting SINR is a flat-PSD average over the allocated band, not per-resource-block effective SINR. This analytic approach is consistent with the distinction between signal, noise and co-channel power in [ns-3 LTE SINR testing](https://www2.nsnam.org/docs/models/html/lte-testing.html) and the simplified models in [ns-3 spectrum documentation](https://www2.nsnam.org/docs/models/html/spectrum.html). No ns-3 integration is claimed.

## Scheduler and traffic ledger

Map 1 offers 2 Mbps per terminal, with a 4 Mbit queue. A newly observed UE starts its application at that boundary; arrivals begin in the next interval. Every existing active UE generates offered-rate times interval bits, even in outage. Overflow is dropped. The spectral-efficiency assumption is min(7.4, 0.75 log2(1 + linear-SINR/1.5)); all constants are JSON parameters.

Required bandwidth comes from queued bits/interval divided by the previous sampled spectral efficiency (thermal SNR initializes a new UE). Max-min water filling shares the carrier and redistributes unused demand caps. Actual interference is then evaluated for the complete allocation. Delivered bits are min(queue, allocated-bandwidth times actual efficiency times interval). The previous-interval estimate is causal; it does not claim perfect instantaneous channel knowledge. An allocation remains reserved throughout the interval, even if its queue empties early.

Global cumulative accounting satisfies:

`offered_bits = delivered_bits + dropped_bits + retired_bits + queued_bits`

`conserved` checks this relation with floating-point tolerance. Terminal counters cover their active lifetime. Cell `delivered_bits` covers the current interval; global and terminal `delivered_bits` are cumulative. Interval throughput is actual dequeued bits/interval, while average throughput is total delivered bits/active radio time. Neither is an unconstrained capacity estimate. Unscheduled UEs have null SINR and zero allocated bandwidth/throughput.

## Visualization and export

The right-side All / Traffic / Communications icons change presentation only. Every visible admitted UE has a serving-site connection. Heat can show associated users or resource utilization; utilization is the sum of allocated Hz divided by configured Hz across a site's sectors, on a fixed 0–100% scale. Network utilization is likewise bandwidth-weighted across all cells, including idle cells. The radial smoothing is a site-load visualization, not a spatial SINR prediction.

Charts show received-power and thermal-SNR CDFs, scheduled-link SINR CDF, allocated-bandwidth CDF, cell utilization CDF, actual throughput history, network utilization history, site-user distribution and association history. History samples simulation time and clears on resets/map changes. Site details show cell users, utilization and Mbps; selected terminals show interference, SINR, allocation, queue and cumulative delivery.

`GET /api/communications` exports layout plus the timestamped observation; Map 2 returns 404. All radio values originate in Go. Height slices apply to UE and base-station antennas.

## Validation and remaining fidelity

Analytic fixtures cover co-channel power sums, partial frequency overlap, disjoint carriers, idle emitters, out-of-association-range interference, fair allocation, carrier budgets, nonoverlapping intra-cell bands, overflow/retirement accounting, reset and read purity. World regression checks advance queues without snapshot reads and preserve transport conservation. Desktop checks exercise resource-heat switching and live radio data.

Remaining research fidelity includes validated 3GPP channels and tunnel materials, packet/NR slots, HARQ, control-channel power, uplink, protocol handover, backhaul, delay distributions and calibrated multi-seed reference experiments. Current SINR and throughput are operational within the explicit fluid assumptions above.

## Validation record — 2026-11-15 fluid downlink

`go test ./...` and `go vet ./...` passed after correcting the analytic partial-overlap fixture to account for the changed carrier frequency's propagation loss. All 10 desktop tests passed. The packaged Electron scenario passed resource-heat switching, live SINR/interference and data conservation/delivery assertions, interchange and signal inspection, metro transfer path inspection and passenger conservation, with no renderer errors. Its final sample contained 328 connected terminals, 642.71 Mbps delivered throughput and 0.72% network resource utilization; these are scenario observations, not benchmark guarantees. The resource heat and SINR chart were visually reviewed in `desktop/runtime/radio-fluid-packaged-radio.png`. The existing `desktop/dist/win-unpacked/Meridian Traffic.exe` was rebuilt in place.


## Traffic-only execution gate

Selecting Traffic posts `set_communications` with `communications_enabled:false` and waits for the backend acknowledgement before changing the view. All/Communications re-enable it. Requests are serialized; the newest view intent wins. Disabled ticks perform only an O(1) time-anchor update: they do not collect mobility poses, associate UEs, evaluate interference/SINR, allocate spectrum, create offered traffic, or change queues/counters. Disabled snapshots omit communications entirely; `/api/communications` returns `enabled:false` with a null observation and the static layout. Rendering is not the execution control.

The gate persists across transport resets. Resuming skips the disabled duration instead of backfilling traffic. Existing queue data/cumulative counters remain until normal retirement or world reset. `active_time_s` records evaluated radio intervals and defines average throughput; the world clock continues advancing. The frontend clears radio chart history while disabled to avoid drawing a continuous observation history through an unevaluated interval. Initial page loading recognizes a disabled backend; vehicle and passenger tasks are unaffected by view switching.
