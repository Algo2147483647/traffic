// interchange exposes the native closure as a one-shot JSON worker for tooling.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	interchangeapi "traffic/api/algorithms/interchange"
	protocol "traffic/api/protocol"
	roadapi "traffic/api/road"
	road "traffic/core/infrastructure/road"
	roadcompile "traffic/core/infrastructure/road/compile"
	contract "traffic/core/infrastructure/road/interchange"
	native "traffic/experiments/interchange"
	spatial "traffic/experiments/road"
)

func run() error {
	spatialCity := flag.Bool("spatial-city", false, "Compile ordinary roads and emit spatial city JSON")
	connections := flag.Bool("connections", false, "Assemble lane continuity for a city")
	flag.Parse()
	reader := io.LimitReader(os.Stdin, 32<<20)
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	var result any
	if *spatialCity {
		var document roadapi.CityDocument
		if err := decoder.Decode(&document); err != nil {
			return err
		}
		out, err := spatial.New()(context.Background(), road.CityConfig(document))
		if err != nil {
			return err
		}
		result = roadapi.CityDocument(out)
	} else if *connections {
		var document roadapi.CityDocument
		if err := decoder.Decode(&document); err != nil {
			return err
		}
		nodes, err := native.NewConnections()(context.Background(), road.CityConfig(document))
		if err != nil {
			return err
		}
		result = nodes
	} else {
		var in contract.Input
		if err := protocol.Decode(reader, &in); err != nil {
			return err
		}
		if err := interchangeapi.NormalizeDesign(&in); err != nil {
			return err
		}
		in.Assess = func(result contract.Result) error {
			return roadcompile.AssessFacility(result.Nodes, result.Ways, in.Constraints, spatial.NewRegion(), 22)
		}
		out, err := contract.Generate(context.Background(), interchangeapi.Guard(native.New()), in)
		if err != nil {
			return err
		}
		result = out
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
