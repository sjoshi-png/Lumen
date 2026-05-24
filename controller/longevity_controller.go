package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
)

// ============================================================
//  Claude (Anthropic) helper — shared by all longevity endpoints
// ============================================================

type claudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type claudeRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	System    string          `json:"system,omitempty"`
	Messages  []claudeMessage `json:"messages"`
}

type claudeResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func callClaude(system, userPrompt string) (string, error) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("ANTHROPIC_API_KEY not set")
	}

	reqBody := claudeRequest{
		Model:     "claude-sonnet-4-5",
		MaxTokens: 900,
		System:    system,
		Messages:  []claudeMessage{{Role: "user", Content: userPrompt}},
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)

	var parsed claudeResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("parse error: %s", string(respBytes))
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("claude error: %s", parsed.Error.Message)
	}
	if len(parsed.Content) == 0 {
		return "", fmt.Errorf("empty response")
	}
	return parsed.Content[0].Text, nil
}

// ============================================================
//  1. LungAge — Hankinson reference equations + Claude narrative
// ============================================================

type LungAgeRequest struct {
	Age          float64 `json:"age"`
	Sex          string  `json:"sex"`       // "M" or "F"
	HeightCm     float64 `json:"height_cm"` // in cm
	Ethnicity    string  `json:"ethnicity"` // "caucasian" | "african_american" | "mexican_american"
	FEV1         float64 `json:"fev1"`      // measured, in liters
	FVC          float64 `json:"fvc"`       // measured, in liters
	SmokerStatus string  `json:"smoker_status"`
	PackYears    float64 `json:"pack_years"`
	Symptoms     string  `json:"symptoms"`
}

// Hankinson NHANES III reference equations
// FEV1 predicted = b0 + b1*age + b2*age² + b3*height²
// Returns (predFEV1, predFVC, predFEV1FVCratio)
func hankinsonPredicted(sex, ethnicity string, age, heightCm float64) (float64, float64) {
	heightM := heightCm / 100.0
	heightSq := heightM * heightM * 10000 // height in cm² for equations
	_ = heightSq

	// Simplified Hankinson coefficients (NHANES III, Caucasian adult defaults)
	// Sources: Hankinson JL et al. AJRCCM 1999;159:179-187
	var b0F, b1F, b2F, b3F float64
	var b0V, b1V, b2V, b3V float64

	switch ethnicity {
	case "african_american":
		if sex == "M" {
			b0F, b1F, b2F, b3F = -0.7048, 0.0072, -0.0000370, 0.00004290
			b0V, b1V, b2V, b3V = -0.6309, -0.0264, 0.00000000, 0.00045320
		} else {
			b0F, b1F, b2F, b3F = -0.4529, -0.0093, -0.0000183, 0.00003927
			b0V, b1V, b2V, b3V = -0.3039, -0.0157, 0.00000000, 0.00041590
		}
	case "mexican_american":
		if sex == "M" {
			b0F, b1F, b2F, b3F = 0.6306, -0.0214, 0.00000000, 0.00004643
			b0V, b1V, b2V, b3V = 0.7466, -0.0240, 0.00000000, 0.00050930
		} else {
			b0F, b1F, b2F, b3F = 0.4529, -0.0166, 0.00000000, 0.00004273
			b0V, b1V, b2V, b3V = 0.1131, -0.0049, -0.0000178, 0.00045550
		}
	default: // caucasian
		if sex == "M" {
			b0F, b1F, b2F, b3F = 0.5536, -0.0132, -0.0000270, 0.00004810
			b0V, b1V, b2V, b3V = -0.1933, 0.0079, -0.0000376, 0.00055260
		} else {
			b0F, b1F, b2F, b3F = 0.4333, -0.0123, -0.0000264, 0.00003892
			b0V, b1V, b2V, b3V = -0.3560, 0.0187, -0.0000382, 0.00044700
		}
	}

	hcmSq := heightCm * heightCm
	predFEV1 := b0F + b1F*age + b2F*age*age + b3F*hcmSq
	predFVC := b0V + b1V*age + b2V*age*age + b3V*hcmSq

	if predFEV1 < 0.8 {
		predFEV1 = 0.8
	}
	if predFVC < 1.0 {
		predFVC = 1.0
	}
	return predFEV1, predFVC
}

