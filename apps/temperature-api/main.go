package main

import (
	"encoding/json"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// roomBySensorID maps a sensor ID to the room it is installed in.
// The monolith asks for a reading by sensor ID, so the room has to be derived from it.
var roomBySensorID = map[string]string{
	"1": "Living Room",
	"2": "Bedroom",
	"3": "Kitchen",
}

// sensorByRoom is the reverse of roomBySensorID.
var sensorByRoom = reverse(roomBySensorID)

// Range of the simulated temperature, °C
const (
	minTemperature = 18.0
	maxTemperature = 27.0
)

// previous keeps the last value returned for each sensor,
// so two consecutive readings for one sensor never coincide.
var previous struct {
	sync.Mutex
	bySensor map[string]float64
}

// Reading is the response of the temperature API.
// The field names match TemperatureResponse in the monolith.
type Reading struct {
	SensorID    string    `json:"sensor_id"`
	Location    string    `json:"location"`
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
	Status      string    `json:"status"`
	SensorType  string    `json:"sensor_type"`
	Description string    `json:"description"`
}

func main() {
	previous.bySensor = make(map[string]float64)
	addr := getEnv("PORT", ":8081")

	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// GET /temperature?location=Living Room&sensor_id=1
	mux.HandleFunc("GET /temperature", func(w http.ResponseWriter, r *http.Request) {
		sensorID := r.URL.Query().Get("sensor_id")
		if sensorID == "" {
			sensorID = r.URL.Query().Get("sensorId")
		}
		writeReading(w, r.URL.Query().Get("location"), sensorID)
	})

	// GET /temperature/{sensorID} — this form is used by the monolith for its sensor list
	mux.HandleFunc("GET /temperature/{id}", func(w http.ResponseWriter, r *http.Request) {
		writeReading(w, "", r.PathValue("id"))
	})

	log.Printf("Temperature API listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

// writeReading resolves the room and the sensor, then answers with a random reading
func writeReading(w http.ResponseWriter, location, sensorID string) {
	location, sensorID = resolve(location, sensorID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Reading{
		SensorID:    sensorID,
		Location:    location,
		Value:       nextTemperature(sensorID),
		Unit:        "°C",
		Timestamp:   time.Now().UTC(),
		Status:      "active",
		SensorType:  "temperature",
		Description: "Simulated temperature sensor in " + location,
	})
}

// resolve follows the rules of the task: if the location is missing,
// it is taken from the sensor ID; if the sensor ID is missing, from the location.
func resolve(location, sensorID string) (string, string) {
	if location == "" {
		location = roomBySensorID[sensorID]
		if location == "" {
			location = "Unknown"
		}
	}

	if sensorID == "" {
		sensorID = sensorByRoom[location]
		if sensorID == "" {
			sensorID = "0"
		}
	}

	return location, sensorID
}

// nextTemperature returns a random value with one decimal place
// that differs from the previous reading of the same sensor
func nextTemperature(sensorID string) float64 {
	previous.Lock()
	defer previous.Unlock()

	for {
		value := math.Round((minTemperature+rand.Float64()*(maxTemperature-minTemperature))*10) / 10
		if value != previous.bySensor[sensorID] {
			previous.bySensor[sensorID] = value
			return value
		}
	}
}

// reverse swaps keys and values of the map
func reverse(m map[string]string) map[string]string {
	r := make(map[string]string, len(m))
	for k, v := range m {
		r[v] = k
	}
	return r
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return strings.TrimSpace(value)
}
