package app

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"
	algorithmapi "traffic/api/algorithms"
	dispatchapi "traffic/api/dispatch"
	roadapi "traffic/api/road"

	"traffic/api/server"
	sim "traffic/core/simulation"
)

func Run() error {
	config := flag.String("config", "", "City JSON file")
	presetDir := flag.String("preset-dir", "public/example", "Additional city presets (empty disables discovery)")
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	desktop := flag.Bool("desktop", false, "Private desktop service; exit when parent stdin closes")
	policyDir := flag.String("dispatch-dir", "experiments/taxi/dispatch", "Local experimental policy manifest directory")
	roadPolicy := flag.String("road-policy", "baseline", "Registered road policy profile")
	roadParameters := flag.String("road-parameters", "{}", "Numeric policy parameters as JSON")
	algorithmDir := flag.String("algorithm-dir", "experiments", "Route and signal worker manifests")
	frontendDir := flag.String("frontend-dir", "", "External frontend directory (default: frontend beside executable)")
	flag.Parse()
	if err := algorithmapi.LoadDirectory(*algorithmDir); err != nil {
		return err
	}
	var policyParameters map[string]float64
	if err := json.Unmarshal([]byte(*roadParameters), &policyParameters); err != nil {
		return err
	}
	if err := dispatchapi.LoadDirectory(*policyDir); err != nil {
		return err
	}
	token := os.Getenv("TRAFFIC_DESKTOP_TOKEN")
	if *desktop {
		if len(token) < 32 {
			return fmt.Errorf("desktop session token is missing")
		}
		*addr = "127.0.0.1:0"
	}
	if *config == "" {
		selected, err := DefaultCityPath(*presetDir)
		if err != nil {
			return err
		}
		*config = selected
	}
	loader := NewFacilityLoader()
	graph, err := loader.Load(*config)
	if err != nil {
		return err
	}
	selectedID := "current"
	presets := []server.Preset{}
	if *presetDir != "" {
		entries, err := roadapi.LoadPresetDirectoryUsing(*presetDir, loader.Config)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		ids := map[string]bool{}
		matched := false
		for _, entry := range entries {
			if ids[entry.ID] {
				return fmt.Errorf("duplicate preset ID %s", entry.ID)
			}
			ids[entry.ID] = true
			g, err := loader.Load(entry.Path)
			if err != nil {
				return err
			}
			a, _ := filepath.Abs(entry.Path)
			b, _ := filepath.Abs(*config)
			if a == b {
				selectedID = entry.ID
				matched = true
			}
			presets = append(presets, server.Preset{ID: entry.ID, Graph: g})
		}
		if !matched {
			if ids[selectedID] {
				return fmt.Errorf("preset ID conflict %s", selectedID)
			}
			presets = append(presets, server.Preset{ID: selectedID, Graph: graph})
		}
	} else {
		presets = append(presets, server.Preset{ID: selectedID, Graph: graph})
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if *desktop {
		go func() { _, _ = io.Copy(io.Discard, os.Stdin); cancel() }()
	}
	simulation, err := sim.NewWithPolicy(graph, *roadPolicy, policyParameters, loader.Facilities())
	if err != nil {
		return err
	}
	defer simulation.Close()
	api := server.NewWithPresets(simulation, slog.Default(), selectedID, presets, *frontendDir)
	defer api.Close()
	handler := api.Handler()
	if *desktop {
		handler = privateHandler(handler, token)
	}
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	httpServer := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	go simulation.Run(ctx)
	errors := make(chan error, 1)
	go func() { errors <- httpServer.Serve(listener) }()
	if *desktop {
		if err := json.NewEncoder(os.Stdout).Encode(map[string]string{"url": "http://" + listener.Addr().String()}); err != nil {
			return err
		}
	} else {
		slog.Info("Traffic ready", "url", "http://"+listener.Addr().String())
	}
	select {
	case <-ctx.Done():
		api.Close()
		shutdown, stop := context.WithTimeout(context.Background(), 3*time.Second)
		defer stop()
		return httpServer.Shutdown(shutdown)
	case err := <-errors:
		return err
	}
}

func privateHandler(next http.Handler, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Traffic-Token")), []byte(token)) != 1 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}
