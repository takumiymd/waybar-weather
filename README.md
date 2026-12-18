# Waybar Weather Module

A lightweight Waybar custom module that displays the current location's temperature and weather. It uses the free [Open-Meteo](https://open-meteo.com) API and requires no API key, no account, and no special fonts or icons.

## Features
- Shows the current temperature and condition directly in Waybar
- Detailed tooltip: location, feels-like temperature, humidity, and wind
- Automatic location detection, or fixed coordinates of your choice
- Celsius/Fahrenheit and multiple wind-speed units
- Graceful fallback: shows the last reading on a brief network hiccup instead of an error
- No API key and no special fonts or icons required


## Requirements
- Waybar
- Go 1.24+ (build only — the result is a single static binary; no interpreter, no runtime dependencies)
- Network access
- No API key


## Output
When working (e.g. `12°C Light rain`):

![weather working](assets/on-waybar.png)

When the network or API is briefly unavailable, the last successful reading is shown with a note appended to the tooltip, so the bar does not flash an error.

When no previous reading exists and the API cannot be reached (`!!`):

![weather error](assets/on-waybar-error.png)

Hovering over the weather module displays detailed weather information:

```text
Vancouver, BC
Weather: Light rain
Temperature: 12°C (feels 11°C)
Humidity: 71%
Wind: 15 km/h
Updated: 09:00
```


## Configuration
All options are flags; the environment variables the script version used
(`LATITUDE`, `LONGITUDE`, `LOCATION_NAME`, `PREFIX`, `UNITS`, `WIND_UNIT`)
still work as fallbacks, so an existing exec line keeps working.

### Location
By default the module detects your location from your public IP. For a stable, accurate reading, set your coordinates directly (right-click a spot in Google Maps or OpenStreetMap to copy them):

```text
-lat 49.2827 -lon -123.1207 -label "Vancouver, BC"
```

> Note: If you use a VPN, automatic detection reports the VPN server's location while the tunnel is up. Setting fixed coordinates avoids this.

### Units and label
```text
-prefix "WTR:"        # optional text before the temperature
-units celsius        # celsius | fahrenheit
-wind-unit kmh        # kmh | ms | mph | kn
```


## Setup
1. Build and install the binary:
   ```bash
   go build -o waybar-weather .
   install -Dm755 waybar-weather ~/.local/bin/waybar-weather
   ```

2. Add the following to your Waybar `config.jsonc`:
   ```jsonc
   "custom/weather": {
     "exec": "waybar-weather -lat 49.2827 -lon -123.1207 -label 'Vancouver, BC'",
     "interval": 900,
     "return-type": "json",
     "format": "{}",
     "tooltip": true
   }
   ```
   Then place `"custom/weather"` in your `modules-left`, `modules-center`, or `modules-right` list.

> The `interval` is in seconds. 900 (15 minutes) is recommended — weather changes slowly and the free API has a generous but finite daily limit.


## Styling (optional)
The module sets two CSS classes you can target in `style.css`: a condition
(`clear`, `partly-cloudy`, `overcast`, `fog`, `rain`, `snow`, `thunderstorm`)
and `day` or `night`.

```css
#custom-weather.rain         { color: #7aa2f7; }
#custom-weather.snow         { color: #a9b1d6; }
#custom-weather.thunderstorm { color: #bb9af7; }
#custom-weather.clear.day    { color: #e0af68; }
#custom-weather.clear.night  { color: #9aa5ce; }
#custom-weather.error        { color: #f7768e; }
```


## Data Source
Weather data by [Open-Meteo](https://open-meteo.com), used under the
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) license.


## License
MIT