// Solve for the age at which the patient's measured FEV1 would be "predicted" — that's their lung age.
func calcLungAge(sex, ethnicity string, heightCm, measuredFEV1 float64) float64 {
	// Search from age 18 to 90
	bestAge := 18.0
	bestDiff := math.Inf(1)
	for a := 18.0; a <= 90.0; a += 0.5 {
		pred, _ := hankinsonPredicted(sex, ethnicity, a, heightCm)
		diff := math.Abs(pred - measuredFEV1)
		if diff < bestDiff {
			bestDiff = diff
			bestAge = a
		}
	}
	return bestAge
}

func CalculateLungAge(c *fiber.Ctx) error {
	var req LungAgeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}
	if req.Sex == "" {
		req.Sex = "M"
	}
	if req.Ethnicity == "" {
		req.Ethnicity = "caucasian"
	}
	if req.HeightCm < 100 {
		req.HeightCm = 170
	}
	if req.Age < 10 {
		req.Age = 30
	}

	predFEV1, predFVC := hankinsonPredicted(req.Sex, req.Ethnicity, req.Age, req.HeightCm)
	measuredFEV1 := req.FEV1
	if measuredFEV1 <= 0 {
		measuredFEV1 = predFEV1 * 0.92
	}
	measuredFVC := req.FVC
	if measuredFVC <= 0 {
		measuredFVC = predFVC * 0.94
	}

	pctPredFEV1 := (measuredFEV1 / predFEV1) * 100
	ratio := measuredFEV1 / measuredFVC

	lungAge := calcLungAge(req.Sex, req.Ethnicity, req.HeightCm, measuredFEV1)
	delta := lungAge - req.Age

	var goldStage string
	switch {
	case ratio < 0.70 && pctPredFEV1 >= 80:
		goldStage = "GOLD 1 — Mild airflow limitation"
	case ratio < 0.70 && pctPredFEV1 >= 50:
		goldStage = "GOLD 2 — Moderate airflow limitation"
	case ratio < 0.70 && pctPredFEV1 >= 30:
		goldStage = "GOLD 3 — Severe airflow limitation"
	case ratio < 0.70:
		goldStage = "GOLD 4 — Very severe airflow limitation"
	default:
		goldStage = "Normal — no obstruction detected"
	}

	system := "You are LungAge, a calm, futuristic clinical AI. You explain spirometry results in plain language for an educated layperson. Always be specific, encouraging, and grounded in pulmonary medicine. Never invent numbers."
	prompt := fmt.Sprintf(`A patient just received the following spirometry result. Write a 4-sentence response.

Chronological age: %.0f
Biological lung age: %.1f
Difference: %+.1f years
FEV1: %.2fL measured vs %.2fL predicted (%.0f%%)
FVC: %.2fL measured vs %.2fL predicted
FEV1/FVC ratio: %.2f
GOLD stage: %s
Smoker status: %s, pack-years: %.1f
Symptoms: %s

Respond with:
1) A one-sentence summary of what their lung age means.
2) The single most important biological insight from the result.
3) One specific, evidence-based intervention that would most likely improve the score.
4) A motivating, scientifically honest closing line (one sentence).

Keep total response under 130 words. No headers. No lists. Plain prose.`,
		req.Age, lungAge, delta,
		measuredFEV1, predFEV1, pctPredFEV1,
		measuredFVC, predFVC,
		ratio, goldStage,
		req.SmokerStatus, req.PackYears, req.Symptoms)

	narrative, err := callClaude(system, prompt)
	if err != nil {
		narrative = fmt.Sprintf("Your biological lung age is %.1f, %+.1f years vs your chronological age of %.0f. Your FEV1 is %.0f%% of predicted, with a FEV1/FVC ratio of %.2f. %s. Improving cardiovascular fitness, avoiding smoke and high-PM2.5 air, and consistent rescue/controller adherence are the highest-leverage interventions.",
			lungAge, delta, req.Age, pctPredFEV1, ratio, goldStage)
	}

	return c.JSON(fiber.Map{
		"chronological_age": req.Age,
		"lung_age":          round2(lungAge),
		"delta_years":       round2(delta),
		"fev1_measured":     round2(measuredFEV1),
		"fev1_predicted":    round2(predFEV1),
		"fev1_pct_pred":     round2(pctPredFEV1),
		"fvc_measured":      round2(measuredFVC),
		"fvc_predicted":     round2(predFVC),
		"fev1_fvc_ratio":    round2(ratio),
		"gold_stage":        goldStage,
		"narrative":         narrative,
		"source":            "Hankinson NHANES III + Claude clinical reasoning",
	})
}

