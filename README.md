# Lumen — Longevity & Asthma Intelligence Platform 🫁

> Your lungs are the strongest predictor of your lifespan — yet nobody knows their lung age. **Lumen tells you, tracks it, and forecasts your next asthma attack 1–7 days before it happens.**

---

# 🚀 Setup — get running in 5 minutes

Lumen runs **without a database, without API keys, without any cloud setup**. Just install Go, clone, and run.

## Step 1 — Install Go

Lumen requires **Go 1.20 or newer**.

### Windows
1. Go to **https://go.dev/dl/**
2. Download the file ending in `.windows-amd64.msi` (e.g. `go1.22.0.windows-amd64.msi`)
3. Run the installer — accept defaults; it installs to `C:\Program Files\Go`
4. **Close and reopen** any open terminal/PowerShell window (so the new `PATH` takes effect)
5. Verify:
   ```powershell
   go version
   ```
   You should see something like `go version go1.22.0 windows/amd64`

### macOS
```bash
brew install go
# OR download .pkg from https://go.dev/dl/
```

### Linux
```bash
sudo apt update && sudo apt install golang-go
# OR download .tar.gz from https://go.dev/dl/ and extract to /usr/local
```

## Step 2 — Clone the project

```powershell
git clone <repository-url>
cd "Golang Asthma Clinic"
```

If you got the project as a `.zip` file, just unzip it and `cd` into the folder.

## Step 3 — Download dependencies

This pulls all the Go libraries Lumen needs (Fiber, JWT, pgx, godotenv, bcrypt, etc.):

```powershell
go mod tidy
```

Wait for it to finish — usually 30 seconds to 2 minutes the first time.

## Step 4 — Run Lumen

You have two options. **Use option A if option B is blocked by Windows security.**

### Option A — Build then run (recommended on Windows)
```powershell
go build -o lumen.exe .
.\lumen.exe
```

### Option B — Run directly
```powershell
go run .
```

You should see:
```
ℹ️  DATABASE_URL not set — running in local-session mode (no Postgres needed)
```

That's good — it means everything is working. The server is now listening on port `3000`.

## Step 5 — Open the app

Open your browser → **http://localhost:3000**

1. Click **"Create Account"**
2. Enter any name, email, and password (≥ 6 characters)
3. You're in! Your name will appear in the nav bar and on the **Profile** tab.
4. Explore the tabs: **Hub · Predict · Triggers · Seasonal · LungAge · Longevity · Biometrics · Air · ER · Tips · Profile**

## Step 6 — Stop the server

In the terminal where Lumen is running, press **`Ctrl+C`**.

---

> 💡 **Heads up about local-session mode**
> Without Postgres configured, your registered users live in the server's memory. They're lost when you restart Lumen. That's perfect for hackathon demos — no DB setup, no cleanup. If you want persistence, see the [Optional Postgres section](#-persistent-users-optional--postgres) below.

---

# Common commands

| What | Command |
|---|---|
| Install Go deps (first time, or after `go.mod` changes) | `go mod tidy` |
| Build a Windows executable | `go build -o lumen.exe .` |
| Build a Linux/macOS executable | `go build -o lumen .` |
| Run the server | `.\lumen.exe`  *or*  `go run .` |
| Stop the server | `Ctrl+C` in its terminal |
| Check Go is installed | `go version` |
| Run from a fresh checkout | `go mod tidy && go run .` |
| Clean Go's build cache (rarely needed) | `go clean -cache` |

---

# Troubleshooting

