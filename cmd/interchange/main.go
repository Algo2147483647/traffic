// interchange exposes the native closure as a one-shot JSON worker for tooling.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	native "traffic/experiments/interchange"
	road "traffic/internal/infrastructure/road"
	contract "traffic/internal/infrastructure/road/interchange"
)

func run() error {
	connections := flag.Bool("connections", false, "Assemble lane continuity for a city")
	flag.Parse()
	decoder := json.NewDecoder(io.LimitReader(os.Stdin, 32<<20))
	var result any
	if *connections {
		var city road.CityConfig
		if err := decoder.Decode(&city); err != nil {
			return err
		}
		nodes, err := native.NewConnections()(context.Background(), city)
		if err != nil {
			return err
		}
		result = nodes
	} else {
		var in contract.Input
		if err := decoder.Decode(&in); err != nil {
			return err
		}
		out, err := contract.Generate(context.Background(), native.New(), in)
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
