// waybar-weather: a Waybar custom module showing the current location's temperature and conditions, as one JSON line per invocation.
//
// This is the Go rewrite of the original bash+python script: a single static binary with no interpreter and no dependencies outside the standard library. Behavior, output payload, CSS classes and cache layout are unchanged from the script version.
//
// Data sources (no API key required):
//   - Weather:     Open-Meteo             https://open-meteo.com  (CC BY 4.0)
//   - Geolocation: ipapi.co / ip-api.com  (only used for auto-detect)
//
// Configuration comes from flags, with environment variables (the same names the script version used) as fallback:
//
//	waybar-weather -lat 49.2827 -lon -123.1207 -label "Vancouver, BC"
//	LATITUDE=49.2827 LONGITUDE=-123.1207 waybar-weather
//
// Fixed coordinates are recommended over auto-detection if you use a VPN, where the detected location is the exit node's, not yours.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	errorMark   = "!!"
	httpTimeout = 8 * time.Second
	locationTTL = time.Hour
)

type config struct {
	Lat      float64
	Lon      float64
	Label    string
	Prefix   string
	Units    string // celsius | fahrenheit
	WindUnit string // kmh | ms | mph | kn
}

// envOr returns the environment variable's value, or def when unset. The variable names match the configuration block of the script version, so an existing waybar exec line keeps working.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func loadConfig() config {
	var cfg config
	flag.Float64Var(&cfg.Lat, "lat", 0, "latitude (0 with -lon 0 means auto-detect)")
	flag.Float64Var(&cfg.Lon, "lon", 0, "longitude")
	flag.StringVar(&cfg.Label, "label", envOr("LOCATION_NAME", ""), "tooltip location label")
	flag.StringVar(&cfg.Prefix, "prefix", envOr("PREFIX", ""), "text before the temperature")
	flag.StringVar(&cfg.Units, "units", envOr("UNITS", "celsius"), "celsius | fahrenheit")
	flag.StringVar(&cfg.WindUnit, "wind-unit", envOr("WIND_UNIT", "kmh"), "kmh | ms | mph | kn")
	flag.Parse()

	// Env fallback for coordinates only when the flags were not given.
	if cfg.Lat == 0 && cfg.Lon == 0 {
		fmt.Sscanf(envOr("LATITUDE", ""), "%g", &cfg.Lat)
		fmt.Sscanf(envOr("LONGITUDE", ""), "%g", &cfg.Lon)
	}
	return cfg
}

func cacheDir() string {
	cache := os.Getenv("XDG_CACHE_HOME")
	if cache == "" {
		home, _ := os.UserHomeDir()
		cache = filepath.Join(home, ".cache")
	}
	return filepath.Join(cache, "waybar-weather")
}

// wmoConditions maps WMO weather interpretation codes to short readable text
var wmoConditions = map[int]string{
	0: "Clear", 1: "Mainly clear", 2: "Partly cloudy", 3: "Overcast",
	45: "Fog", 48: "Rime fog",
	51: "Light drizzle", 53: "Drizzle", 55: "Heavy drizzle",
	56: "Freezing drizzle", 57: "Freezing drizzle",
	61: "Light rain", 63: "Rain", 65: "Heavy rain",
	66: "Freezing rain", 67: "Freezing rain",
	71: "Light snow", 73: "Snow", 75: "Heavy snow", 77: "Snow grains",
	80: "Light showers", 81: "Showers", 82: "Violent showers",
	85: "Snow showers", 86: "Heavy snow showers",
	95: "Thunderstorm", 96: "Thunderstorm, hail", 99: "Thunderstorm, hail",
}

// category maps a WMO code to the CSS class targeted in style.css.
func category(code int) string {
	switch {
	case code == 0:
		return "clear"
	case code == 1 || code == 2:
		return "partly-cloudy"
	case code == 3:
		return "overcast"
	case code == 45 || code == 48:
		return "fog"
	case (code >= 51 && code <= 57) || (code >= 61 && code <= 67) || (code >= 80 && code <= 82):
		return "rain"
	case (code >= 71 && code <= 77) || code == 85 || code == 86:
		return "snow"
	case code == 95 || code == 96 || code == 99:
		return "thunderstorm"
	}
	return "unknown"
}

func httpJSON(rawURL string, out interface{}) error {
	client := &http.Client{Timeout: httpTimeout}
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "waybar-weather/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d from %s", resp.StatusCode, resp.Request.URL.Host)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(body, out)
}

type location struct {
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
	Label string  `json:"label"`
	TS    int64   `json:"ts"`
}

