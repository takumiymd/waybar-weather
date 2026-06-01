#!/usr/bin/env bash
# ------------------------------------------------------------
# Weather Waybar Status Script
#
# Outputs the current location's temperature and weather in JSON
# format for consumption by Waybar's custom module.
#
# Display format:
#   <temp> <condition>          e.g. "12°C Light rain"
#   (an optional PREFIX can be prepended, e.g. "WTR: 12°C Light rain")
#
# Data sources (no API key required):
#   - Weather:     Open-Meteo      https://open-meteo.com  (CC BY 4.0)
#   - Geolocation: ipapi.co / ip-api.com  (only used for auto-detect)
#
# Requirements:
#   - python3   (uses only the standard library; no pip packages)
#   - network access
#
# Author: Takumi Yamada
# Repository: https://github.com/takumiymd/waybar-weather
# ------------------------------------------------------------

set -euo pipefail

# ===================== USER CONFIGURATION =====================
# Recommended: set your real coordinates below. This is the most
# reliable option and skips the IP-geolocation lookup entirely.
# It also matters if you use a VPN: with auto-detect, the reported
# location would be your VPN server's exit node, not your own.
#
# Find your coordinates by right-clicking a spot in Google Maps /
# OpenStreetMap, or at https://www.latlong.net.
# Leave BOTH empty to auto-detect from your public IP.
LATITUDE=""
LONGITUDE=""
LOCATION_NAME=""          # optional tooltip label, e.g. "Vancouver, BC"

PREFIX=""                 # optional text before the temperature, e.g. "WTR:"
UNITS="celsius"           # celsius | fahrenheit
WIND_UNIT="kmh"           # kmh | ms | mph | kn
# =============================================================

ERROR_MARK="!!"
TIMEOUT="8"               # seconds allowed per network request
LOCATION_TTL="3600"       # seconds an auto-detected location is reused
CACHE_DIR="${XDG_CACHE_HOME:-$HOME/.cache}/waybar-weather"

export PREFIX ERROR_MARK UNITS WIND_UNIT LATITUDE LONGITUDE LOCATION_NAME \
       TIMEOUT LOCATION_TTL CACHE_DIR

# ------------------------------------------------------------
# Without python3 we cannot parse JSON. Return a safe state
# instead of failing so Waybar keeps rendering.
# ------------------------------------------------------------
if ! command -v python3 >/dev/null 2>&1; then
  printf '{"text":"%s","class":"error","tooltip":"python3 not found in PATH."}\n' \
    "${PREFIX:+$PREFIX }$ERROR_MARK"
  exit 0
fi

# ------------------------------------------------------------
# Run the worker. stdout is captured so that a hard crash cannot
# emit a partial line; on any failure we print a minimal valid
# payload, guaranteeing Waybar always receives well-formed JSON.
# ------------------------------------------------------------
if output="$(python3 - <<'PY'
import json, os, sys, time
import urllib.request, urllib.parse, urllib.error

PREFIX     = os.environ.get("PREFIX", "")
ERROR_MARK = os.environ.get("ERROR_MARK", "!!")
UNITS      = os.environ.get("UNITS", "celsius")
WIND_UNIT  = os.environ.get("WIND_UNIT", "kmh")
LAT        = os.environ.get("LATITUDE", "").strip()
LON        = os.environ.get("LONGITUDE", "").strip()
LABEL      = os.environ.get("LOCATION_NAME", "").strip()
CACHE_DIR  = os.environ.get("CACHE_DIR", os.path.expanduser("~/.cache/waybar-weather"))
TIMEOUT    = float(os.environ.get("TIMEOUT", "8"))
LOC_TTL    = float(os.environ.get("LOCATION_TTL", "3600"))

LOC_CACHE = os.path.join(CACHE_DIR, "location.json")
WX_CACHE  = os.path.join(CACHE_DIR, "weather.json")