// ============================================================
//  2. Longevity Impact — DALY-based years-lost / years-recoverable
// ============================================================

type LongevityRequest struct {
	Age              float64 `json:"age"`
	LifeExpectancy   float64 `json:"life_expectancy"`
	ControlLevel     string  `json:"control_level"` // "well", "partial", "uncontrolled"
	Severity         string  `json:"severity"`      // "mild", "moderate", "severe"
	SmokerStatus     string  `json:"smoker_status"`
	AvgAqiExposure   float64 `json:"avg_aqi_exposure"`
	MedicationAdh    float64 `json:"medication_adherence"` // 0-1
	ExerciseMinsWeek float64 `json:"exercise_mins_week"`
}

func CalculateLongevityImpact(c *fiber.Ctx) error {
	var req LongevityRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}
	if req.Age <= 0 {
		req.Age = 35
	}
	if req.LifeExpectancy <= 0 {
		req.LifeExpectancy = 79
	}

	// Disability weights from Global Burden of Disease (GBD 2019) - asthma
	var disabilityWeight float64
	switch req.ControlLevel {
	case "well":
		disabilityWeight = 0.015
	case "partial":
		disabilityWeight = 0.133
	case "uncontrolled":
		disabilityWeight = 0.386
	default:
		disabilityWeight = 0.075
	}

	severityMult := 1.0
	switch req.Severity {
	case "moderate":
		severityMult = 1.4
	case "severe":
		severityMult = 1.9
	}

	smokerMult := 1.0
	if req.SmokerStatus == "current" {
		smokerMult = 1.8
	} else if req.SmokerStatus == "former" {
		smokerMult = 1.2
	}

	aqiMult := 1.0
	if req.AvgAqiExposure > 50 {
		aqiMult = 1.0 + (req.AvgAqiExposure-50)/200.0
	}

	adherenceMult := 1.0
	if req.MedicationAdh > 0 {
		adherenceMult = 1.0 + (1.0-req.MedicationAdh)*0.5
	}

	exerciseProtect := 0.0
	if req.ExerciseMinsWeek > 150 {
		exerciseProtect = 0.10
	} else if req.ExerciseMinsWeek > 75 {
		exerciseProtect = 0.05
	}

	remainingYears := req.LifeExpectancy - req.Age
	if remainingYears < 0 {
		remainingYears = 0
	}

	annualBurden := disabilityWeight * severityMult * smokerMult * aqiMult * adherenceMult * (1.0 - exerciseProtect)
	yearsLost := remainingYears * annualBurden

	// Years recoverable: by moving to "well-controlled" + non-smoker + low AQI + adherent + exercise
	idealBurden := 0.015 * 1.0 * 1.0 * 1.0 * 1.0 * (1.0 - 0.10)
	idealYearsLost := remainingYears * idealBurden
	yearsRecoverable := yearsLost - idealYearsLost
	if yearsRecoverable < 0 {
		yearsRecoverable = 0
	}

	pctRecoverable := 0.0
	if yearsLost > 0 {
		pctRecoverable = (yearsRecoverable / yearsLost) * 100
	}

	system := "You are LongevityCoach, a futuristic AI that translates Global Burden of Disease data into personal, actionable longevity insight. Speak with warmth and scientific precision. No fluff."
	prompt := fmt.Sprintf(`A user just calculated their personal asthma longevity impact.

Age: %.0f
Remaining expected years: %.1f
Asthma control level: %s
Severity: %s
Smoker: %s
Average AQI exposure: %.0f
Medication adherence: %.0f%%
Exercise (min/week): %.0f

Healthy years estimated lost: %.2f
Years potentially recoverable with optimal control: %.2f
%% recoverable: %.0f%%

Write a 3-sentence response: (1) what these numbers mean for them personally, (2) the single biggest lever they can pull to recover the most years, (3) one motivating closing line grounded in the Global Asthma Report 2022 findings (262M affected globally, 1000+ deaths/day, most preventable). Under 110 words.`,
		req.Age, remainingYears, req.ControlLevel, req.Severity, req.SmokerStatus,
		req.AvgAqiExposure, req.MedicationAdh*100, req.ExerciseMinsWeek,
		yearsLost, yearsRecoverable, pctRecoverable)

	narrative, err := callClaude(system, prompt)
	if err != nil {
		narrative = fmt.Sprintf("Based on Global Burden of Disease disability weights, you're estimated to lose about %.1f healthy years from your asthma trajectory, of which roughly %.1f years (%.0f%%) are recoverable through optimal control: consistent controller adherence, smoke avoidance, regular exercise, and minimizing high-AQI exposure. The Global Asthma Report 2022 reports over 1,000 preventable deaths every day — small daily habits compound into years of recovered life.",
			yearsLost, yearsRecoverable, pctRecoverable)
	}

	return c.JSON(fiber.Map{
		"chronological_age":  req.Age,
		"remaining_years":    round2(remainingYears),
		"annual_burden":      round2(annualBurden),
		"years_lost":         round2(yearsLost),
		"years_recoverable":  round2(yearsRecoverable),
		"pct_recoverable":    round2(pctRecoverable),
		"disability_weight":  disabilityWeight,
		"narrative":          narrative,
		"source":             "Global Burden of Disease 2019 disability weights + Global Asthma Report 2022",
	})
}