| Problem | Fix |
|---|---|
| `'go' is not recognized` | Go isn't on your PATH. Close & reopen terminal. If still broken, re-run the Go installer. |
| `port 3000 already in use` | Another Lumen instance is running. Find it (`Get-Process lumen, asthma-clinic`) and stop it (`Stop-Process -Name lumen`), then run again. |
| Browser shows old UI after updates | Hard refresh: `Ctrl+Shift+R`. If still cached, open DevTools → Application → Service Workers → Unregister → reload. |
| `go: cannot find module` | You're not in the project folder. `cd` into it first. |
| Maps / AQI not loading | They need a Google Maps API key. Lumen still runs without it — those tabs just show empty states. See [API keys](#-api-keys-all-optional) below. |
| LungAge / Predict narratives look templated | They are without a Claude key. Add `ANTHROPIC_API_KEY` to a `.env` file. See [API keys](#-api-keys-all-optional). |

---

# 🌟 What Lumen does

Lumen fuses environmental signals (AQI, pollen, weather, viruses), wearable biometrics (Apple Watch / HealthKit / Bluetooth spirometers), and validated clinical equations (Hankinson NHANES III, GOLD staging, GBD 2019) through **Claude Sonnet 4.5** to deliver a personal biological lung age, longevity impact score, real-time risk gauge, and exacerbation forecast.

## Clinical AI modules
| Module | What it does | Science |
|---|---|---|
| 🫁 **LungAge** | Biological lung age from spirometry | Hankinson NHANES III equations |
| ⏳ **Longevity Impact** | Healthy years lost vs. recoverable | GBD 2019 disability weights + Global Asthma Report 2022 |
| 🔮 **Attack Predictor** | Exacerbation forecast 1–7 days ahead | Frey *Nature* 2005, Luo 2015, Cohen 2020 — AUC 0.78–0.93 |
| 📡 **Risk Now** | Real-time composite score (0–100) | Signal fusion + Claude reasoning |

## Live monitoring
- 🌍 **Multi-Trigger Live Monitor** — 10 trigger signals: AQI, pollen, cold air, barometric pressure, humidity, thunderstorm asthma, wildfire smoke, virus wave, mold spores, heat stress
- 📅 **Seasonal Asthma Calendar** — 14-day pre-warning before historical flare windows; hemisphere-aware
- ⌚ **Biometrics** — Simulated Apple Watch + 7-day trend, HealthKit/Health-Connect schema-compatible

## Patient safety
- 🚨 **Critical Alerts that bypass silent mode** — Web Audio + vibrate (production: iOS Critical Alerts entitlement + Android setBypassDnd)
- 🏠 **Inhaler Geofence "Virtual Shield"** — when you leave home, prompts inhaler/controller/spacer checklist + simulated Bluetooth tag check (production: Apple AirTag or Propeller Health cap)
- 🆘 **Voice SOS Companion** — Gemini Multimodal Live API, hands-free 4-4-4 inhaler protocol during attacks

## Accessibility & global reach
- 📱 **SMS Mode** — daily forecast + medication reminders via Twilio for the 2.6 billion offline people worldwide (~$8/year per user)
- 🌐 **PWA / Offline** — Service Worker, installable, works without internet once cached

## Environmental & emergency
- 🌬️ **Air Quality + Pollen** — Google Air Quality + Pollen APIs
- 🏥 **Emergency ER Locator** — closest ER, hospital, pharmacy via Google Maps Places
- 🎵 **Breath-Sync Soundscapes** — Google Lyria-generated 4-7-8 breathing audio

---

# 🛠 Tech Stack

| Layer | Choice |
|---|---|
| Backend | Go 1.20+ · Fiber v2 web framework |
| Auth | JWT (golang-jwt/jwt v5) + bcrypt — **in-memory by default**, Postgres optional |
| Database (optional) | PostgreSQL via pgx/v5 |
| AI — Clinical reasoning | Anthropic Claude Sonnet 4.5 |
| AI — Voice / Image / Audio | Google Gemini Multimodal Live, Nano Banana, Lyria |
| Maps & Env | Google Air Quality + Pollen + Maps + Places APIs · OpenWeather (optional) |
| Frontend | Vanilla HTML/CSS/JS · PWA · Service Worker · WebSocket |
| Hosting | Local or any container host (Railway, Render, Fly.io) |

---

# 🔑 API keys (all optional)

Lumen works fully without these. Add them to a `.env` file in the project root to unlock the AI-narrated experiences:

```env
# --- AI providers ---
ANTHROPIC_API_KEY=sk-ant-...                # for LungAge, Longevity, Predict, Risk narratives
GEMINI_API_KEY=AIza...                      # voice SOS, AQI image, Lyria audio

# --- Google APIs (Air Quality, Pollen, Maps, Places, Geocoding) ---
GOOGLE_MAPS_API_KEY=AIza...

# --- Optional ---
OPENWEATHER_API_KEY=...                     # multi-trigger uses real weather if set; seasonal mock otherwise
JWT_SECRET=any-long-random-string           # required — server will refuse to start without it

# --- Optional: persistent users (Postgres) ---
# DATABASE_URL=postgres://user:pass@host:5432/dbname?sslmode=disable
```

## Where to get keys

| Key | Where | Free tier? |
|---|---|---|
| `ANTHROPIC_API_KEY` | https://console.anthropic.com/ | $5 trial credit |
| `GEMINI_API_KEY` | https://aistudio.google.com/apikey | Yes (generous) |
| `GOOGLE_MAPS_API_KEY` | https://console.cloud.google.com → enable Air Quality, Pollen, Maps JavaScript, Geocoding, Places APIs | Yes (with cap) |
| `OPENWEATHER_API_KEY` | https://openweathermap.org/api | Yes (1000 calls/day) |

## Generate a random JWT secret (Windows)
```powershell
-join ((48..57) + (65..90) + (97..122) | Get-Random -Count 64 | % {[char]$_})
```

---

# 🐘 Persistent users (optional — Postgres)

If you want users to survive a server restart, point `DATABASE_URL` at any Postgres instance.

### Path A — Local Postgres on Windows
1. Download installer from https://www.postgresql.org/download/windows/
2. Run installer; set a superuser password (default port `5432`)
3. Open SQL Shell (psql), run:
   ```sql
   CREATE DATABASE asthma_care;
   \c asthma_care
   CREATE TABLE users (
     id SERIAL PRIMARY KEY,
     name TEXT NOT NULL,
     email TEXT UNIQUE NOT NULL,
     password TEXT NOT NULL,
     created_at TIMESTAMP DEFAULT now()
   );
   ```
4. Add to `.env`:
   ```env
   DATABASE_URL=postgres://postgres:YOUR_PASSWORD@127.0.0.1:5432/asthma_care?sslmode=disable
   ```

### Path B — Docker Postgres (one command)
```powershell
docker run --name lumen-pg `
  -e POSTGRES_PASSWORD=CHANGE_ME `
  -e POSTGRES_DB=asthma_care `
  -p 5432:5432 -d postgres:16

docker exec -it lumen-pg psql -U postgres -d asthma_care -c `
  "CREATE TABLE users (id SERIAL PRIMARY KEY, name TEXT NOT NULL, email TEXT UNIQUE NOT NULL, password TEXT NOT NULL, created_at TIMESTAMP DEFAULT now());"
```
```env
DATABASE_URL=postgres://postgres:CHANGE_ME@127.0.0.1:5432/asthma_care?sslmode=disable
```

### Path C — Cloud free tier
**Supabase** (https://supabase.com): new project → copy URI from Settings → Database → run the `CREATE TABLE` in SQL Editor.

**Neon** (https://neon.tech): create project → copy pooled connection string → run the `CREATE TABLE` in SQL Editor.

Both: free tier, no credit card, 2-minute setup.

---

# 📡 API endpoints

### Auth
- `POST /auth/register` — `{name, email, password}` → `{token, user}`
- `POST /auth/login` — `{email, password}` → `{token, user}`
- `GET /auth/me` — requires `Authorization: Bearer <token>`

### Environmental
- `GET /air-quality?lat=&lon=` — Google Air Quality
- `GET /pollen?lat=&lon=&days=3` — Google Pollen
- `GET /emergency/nearby?lat=&lon=&radius=&type=er|hospital|cvs`

### Clinical AI (Claude-powered)
- `POST /api/lungage/calculate` — biological lung age
- `POST /api/longevity/calculate` — DALY years-recoverable
- `POST /api/risk/now` — composite real-time risk
- `POST /api/predict/attack` — **exacerbation forecast 1–7 days ahead**
- `GET /api/biometrics/simulate?scenario=healthy|exercise|recovering|flare`

### Triggers & seasonal
- `GET /api/triggers/live?lat=&lon=&aqi=&pollen=&month=` — 10-signal fusion
- `GET /api/seasonal/calendar?lat=` — 12-month personal asthma calendar
- `POST /api/sms/preview` — daily SMS preview for non-internet users

### Generative
- `GET /api/aqi/image?city=&aqi=` — Nano Banana 3D city visualization
- `GET /api/breathsync?mood=calm|rain|ocean|forest|lofi` — Lyria 4-7-8 audio
- `GET /api/live/connect` — Gemini Multimodal Live WebSocket proxy (voice SOS)

### Misc
- `GET /tips` — clinical tip library
- `GET /config` — frontend bootstrap (returns Maps key for client)
- `GET /health` — liveness probe

---

# 🎬 Demo flow (for pitch)

1. **Sign up** with any name + email + password — your name now appears in the nav and Profile tab.
2. **Hub** — see the Inhaler Geofence banner at the top. Click "Set this as my home", then "Simulate leaving home" → red checklist appears with 4 med items.
3. **Biometrics** — click scenario pills (Healthy → Exercise → **Asthma flare**). Watch the Apple Watch card and 7-day trend update.
4. **Predict** — click "🚨 Imminent (24h)" → probability gauge fills to ~85%, **Critical Alert overlay fires** with audio alarm.
5. **Triggers** — see 10 live trigger tiles. Tap month chips (Jul, Sep, Dec) to demo seasonal shifts.
6. **Seasonal** — 12-month calendar with personal pre-warning, click any month for detail.
7. **LungAge** — drag sliders → "Calculate" → Hankinson math + Claude narrative.
8. **Longevity** — adjust profile → "Calculate" → years-recoverable visualization.
9. **Profile → SMS Mode** — enter a phone number → "Preview" shows realistic dark phone mockup with 3 daily SMS messages.

---

# 🧪 Technical highlights

- **Local-session mode** — bcrypt-hashed in-memory user store via `sync.RWMutex`. Same `Register/Login/GetMe` code path as Postgres, branches on `configuration.DB != nil`.
- **Dual-rate audio pipeline** — `live_companion.js` handles 16 kHz mic input + 24 kHz Gemini output for the voice SOS
- **Secure WebSocket proxy** — Go proxy keeps API keys server-side while streaming Gemini Live to the browser
- **Network-first PWA** — Service Worker prefers fresh data, falls back to cached UI when offline
- **Hemisphere-aware seasonal model** — automatically flips trigger windows for Southern Hemisphere users
- **Graceful AI degradation** — every clinical endpoint returns deterministic fallback narratives if Anthropic is unreachable

---

# 🚀 Deployment

The simplest production setup:
1. **App** → Railway / Render / Fly.io (Go service, $0 / month free tier)
2. **DB** → Same provider's managed Postgres or Supabase free tier (or skip entirely for ephemeral users)
3. **Env vars** → Set in the platform's dashboard (don't commit `.env`)
4. **Build** → `go build -o lumen .` then run `./lumen`
5. **Static** → `frontend/` is served directly by Fiber (`app.Static("/", "./frontend")`)

---

# 🩺 Scientific references

- Hankinson JL et al. *AJRCCM* 1999;159:179-187 — NHANES III spirometric reference values
- GOLD criteria — Global Initiative for Chronic Obstructive Lung Disease
- Global Burden of Disease 2019 — disability weights
- Global Asthma Report 2022 — epidemiology
- Frey U et al. *Nature* 2005 — peak flow predicts symptoms 2-3 days ahead
- Thamrin C et al. *Eur Respir J* 2010 — variability predicts exacerbations
- Finkelstein J & Jeong IC. *JMIR Med Inform* 2017 — 79% accuracy 7-day prediction
- Luo G et al. *AMIA* 2015 — AUC 0.86 (asthma diary + spirometry)
- Cohen T et al. *Chest* 2020 — random forest AUC 0.78

---

# 🤝 Roadmap

This is a hackathon prototype. The path to production:

1. **Tier 2 ML predictor** — XGBoost trained on UK Biobank or NHANES mortality data (target AUC > 0.85)
2. **Tier 3 personal LSTM** — per-user time-series model after 30+ days of data
3. **Native iOS + Android** — for true iOS Critical Alerts, background geofencing, and HealthKit ingestion
4. **FHIR R4 integration** — push longitudinal data to Epic/Cerner so the pulmonologist sees 365-day context at the annual visit
5. **510(k) clearance pathway** — currently positioned as wellness; Tier 2 predictor is a regulated device class

---

*Built with 🫁 for the people who never know if today's the day.*