# WMO weather interpretation codes -> short, human-readable text.
WMO = {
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

def category(code):
    """Map a WMO code to a CSS class for styling in style.css."""
    if code == 0:
        return "clear"
    if code in (1, 2):
        return "partly-cloudy"
    if code == 3:
        return "overcast"
    if code in (45, 48):
        return "fog"
    if code in (51, 53, 55, 56, 57, 61, 63, 65, 66, 67, 80, 81, 82):
        return "rain"
    if code in (71, 73, 75, 77, 85, 86):
        return "snow"
    if code in (95, 96, 99):
        return "thunderstorm"
    return "unknown"

def http_json(url):
    req = urllib.request.Request(url, headers={"User-Agent": "waybar-weather/1.0"})
    with urllib.request.urlopen(req, timeout=TIMEOUT) as resp:
        return json.loads(resp.read().decode("utf-8"))

def emit(payload):
    # ensure_ascii=False keeps the degree sign and non-ASCII city
    # names (e.g. "São Paulo") readable rather than \u-escaped.
    sys.stdout.write(json.dumps(payload, ensure_ascii=False) + "\n")

def fallback(message):
    # Prefer the last good reading so a brief network blip does not
    # flash an error in the bar.
    try:
        with open(WX_CACHE, encoding="utf-8") as fh:
            cached = json.load(fh)
        cached["tooltip"] = cached.get("tooltip", "") + "\n(showing last reading — " + message + ")"
        emit(cached)
        return
    except Exception:
        pass
    text = (PREFIX + " " if PREFIX else "") + ERROR_MARK
    emit({"text": text, "class": "error", "tooltip": "Weather unavailable:\n" + message})

def resolve_location():
    # 1) Manual coordinates always win.
    if LAT and LON:
        return float(LAT), float(LON), (LABEL or None)
    # 2) Reuse a recently cached location to avoid hammering the geo service.
    try:
        with open(LOC_CACHE, encoding="utf-8") as fh:
            c = json.load(fh)
        if time.time() - c.get("ts", 0) < LOC_TTL:
            return c["lat"], c["lon"], c.get("label")
    except Exception:
        pass
    # 3) Detect from the public IP. Try the HTTPS provider first,
    #    then fall back to the HTTP one.
    try:
        g = http_json("https://ipapi.co/json/")
        lat, lon = g["latitude"], g["longitude"]
        parts = [g.get("city"), g.get("region"), g.get("country_name")]
    except Exception:
        g = http_json("http://ip-api.com/json/?fields=status,message,lat,lon,city,regionName,country")
        if g.get("status") != "success":
            raise RuntimeError(g.get("message", "IP geolocation failed"))
        lat, lon = g["lat"], g["lon"]
        parts = [g.get("city"), g.get("regionName"), g.get("country")]
    label = ", ".join([p for p in parts if p]) or None
    try:
        os.makedirs(CACHE_DIR, exist_ok=True)
        with open(LOC_CACHE, "w", encoding="utf-8") as fh:
            json.dump({"lat": lat, "lon": lon, "label": label, "ts": time.time()}, fh)
    except Exception:
        pass
    return lat, lon, label

def main():
    lat, lon, label = resolve_location()

    params = {
        "latitude": lat,
        "longitude": lon,
        "current": "temperature_2m,relative_humidity_2m,apparent_temperature,is_day,weather_code,wind_speed_10m",
        "temperature_unit": UNITS,
        "wind_speed_unit": WIND_UNIT,
        "timezone": "auto",
    }
    data = http_json("https://api.open-meteo.com/v1/forecast?" + urllib.parse.urlencode(params))
    cur = data.get("current", {})
    units = data.get("current_units", {})

    code  = int(cur.get("weather_code", -1))
    cond  = WMO.get(code, "Code %d" % code)
    isday = int(cur.get("is_day", 1)) == 1
    temp  = cur.get("temperature_2m")
    feels = cur.get("apparent_temperature")
    hum   = cur.get("relative_humidity_2m")
    wind  = cur.get("wind_speed_10m")

    t_unit = units.get("temperature_2m", "°")
    w_unit = units.get("wind_speed_10m", "")

    temp_str = "%d%s" % (round(temp), t_unit)
    text = ((PREFIX + " ") if PREFIX else "") + temp_str + " " + cond

    loc_line = label if label else "%.3f, %.3f" % (lat, lon)
    tooltip = "\n".join([
        loc_line,
        "Weather: " + cond,
        "Temperature: %s (feels %d%s)" % (temp_str, round(feels), t_unit),
        "Humidity: %s%%" % hum,
        ("Wind: %d %s" % (round(wind), w_unit)).strip(),
        "Updated: " + time.strftime("%H:%M"),
    ])

    payload = {
        "text": text,
        "class": [category(code), "day" if isday else "night"],
        "tooltip": tooltip,
    }

    # Cache this reading so fallback() can reuse it on a later failure.
    try:
        os.makedirs(CACHE_DIR, exist_ok=True)
        with open(WX_CACHE, "w", encoding="utf-8") as fh:
            json.dump(payload, fh, ensure_ascii=False)
    except Exception:
        pass

    emit(payload)

try:
    main()
except Exception as exc:
    fallback(str(exc))
PY
)" && [ -n "$output" ]; then
  printf '%s\n' "$output"
else
  printf '{"text":"%s","class":"error","tooltip":"weather module failed to run"}\n' \
    "${PREFIX:+$PREFIX }$ERROR_MARK"
fi

