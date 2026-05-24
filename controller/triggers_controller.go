package controller

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

// ============================================================
//  Multi-Trigger Live Monitor — fuses 10+ asthma trigger signals
// ============================================================

// OpenWeather response (optional, falls back to seasonal mock if no key)
type owmResp struct {
	Main struct {
		Temp     float64 `json:"temp"`
		Pressure float64 `json:"pressure"`
		Humidity float64 `json:"humidity"`
	} `json:"main"`
	Weather []struct {
		Main        string `json:"main"`
		Description string `json:"description"`
	} `json:"weather"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
	Visibility int `json:"visibility"`
	Rain       struct {
		OneHour float64 `json:"1h"`
	} `json:"rain"`
}

func fetchWeather(lat, lon float64) *owmResp {
	apiKey := os.Getenv("OPENWEATHER_API_KEY")
	if apiKey == "" {
		return nil
	}
	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?lat=%f&lon=%f&units=metric&appid=%s", lat, lon, apiKey)
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var w owmResp
	if json.Unmarshal(b, &w) != nil {
		return nil
	}
	return &w
}

// Seasonal mock weather (so prototype works without OPENWEATHER_API_KEY)
func seasonalMockWeather(lat float64, month time.Month) *owmResp {
	// Northern hemisphere assumption — flip if lat < 0
	northern := lat >= 0
	m := int(month)
	if !northern {
		m = ((m + 5) % 12) + 1
	}

	w := &owmResp{}
	switch m {
	case 12, 1, 2: // winter
		w.Main.Temp = -2 + math.Sin(float64(time.Now().Unix())/3600.0)*3
		w.Main.Pressure = 1020
		w.Main.Humidity = 70
		w.Weather = []struct {
			Main        string `json:"main"`
			Description string `json:"description"`
		}{{Main: "Snow", Description: "cold air"}}
	case 3, 4: // early spring
		w.Main.Temp = 12
		w.Main.Pressure = 1013
		w.Main.Humidity = 60
		w.Weather = []struct {
			Main        string `json:"main"`
			Description string `json:"description"`
		}{{Main: "Clear", Description: "fair"}}
	case 5, 6: // late spring
		w.Main.Temp = 22
		w.Main.Pressure = 1010
		w.Main.Humidity = 55
		w.Weather = []struct {
			Main        string `json:"main"`
			Description string `json:"description"`
		}{{Main: "Clear", Description: "fair"}}
	case 7, 8: // summer
		w.Main.Temp = 32
		w.Main.Pressure = 1008
		w.Main.Humidity = 68
		w.Weather = []struct {
			Main        string `json:"main"`
			Description string `json:"description"`
		}{{Main: "Thunderstorm", Description: "scattered storms"}}
	case 9, 10: // fall
		w.Main.Temp = 16
		w.Main.Pressure = 1015
		w.Main.Humidity = 65
		w.Weather = []struct {
			Main        string `json:"main"`
			Description string `json:"description"`
		}{{Main: "Clouds", Description: "partly cloudy"}}
	default: // 11
		w.Main.Temp = 8
		w.Main.Pressure = 1018
		w.Main.Humidity = 75
		w.Weather = []struct {
			Main        string `json:"main"`
			Description string `json:"description"`
		}{{Main: "Rain", Description: "light rain"}}
	}
	w.Wind.Speed = 4
	w.Visibility = 10000
	return w
}

type Trigger struct {
	Name      string  `json:"name"`
	Code      string  `json:"code"`
	Icon      string  `json:"icon"`
	Level     string  `json:"level"`     // "safe", "low", "moderate", "high", "very_high"
	Score     float64 `json:"score"`     // 0-100 contribution to risk
	Value     string  `json:"value"`     // human readable e.g. "32°C"
	Note      string  `json:"note"`      // short explanation
	Color     string  `json:"color"`
	Action    string  `json:"action,omitempty"`
}

func levelFromScore(s float64) (string, string) {
	switch {
	case s < 5:
		return "safe", "#7eecc7"
	case s < 15:
		return "low", "#b8f0d4"
	case s < 30:
		return "moderate", "#ffd47e"
	case s < 50:
		return "high", "#ffa07e"
	default:
		return "very_high", "#ff7ea8"
	}
}

func GetLiveTriggers(c *fiber.Ctx) error {
	latStr := c.Query("lat", "0")
	lonStr := c.Query("lon", "0")
	lat, _ := strconv.ParseFloat(latStr, 64)
	lon, _ := strconv.ParseFloat(lonStr, 64)
	// Allow override of month for demo
	monthStr := c.Query("month", "")
	now := time.Now()
	if monthStr != "" {
		if m, err := strconv.Atoi(monthStr); err == nil && m >= 1 && m <= 12 {
			now = time.Date(now.Year(), time.Month(m), 15, 12, 0, 0, 0, time.UTC)
		}
	}

	// Use real weather if available, else seasonal mock
	w := fetchWeather(lat, lon)
	if w == nil {
		w = seasonalMockWeather(lat, now.Month())
	}

	triggers := []Trigger{}

	// 1) AQI (frontend passes it as ?aqi=)
	aqi, _ := strconv.Atoi(c.Query("aqi", "60"))
	aqiScore := 0.0
	switch {
	case aqi > 200:
		aqiScore = 70
	case aqi > 150:
		aqiScore = 50
	case aqi > 100:
		aqiScore = 30
	case aqi > 50:
		aqiScore = 12
	default:
		aqiScore = 2
	}
	aqiLvl, aqiCol := levelFromScore(aqiScore)
	triggers = append(triggers, Trigger{
		Name: "Air Quality", Code: "aqi", Icon: "🌬️",
		Level: aqiLvl, Score: aqiScore, Value: strconv.Itoa(aqi) + " AQI",
		Note: aqiLevelNote(aqi), Color: aqiCol,
	})

	// 2) Pollen (frontend passes it as ?pollen=low|moderate|high|very_high)
	pollen := c.Query("pollen", "low")
	pollenScore := 0.0
	switch pollen {
	case "very_high":
		pollenScore = 55
	case "high":
		pollenScore = 35
	case "moderate":
		pollenScore = 15
	}
	pLvl, pCol := levelFromScore(pollenScore)
	triggers = append(triggers, Trigger{
		Name: "Pollen", Code: "pollen", Icon: "🌾",
		Level: pLvl, Score: pollenScore, Value: pollen,
		Note: pollenNote(pollen), Color: pCol,
	})

	// 3) Cold air
	coldScore := 0.0
	if w.Main.Temp < -5 {
		coldScore = 50
	} else if w.Main.Temp < 0 {
		coldScore = 32
	} else if w.Main.Temp < 5 {
		coldScore = 18
	} else if w.Main.Temp < 10 {
		coldScore = 8
	}
	coldLvl, coldCol := levelFromScore(coldScore)
	triggers = append(triggers, Trigger{
		Name: "Cold Air", Code: "cold", Icon: "🥶",
		Level: coldLvl, Score: coldScore,
		Value: fmt.Sprintf("%.1f°C", w.Main.Temp),
		Note:  coldAirNote(w.Main.Temp), Color: coldCol,
		Action: "Cover mouth with a scarf, breathe through nose",
	})

	// 4) Barometric pressure
	pressScore := 0.0
	switch {
	case w.Main.Pressure < 1000:
		pressScore = 35
	case w.Main.Pressure < 1008:
		pressScore = 20
	case w.Main.Pressure < 1013:
		pressScore = 8
	}
	pressLvl, pressCol := levelFromScore(pressScore)
	triggers = append(triggers, Trigger{
		Name: "Barometric Pressure", Code: "pressure", Icon: "⛅",
		Level: pressLvl, Score: pressScore,
		Value: fmt.Sprintf("%.0f hPa", w.Main.Pressure),
		Note:  pressureNote(w.Main.Pressure), Color: pressCol,
	})

	// 5) Humidity
	humScore := 0.0
	if w.Main.Humidity > 70 {
		humScore = 20
	} else if w.Main.Humidity > 60 {
		humScore = 10
	} else if w.Main.Humidity < 30 {
		humScore = 15
	}
	humLvl, humCol := levelFromScore(humScore)
	triggers = append(triggers, Trigger{
		Name: "Humidity", Code: "humidity", Icon: "💧",
		Level: humLvl, Score: humScore,
		Value: fmt.Sprintf("%.0f%%", w.Main.Humidity),
		Note:  humidityNote(w.Main.Humidity), Color: humCol,
	})

	// 6) Thunderstorm Asthma
	stormScore := 0.0
	isStorm := false
	for _, wx := range w.Weather {
		if wx.Main == "Thunderstorm" {
			isStorm = true
		}
	}
	if isStorm && pollen != "low" {
		stormScore = 65
	} else if isStorm {
		stormScore = 25
	}
	stormLvl, stormCol := levelFromScore(stormScore)
	triggers = append(triggers, Trigger{
		Name: "Thunderstorm Asthma", Code: "storm", Icon: "⛈️",
		Level: stormLvl, Score: stormScore,
		Value: stormValueLabel(isStorm),
		Note:  thunderstormNote(isStorm, pollen), Color: stormCol,
		Action: "Stay indoors during the storm; close windows",
	})

	// 7) Wildfire smoke (mock — region-aware)
	smokeScore := wildfireScoreFor(lat, now.Month(), aqi)
	smokeLvl, smokeCol := levelFromScore(smokeScore)
	triggers = append(triggers, Trigger{
		Name: "Wildfire Smoke", Code: "smoke", Icon: "🔥",
		Level: smokeLvl, Score: smokeScore,
		Value: wildfireValueLabel(smokeScore),
		Note:  "Smoke PM2.5 inhalation can trigger flares for days after exposure",
		Color: smokeCol,
		Action: "N95 mask outdoors, HEPA filter indoors",
	})

	// 8) Flu / RSV / COVID wave (seasonal mock)
	fluScore := fluWaveScore(now.Month())
	fluLvl, fluCol := levelFromScore(fluScore)
	triggers = append(triggers, Trigger{
		Name: "Respiratory Virus Wave", Code: "virus", Icon: "🦠",
		Level: fluLvl, Score: fluScore,
		Value: fluLevel(fluScore),
		Note:  "Viral infections are the #1 cause of asthma exacerbations",
		Color: fluCol,
		Action: "Mask in crowded indoor spaces; up-to-date on flu vaccine",
	})

	// 9) Mold spores (humidity + recent rain)
	moldScore := 0.0
	if w.Main.Humidity > 65 && w.Rain.OneHour > 0 {
		moldScore = 25
	} else if w.Main.Humidity > 75 {
		moldScore = 18
	}
	moldLvl, moldCol := levelFromScore(moldScore)
	triggers = append(triggers, Trigger{
		Name: "Mold Spores", Code: "mold", Icon: "🍄",
		Level: moldLvl, Score: moldScore,
		Value: moldLevel(moldScore),
		Note:  "Outdoor mold peaks after rain on warm, humid days",
		Color: moldCol,
	})

	// 10) Exercise weather (heat + humidity stress)
	hiScore := 0.0
	if w.Main.Temp > 32 && w.Main.Humidity > 60 {
		hiScore = 30
	} else if w.Main.Temp > 28 && w.Main.Humidity > 70 {
		hiScore = 18
	}
	hiLvl, hiCol := levelFromScore(hiScore)
	triggers = append(triggers, Trigger{
		Name: "Heat & Humidity Stress", Code: "heat", Icon: "🥵",
		Level: hiLvl, Score: hiScore,
		Value: fmt.Sprintf("%.0f°C @ %.0f%% RH", w.Main.Temp, w.Main.Humidity),
		Note:  "Heat + humidity narrows airways; avoid midday outdoor exertion",
		Color: hiCol,
	})

	// Composite trigger score (top 5)
	composite := 0.0
	for _, t := range triggers {
		composite += t.Score
	}
	if composite > 100 {
		composite = 100
	}
	compLvl, compCol := levelFromScore(composite)

	return c.JSON(fiber.Map{
		"triggers":     triggers,
		"composite":    round2(composite),
		"level":        compLvl,
		"color":        compCol,
		"month":        now.Month().String(),
		"weather_real": fetchWeather(lat, lon) != nil,
		"source":       "Lumen multi-trigger fusion engine",
	})
}

// helper notes
func aqiLevelNote(a int) string {
	switch {
	case a > 200:
		return "Very unhealthy — stay indoors"
	case a > 150:
		return "Unhealthy — limit outdoor exertion"
	case a > 100:
		return "Sensitive groups should reduce outdoor activity"
	case a > 50:
		return "Moderate — generally safe for most"
	default:
		return "Good air quality"
	}
}
func pollenNote(l string) string {
	return map[string]string{
		"very_high": "Severe pollen — close windows, shower after coming home",
		"high":      "Heavy pollen — pre-medicate with antihistamine if prescribed",
		"moderate":  "Moderate pollen — sensitive individuals should monitor",
		"low":       "Low pollen activity",
	}[l]
}
func coldAirNote(t float64) string {
	if t < 0 {
		return "Sub-zero air causes bronchospasm in cold-induced asthma"
	}
	if t < 10 {
		return "Cold dry air can narrow airways"
	}
	return "Temperature is in safe range"
}
func pressureNote(p float64) string {
	if p < 1000 {
		return "Very low pressure — atmospheric drop linked to asthma flares"
	}
	if p < 1013 {
		return "Below average — sensitive patients may notice symptoms"
	}
	return "Pressure is stable"
}
func humidityNote(h float64) string {
	if h > 70 {
		return "High humidity supports dust mite & mold growth"
	}
	if h < 30 {
		return "Very dry air can irritate airways"
	}
	return "Comfortable humidity range"
}
func stormValueLabel(s bool) string {
	if s {
		return "Active"
	}
	return "Clear"
}
func thunderstormNote(s bool, pollen string) string {
	if s && pollen != "low" {
		return "⚠️ Thunderstorm asthma risk — pollen particles rupture in storm humidity"
	}
	if s {
		return "Storm activity may cause pressure-related symptoms"
	}
	return "No storm activity"
}
func wildfireScoreFor(lat float64, m time.Month, aqi int) float64 {
	// California / west coast / Australia fire season heuristic
	inFireSeason := (m >= 7 && m <= 10)
	// rough: western US / Australia bias
	western := math.Abs(lat-37.0) < 8.0 || lat < -25.0
	if !inFireSeason {
		return 0
	}
	if western && aqi > 100 {
		return 45
	}
	if western && aqi > 75 {
		return 28
	}
	if inFireSeason && aqi > 120 {
		return 22
	}
	return 0
}
func wildfireValueLabel(s float64) string {
	if s > 40 {
		return "Active smoke nearby"
	}
	if s > 20 {
		return "Elevated smoke risk"
	}
	if s > 0 {
		return "Background smoke"
	}
	return "No active fires"
}
func fluWaveScore(m time.Month) float64 {
	switch m {
	case time.December, time.January, time.February:
		return 38
	case time.November, time.March:
		return 22
	case time.October, time.April:
		return 12
	default:
		return 4
	}
}
func fluLevel(s float64) string {
	if s > 30 {
		return "High wave"
	}
	if s > 15 {
		return "Rising"
	}
	return "Low"
}
func moldLevel(s float64) string {
	if s > 20 {
		return "Elevated"
	}
	if s > 10 {
		return "Mild"
	}
	return "Low"
}

// ============================================================
//  Seasonal Asthma Calendar — personalized 12-month timeline
// ============================================================

type SeasonalWindow struct {
	Month       string   `json:"month"`
	MonthIdx    int      `json:"month_idx"`
	Triggers    []string `json:"triggers"`
	Icons       []string `json:"icons"`
	RiskLevel   string   `json:"risk_level"`
	Score       int      `json:"score"`
	Color       string   `json:"color"`
	Advice      string   `json:"advice"`
	PreWarnDays int      `json:"prewarn_days"`
}

func GetSeasonalCalendar(c *fiber.Ctx) error {
	latStr := c.Query("lat", "37")
	lat, _ := strconv.ParseFloat(latStr, 64)
	northern := lat >= 0

	windows := []SeasonalWindow{}
	monthsN := []string{"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December"}

	for i, name := range monthsN {
		m := i + 1
		if !northern {
			m = ((i + 6) % 12) + 1
		}
		w := SeasonalWindow{Month: name, MonthIdx: i + 1}
		switch m {
		case 1, 2: // Winter
			w.Triggers = []string{"Cold air bronchospasm", "Indoor allergens (mold, dust mites)", "Flu / RSV peak"}
			w.Icons = []string{"🥶", "🏠", "🦠"}
			w.Score = 65
		case 3: // Early spring
			w.Triggers = []string{"Tree pollen surge (oak, maple, birch)", "Late cold snaps"}
			w.Icons = []string{"🌳", "❄️"}
			w.Score = 60
		case 4: // Spring
			w.Triggers = []string{"Peak tree pollen", "Mold spores rise"}
			w.Icons = []string{"🌳", "🍄"}
			w.Score = 72
		case 5: // Late spring
			w.Triggers = []string{"Grass pollen begins", "Rising temperature"}
			w.Icons = []string{"🌾", "☀️"}
			w.Score = 55
		case 6: // Early summer
			w.Triggers = []string{"Peak grass pollen", "Ozone rising", "Thunderstorm asthma"}
			w.Icons = []string{"🌾", "💨", "⛈️"}
			w.Score = 68
		case 7: // Mid summer
			w.Triggers = []string{"Peak ozone (O₃)", "Heat + humidity", "Wildfire smoke (western)"}
			w.Icons = []string{"💨", "🥵", "🔥"}
			w.Score = 75
		case 8: // Late summer
			w.Triggers = []string{"Ozone continues", "Ragweed begins", "Wildfire peak"}
			w.Icons = []string{"💨", "🌿", "🔥"}
			w.Score = 78
		case 9: // Early fall
			w.Triggers = []string{"Peak ragweed pollen", "Mold from fallen leaves", "School virus spread"}
			w.Icons = []string{"🌿", "🍄", "🦠"}
			w.Score = 80
		case 10: // Mid fall
			w.Triggers = []string{"Ragweed continues", "First cold air", "Indoor allergen exposure rises"}
			w.Icons = []string{"🌿", "🥶", "🏠"}
			w.Score = 65
		case 11: // Late fall
			w.Triggers = []string{"Flu season starts", "Heating turns on (dust)", "Cold dry air"}
			w.Icons = []string{"🦠", "🏠", "🥶"}
			w.Score = 58
		default: // 12
			w.Triggers = []string{"Cold air", "Flu / RSV peak", "Holiday stress", "Indoor allergens"}
			w.Icons = []string{"🥶", "🦠", "😰", "🏠"}
			w.Score = 70
		}

		switch {
		case w.Score >= 75:
			w.RiskLevel = "very_high"
			w.Color = "#ff7ea8"
		case w.Score >= 60:
			w.RiskLevel = "high"
			w.Color = "#ffa07e"
		case w.Score >= 40:
			w.RiskLevel = "moderate"
			w.Color = "#ffd47e"
		default:
			w.RiskLevel = "low"
			w.Color = "#7eecc7"
		}
		w.Advice = seasonalAdvice(m)
		w.PreWarnDays = 14
		windows = append(windows, w)
	}

	// Determine "next critical window"
	thisMonth := int(time.Now().Month())
	var nextCritical *SeasonalWindow
	for offset := 0; offset < 12; offset++ {
		idx := ((thisMonth - 1 + offset) % 12)
		if windows[idx].Score >= 70 && offset > 0 {
			nextCritical = &windows[idx]
			break
		}
	}

	return c.JSON(fiber.Map{
		"hemisphere":     northernText(northern),
		"current_month":  thisMonth,
		"windows":        windows,
		"next_critical":  nextCritical,
		"prewarn_message": prewarnMessage(thisMonth, nextCritical),
	})
}

func northernText(n bool) string {
	if n {
		return "Northern"
	}
	return "Southern"
}
func seasonalAdvice(m int) string {
	switch m {
	case 1, 2, 12:
		return "Layer up, scarf over mouth in cold, get flu shot if not already"
	case 3, 4:
		return "Start antihistamine 2 weeks before tree pollen typically peaks"
	case 5, 6:
		return "Grass pollen — close windows, shower after outdoor time"
	case 7, 8:
		return "Avoid midday outdoor exercise; check daily ozone before workouts"
	case 9:
		return "Ragweed peak — many people misread this as 'just a cold'"
	case 10, 11:
		return "Begin indoor allergen prevention: dust mite covers, HEPA filter"
	}
	return ""
}
func prewarnMessage(curMonth int, next *SeasonalWindow) string {
	if next == nil {
		return "Your seasonal trigger window is currently clear. Lumen will alert you 14 days before your next high-risk month."
	}
	return fmt.Sprintf("Heads up: %s is a %s-risk month for asthma flares due to %s. Lumen will pre-medicate-remind you starting 14 days before.",
		next.Month, next.RiskLevel, next.Triggers[0])
}

// ============================================================
//  SMS preview for non-internet users
// ============================================================

type SMSRequest struct {
	Phone        string  `json:"phone"`
	City         string  `json:"city"`
	Aqi          int     `json:"aqi"`
	PollenLevel  string  `json:"pollen_level"`
	RiskScore    float64 `json:"risk_score"`
	Reminders    bool    `json:"reminders"`
}

func PreviewSMS(c *fiber.Ctx) error {
	var req SMSRequest
	if err := c.BodyParser(&req); err != nil {
		// Allow GET-style fallback with defaults
	}
	if req.City == "" {
		req.City = "your area"
	}
	if req.Aqi == 0 {
		req.Aqi = 78
	}
	if req.PollenLevel == "" {
		req.PollenLevel = "moderate"
	}

	advice := "Carry your rescue inhaler today."
	if req.RiskScore > 75 || req.Aqi > 150 {
		advice = "HIGH RISK: stay indoors if possible, keep rescue inhaler in reach."
	} else if req.RiskScore > 50 {
		advice = "Moderate risk: limit prolonged outdoor exertion."
	}

	morning := fmt.Sprintf("LUMEN AM: %s AQI %d, pollen %s. %s Reply HELP for assistance.",
		req.City, req.Aqi, req.PollenLevel, advice)
	noon := fmt.Sprintf("LUMEN: Reminder - controller meds. Inhaler check: do you have it? Reply YES/NO.")
	evening := fmt.Sprintf("LUMEN PM: Tomorrow forecast - AQI ~%d, pollen %s. Sleep well.",
		req.Aqi-5, req.PollenLevel)

	return c.JSON(fiber.Map{
		"phone":   req.Phone,
		"city":    req.City,
		"messages": []fiber.Map{
			{"time": "07:30", "body": morning, "kind": "forecast"},
			{"time": "12:00", "body": noon, "kind": "reminder"},
			{"time": "20:00", "body": evening, "kind": "outlook"},
		},
		"cost_per_message_usd": 0.0075,
		"note":                 "In production: sent via Twilio API. Works on every cellular device worldwide, no internet required.",
	})
}
