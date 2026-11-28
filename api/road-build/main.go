package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"traffic/api/app"
	roadapi "traffic/api/road"
)

func run() error {
	config := flag.String("config", "", "city configuration (required)")
	output := flag.String("output", "", "destination JSON (required)")
	check := flag.Bool("check", false, "validate without writing")
	flag.Parse()
	if *config == "" || (!*check && *output == "") {
		return fmt.Errorf("config and output are required")
	}
	c, err := app.LoadCityConfig(*config)
	if err != nil {
		return err
	}
	g, err := roadapi.BuildGraph(c)
	if err != nil {
		return err
	}
	if *check {
		fmt.Printf("validated %d roads; spatial audit %+v\n", len(g.Ways), g.SpatialAudit)
		return nil
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(*output), ".road-build-*.json")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(append(data, '\n')); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(name, *output); err != nil {
		return err
	}
	fmt.Printf("compiled %d roads, %d facilities\n", len(g.Ways), len(c.Interchanges))
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