// resolveLocation: manual coordinates always win; then a cached detection under an hour old; then IP geolocation, the HTTPS provider first.
func resolveLocation(cfg config) (location, error) {
	if cfg.Lat != 0 || cfg.Lon != 0 {
		return location{Lat: cfg.Lat, Lon: cfg.Lon, Label: cfg.Label}, nil
	}

	locCache := filepath.Join(cacheDir(), "location.json")
	if b, err := os.ReadFile(locCache); err == nil {
		var c location
		if json.Unmarshal(b, &c) == nil && time.Since(time.Unix(c.TS, 0)) < locationTTL {
			return c, nil
		}
	}

	var loc location
	var g struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		City      string  `json:"city"`
		Region    string  `json:"region"`
		Country   string  `json:"country_name"`
	}
	if err := httpJSON("https://ipapi.co/json/", &g); err == nil && (g.Latitude != 0 || g.Longitude != 0) {
		loc = location{Lat: g.Latitude, Lon: g.Longitude, Label: joinNonEmpty(g.City, g.Region, g.Country)}
	} else {
		var f struct {
			Status  string  `json:"status"`
			Message string  `json:"message"`
			Lat     float64 `json:"lat"`
			Lon     float64 `json:"lon"`
			City    string  `json:"city"`
			Region  string  `json:"regionName"`
			Country string  `json:"country"`
		}
		if err := httpJSON("http://ip-api.com/json/?fields=status,message,lat,lon,city,regionName,country", &f); err != nil {
			return loc, err
		}
		if f.Status != "success" {
			return loc, fmt.Errorf("IP geolocation failed: %s", f.Message)
		}
		loc = location{Lat: f.Lat, Lon: f.Lon, Label: joinNonEmpty(f.City, f.Region, f.Country)}
	}

	loc.TS = time.Now().Unix()
	if b, err := json.Marshal(loc); err == nil {
		os.MkdirAll(cacheDir(), 0o755)
		os.WriteFile(locCache, b, 0o644)
	}
	return loc, nil
}

func joinNonEmpty(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, ", ")
}

type payload struct {
	Text    string   `json:"text"`
	Class   []string `json:"class"`
	Tooltip string   `json:"tooltip"`
}

func emit(p payload) {
	b, _ := json.Marshal(p)
	fmt.Println(string(b))
}

// fallback prefers the last good reading so a brief network blip does not flash an error in the bar.
func fallback(cfg config, message string) {
	if b, err := os.ReadFile(filepath.Join(cacheDir(), "weather.json")); err == nil {
		var cached payload
		if json.Unmarshal(b, &cached) == nil && cached.Text != "" {
			cached.Tooltip += "\n(showing last reading — " + message + ")"
			emit(cached)
			return
		}
	}
	text := errorMark
	if cfg.Prefix != "" {
		text = cfg.Prefix + " " + errorMark
	}
	emit(payload{Text: text, Class: []string{"error"}, Tooltip: "Weather unavailable:\n" + message})
}

func main() {
	cfg := loadConfig()

	loc, err := resolveLocation(cfg)
	if err != nil {
		fallback(cfg, err.Error())
		return
	}

	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%g", loc.Lat))
	params.Set("longitude", fmt.Sprintf("%g", loc.Lon))
	params.Set("current", "temperature_2m,relative_humidity_2m,apparent_temperature,is_day,weather_code,wind_speed_10m")
	params.Set("temperature_unit", cfg.Units)
	params.Set("wind_speed_unit", cfg.WindUnit)
	params.Set("timezone", "auto")

	var data struct {
		Error   bool   `json:"error"`
		Reason  string `json:"reason"`
		Current struct {
			Temperature float64 `json:"temperature_2m"`
			Humidity    float64 `json:"relative_humidity_2m"`
			Feels       float64 `json:"apparent_temperature"`
			IsDay       int     `json:"is_day"`
			Code        int     `json:"weather_code"`
			Wind        float64 `json:"wind_speed_10m"`
		} `json:"current"`
		Units struct {
			Temperature string `json:"temperature_2m"`
			Wind        string `json:"wind_speed_10m"`
		} `json:"current_units"`
	}
	if err := httpJSON("https://api.open-meteo.com/v1/forecast?"+params.Encode(), &data); err != nil {
		fallback(cfg, err.Error())
		return
	}
	if data.Error {
		msg := data.Reason
		if msg == "" {
			msg = "Open-Meteo returned an error"
		}
		fallback(cfg, msg)
		return
	}

	cur := data.Current
	cond, ok := wmoConditions[cur.Code]
	if !ok {
		cond = fmt.Sprintf("Code %d", cur.Code)
	}

	tUnit := data.Units.Temperature
	if tUnit == "" {
		tUnit = "°"
	}
	tempStr := fmt.Sprintf("%.0f%s", cur.Temperature, tUnit)

	text := tempStr + " " + cond
	if cfg.Prefix != "" {
		text = cfg.Prefix + " " + text
	}

	locLine := loc.Label
	if locLine == "" {
		locLine = fmt.Sprintf("%.3f, %.3f", loc.Lat, loc.Lon)
	}
	tooltip := strings.Join([]string{
		locLine,
		"Weather: " + cond,
		fmt.Sprintf("Temperature: %s (feels %.0f%s)", tempStr, cur.Feels, tUnit),
		fmt.Sprintf("Humidity: %.0f%%", cur.Humidity),
		strings.TrimSpace(fmt.Sprintf("Wind: %.0f %s", cur.Wind, data.Units.Wind)),
		"Updated: " + time.Now().Format("15:04"),
	}, "\n")

	dayClass := "day"
	if cur.IsDay != 1 {
		dayClass = "night"
	}
	p := payload{Text: text, Class: []string{category(cur.Code), dayClass}, Tooltip: tooltip}

	// Cache this reading so a later failure can reuse it.
	if b, err := json.Marshal(p); err == nil {
		os.MkdirAll(cacheDir(), 0o755)
		os.WriteFile(filepath.Join(cacheDir(), "weather.json"), b, 0o644)
	}

	emit(p)
}