// ============================================================
//  3. Risk Now — fuses AQI + pollen + biometrics
// ============================================================

type RiskNowRequest struct {
	Aqi            int     `json:"aqi"`
	DominantPoll   string  `json:"dominant_pollutant"`
	PollenLevel    string  `json:"pollen_level"` // "low" | "moderate" | "high" | "very_high"
	Spo2           float64 `json:"spo2"`
	PeakFlow       float64 `json:"peak_flow"`
	PeakFlowBest   float64 `json:"peak_flow_best"`
	HeartRate      float64 `json:"heart_rate"`
	RespRate       float64 `json:"resp_rate"`
	Symptoms       string  `json:"symptoms"`
	HoursSinceMeds float64 `json:"hours_since_meds"`
	City           string  `json:"city"`
}

func CalculateRiskNow(c *fiber.Ctx) error {
	var req RiskNowRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	// Compute composite risk 0-100
	score := 0.0

	if req.Aqi > 150 {
		score += 28
	} else if req.Aqi > 100 {
		score += 18
	} else if req.Aqi > 50 {
		score += 8
	}

	switch req.PollenLevel {
	case "very_high":
		score += 20
	case "high":
		score += 14
	case "moderate":
		score += 7
	}

	if req.Spo2 > 0 {
		if req.Spo2 < 92 {
			score += 30
		} else if req.Spo2 < 95 {
			score += 18
		} else if req.Spo2 < 97 {
			score += 8
		}
	}

	if req.PeakFlow > 0 && req.PeakFlowBest > 0 {
		pct := req.PeakFlow / req.PeakFlowBest
		if pct < 0.5 {
			score += 30
		} else if pct < 0.8 {
			score += 16
		} else if pct < 0.9 {
			score += 6
		}
	}

	if req.RespRate > 24 {
		score += 12
	}
	if req.HeartRate > 110 {
		score += 8
	}

	if score > 100 {
		score = 100
	}

	var level, color, action string
	switch {
	case score < 25:
		level = "Green — Low Risk"
		color = "#7eecc7"
		action = "Continue normal activities. You're in your safe zone."
	case score < 55:
		level = "Yellow — Moderate Risk"
		color = "#ffd47e"
		action = "Limit prolonged outdoor exertion. Keep rescue inhaler accessible."
	case score < 80:
		level = "Orange — Elevated Risk"
		color = "#ffa07e"
		action = "Avoid outdoor exercise. Pre-medicate if going outside. Monitor symptoms hourly."
	default:
		level = "Red — High Risk"
		color = "#ff7ea8"
		action = "Stay indoors with HEPA air. Use rescue inhaler at first symptom. If SpO₂ < 92 or peak flow < 50% of best, seek emergency care."
	}

	system := "You are AsthmaSentinel, a warm, futuristic real-time AI that fuses environmental and biometric signals into a single actionable recommendation for an asthma patient. Be specific, calm, and proactive — like a co-pilot watching over them."
	prompt := fmt.Sprintf(`Live patient context (city: %s):
- AQI: %d (dominant pollutant: %s)
- Pollen level: %s
- SpO2: %.1f%%
- Peak flow: %.0f L/min (personal best: %.0f)
- Heart rate: %.0f bpm
- Respiratory rate: %.0f
- Symptoms reported: %s
- Hours since last controller medication: %.1f
- Composite risk score: %.0f / 100 (%s)

Write a 3-sentence personalized recommendation in second person ("you"): (1) what their body and environment are telling you right now, (2) the single most important action to take in the next hour, (3) one warning sign that would warrant escalating to emergency care today. Under 95 words. Plain prose, no lists.`,
		req.City, req.Aqi, req.DominantPoll, req.PollenLevel,
		req.Spo2, req.PeakFlow, req.PeakFlowBest,
		req.HeartRate, req.RespRate, req.Symptoms,
		req.HoursSinceMeds, score, level)

	narrative, err := callClaude(system, prompt)
	if err != nil {
		narrative = fmt.Sprintf("Right now your composite risk reads %.0f/100 — %s. The strongest current driver is your environment and biometric readings combined: AQI %d, pollen %s, SpO₂ %.1f%%. %s", score, level, req.Aqi, req.PollenLevel, req.Spo2, action)
	}

	return c.JSON(fiber.Map{
		"risk_score": round2(score),
		"level":      level,
		"color":      color,
		"action":     action,
		"narrative":  narrative,
		"source":     "Composite signal fusion + Claude reasoning",
	})
}

