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
- Bash
- python3 (standard library only; no pip packages)
- Network access
- No API key


## Output
When working:

VPN-style bar text: `12°C Light rain` <br />
<!-- Add a screenshot here, e.g. -->
<!-- <img width="220" alt="weather working" src="https://github.com/user-attachments/assets/REPLACE-ME"> -->

When the network or API is briefly unavailable, the last successful reading is shown with a note appended to the tooltip, so the bar does not flash an error.

When no previous reading exists and the API cannot be reached:

`!!` <br />
<!-- <img width="60" alt="weather error" src="https://github.com/user-attachments/assets/REPLACE-ME"> -->

Hovering over the weather section displays detailed connection information:

```text
Vancouver, BC
Weather: Light rain
Temperature: 12°C (feels 11°C)
Humidity: 71%
Wind: 15 km/h
Updated: 09:00
```


## Configuration
All options live in a single block at the top of `scripts/weather-status.sh`.

### Location
By default the module detects your location from your public IP. For a stable, accurate reading, set your coordinates directly (right-click a spot in Google Maps or OpenStreetMap to copy them):

```bash
LATITUDE="49.2827"
LONGITUDE="-123.1207"
LOCATION_NAME="Vancouver, BC"   # optional tooltip label
```

> Note: If you use a VPN, automatic detection reports the VPN server's location while the tunnel is up. Setting fixed coordinates avoids this.

### Units and label
```bash
PREFIX=""           # optional text before the temperature, e.g. "WTR:"
UNITS="celsius"     # celsius | fahrenheit
WIND_UNIT="kmh"     # kmh | ms | mph | kn
```


## Directory Structure
```text
~/.config/waybar/
├── config.jsonc
├── style.css
└── scripts/
    └── weather-status.sh
```


## Setup
1. Copy `weather-status.sh` into:
   ```text
   ~/.config/waybar/scripts/
   ```

2. Make the script executable:
   ```bash
   chmod +x ~/.config/waybar/scripts/weather-status.sh
   ```

3. Add the following to your Waybar `config.jsonc`:
   ```jsonc
   "custom/weather": {
     "exec": "~/.config/waybar/scripts/weather-status.sh",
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

