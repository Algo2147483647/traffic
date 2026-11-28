package taxi

import "traffic/core/config"
import model "traffic/core/infrastructure/road"

type Config = config.TaxiConfig
type Stop struct {
	ID       string     `json:"id"`
	WayID    string     `json:"way_id"`
	Along    float64    `json:"along"`
	Position model.Vec3 `json:"position"`
}
type Order struct {
	JourneyID   int     `json:"journey_id,omitempty"`
	ID          int     `json:"id"`
	Pickup      string  `json:"pickup"`
	Destination string  `json:"destination"`
	State       string  `json:"state"`
	VehicleID   int     `json:"vehicle_id"`
	Created     float64 `json:"created_s"`
	Assigned    float64 `json:"assigned_s"`
	Picked      float64 `json:"picked_s"`
	Completed   float64 `json:"completed_s"`
	ETA         float64 `json:"pickup_eta_s"`
}

// Accepting an assignment makes the vehicle unavailable until completion/cancellation.
func CanAssign(vehicleState, orderState string) bool {
	return vehicleState == "Idle" && orderState == "Waiting"
}
func Eligible(state string, retiring, turning, changing bool) bool {
	return state == "Idle" && !retiring && !turning && !changing
}