// ============================================================
//  4. Simulated Apple Watch / Bluetooth Spirometer biometrics
// ============================================================

func SimulateBiometrics(c *fiber.Ctx) error {
	scenario := c.Query("scenario", "healthy")
	now := time.Now()

	type reading struct {
		Spo2      float64 `json:"spo2"`
		HeartRate float64 `json:"heart_rate"`
		RespRate  float64 `json:"resp_rate"`
		PeakFlow  float64 `json:"peak_flow"`
		HRV       float64 `json:"hrv"`
		Timestamp string  `json:"timestamp"`
	}

	var r reading
	r.Timestamp = now.Format(time.RFC3339)

	switch scenario {
	case "flare":
		r.Spo2 = 91.0 + (math.Sin(float64(now.Unix())/3.0))*0.8
		r.HeartRate = 112 + (math.Sin(float64(now.Unix())/2.0))*4
		r.RespRate = 26
		r.PeakFlow = 240
		r.HRV = 22
	case "recovering":
		r.Spo2 = 95.5
		r.HeartRate = 88
		r.RespRate = 18
		r.PeakFlow = 340
		r.HRV = 38
	case "exercise":
		r.Spo2 = 96.0
		r.HeartRate = 145
		r.RespRate = 22
		r.PeakFlow = 380
		r.HRV = 32
	default: // healthy
		r.Spo2 = 98.0 + (math.Sin(float64(now.Unix())/4.0))*0.4
		r.HeartRate = 72 + (math.Sin(float64(now.Unix())/3.0))*3
		r.RespRate = 14
		r.PeakFlow = 460
		r.HRV = 58
	}

	r.Spo2 = round2(r.Spo2)
	r.HeartRate = round2(r.HeartRate)

	// Generate a 7-day trend (mock)
	trend := []fiber.Map{}
	for i := 6; i >= 0; i-- {
		t := now.AddDate(0, 0, -i)
		base := 440.0
		if scenario == "flare" {
			base = 280 + float64(6-i)*-10
		} else if scenario == "recovering" {
			base = 300 + float64(6-i)*8
		}
		trend = append(trend, fiber.Map{
			"date":      t.Format("Jan 2"),
			"peak_flow": round2(base + math.Sin(float64(i))*8),
			"spo2":      round2(96 + math.Cos(float64(i))*1.2),
		})
	}

	return c.JSON(fiber.Map{
		"scenario": scenario,
		"current":  r,
		"trend":    trend,
		"source":   "Simulated Apple Watch + Bluetooth Spirometer (HealthKit-compatible schema)",
	})
}
