package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"time"
	gateway "traffic/api/algorithms/interchange"
	protocol "traffic/api/protocol"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/infrastructure/road/network"
	"traffic/core/utils/maths"
	native "traffic/experiments/interchange"
	spatial "traffic/experiments/road"
)

type segment struct {
	Kind     string
	Points   []maths.Vec3
	Controls []maths.Vec3
	Weights  []float64
}
type way struct {
	ID, From, To string
	Lanes        int
	Segments     []segment
}
type facility struct {
	Result     contract.Result
	Input      contract.Input
	ID         string
	Source     road.InterchangeConfig
	Parameters road.InterchangeConfig
	Ways       []way
}

func main() {
	serve := flag.Bool("serve", false, "Serve interactive port editor on 127.0.0.1:8767")
	flag.Parse()
	source, err := roadapi.LoadConfig("public/example/Map3/road.json")
	if err != nil {
		panic(err)
	}
	inputs := map[string]contract.Input{}
	outputs := map[string]contract.Result{}
	generator := spatial.NewDesignWith(func(ctx context.Context, in contract.Input) (contract.Result, error) {
		// Capture the actual boundary contract before the solver consumes it.
		inputs[in.ID] = in
		out, err := native.New()(ctx, in)
		if err == nil {
			outputs[in.ID] = out
		}
		return out, err
	})
	city, err := network.Generate(context.Background(), generator, network.Request{City: source, Plan: network.Plan{Schema: network.Schema}})
	if err != nil {
		panic(err)
	}
	ids := []string{}
	for id := range city.Interchanges {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	all := []facility{}
	for _, id := range ids {
		out := outputs[id]
		f := facility{Result: out, Input: inputs[id], ID: id, Source: source.Interchanges[id], Parameters: out.Interchange.InterchangeConfig, Ways: sampleWays(out.Ways)}
		all = append(all, f)
	}
	data, err := json.Marshal(all)
	if err != nil {
		panic(err)
	}
	atlasDir := filepath.Join("experiments", "interchange", "atlas")
	target := filepath.Join(atlasDir, "data.js")
	schema, err := json.Marshal(contractSchema())
	if err != nil {
		panic(err)
	}
	script := append([]byte("const ATLAS_SCHEMA="), schema...)
	script = append(script, ";\nconst FACILITIES="...)
	script = append(script, data...)
	if err = os.WriteFile(target, append(script, ";\n"...), 0644); err != nil {
		panic(err)
	}
	fmt.Printf("Exported %d facilities to %s\n", len(all), target)
	if *serve {
		mux := http.NewServeMux()
		generate := func(w http.ResponseWriter, r *http.Request) {
			var in contract.Input
			if err := protocol.Decode(http.MaxBytesReader(w, r.Body, 32<<20), &in); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if err := gateway.NormalizeDesign(&in); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			in.Assess = func(out contract.Result) error {
				return roadcompile.AssessFacility(out.Nodes, out.Ways, in.Constraints, spatial.NewRegion(), 22)
			}
			ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
			defer cancel()
			out, err := contract.Generate(ctx, gateway.Guard(native.New()), in)
			if err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Path == "/preview" {
				json.NewEncoder(w).Encode(facility{ID: in.ID, Input: in, Result: out, Parameters: out.Interchange.InterchangeConfig, Ways: sampleWays(out.Ways)})
				return
			}
			json.NewEncoder(w).Encode(out)
		}
		mux.HandleFunc("POST /generate", generate)
		mux.HandleFunc("POST /preview", generate)
		mux.Handle("/", http.FileServer(http.Dir(atlasDir)))
		fmt.Println("Port editor: http://127.0.0.1:8767/")
		panic(http.ListenAndServe("127.0.0.1:8767", mux))
	}

}

func sampleWays(ways []road.WayConfig) []way {
	items := []way{}
	for _, w := range ways {
		item := way{ID: w.ID, From: w.From, To: w.To, Lanes: w.Lanes}
		for _, c := range w.Alignment {
			segment := segment{Kind: "bezier", Controls: c.Controls, Weights: c.Weights}
			if len(c.Weights) > 0 {
				segment.Kind = "arc"
			} else if len(c.Controls) == 2 {
				segment.Kind = "line"
			}
			for i := 0; i <= 100; i++ {
				p, _, _ := c.Eval(float64(i) / 100)
				segment.Points = append(segment.Points, p)
			}
			item.Segments = append(item.Segments, segment)
		}
		items = append(items, item)
	}
	return items
}
