# issuetime

Zeiterfassung für GitHub-Issues. Du gibst deinen GitHub-Usernamen ein, wählst ein Repo,
startest und stoppst pro Issue einen Timer, und am Ende schreibt die App einen Zeitnachweis
als `docs/zeitnachweis.md` direkt in das Repo. Derselbe Nachweis ist auch als PDF herunterladbar.

![Übersicht mit Zeit pro Issue, pro Tag und allen Sessions](docs/screenshot.png)

## Funktionen

- Repos eines Users mit Beschreibung und Anzahl offener Issues (private Repos, wenn der Token dir gehört)
- Issues mit Labels, Assignee, Filter offen/geschlossen/alle
- Start/Stopp pro Issue. Es läuft immer nur **ein** Timer: Startest du ein anderes Issue, wird der laufende gestoppt
- Laufender Timer immer oben sichtbar, mit Notizfeld. Er überlebt einen Reload, weil die Startzeit in Postgres liegt
- Übersicht pro Repo: Gesamtzeit, Zeit pro Issue, Zeit pro Tag (Sessions über Mitternacht werden aufgeteilt)
- Sessions nachträglich korrigieren oder löschen
- Export: Markdown-Commit über die GitHub Contents API (`docs: update time report`) und PDF-Download

## Setup

### 1. GitHub-Token anlegen

Öffentliche Repos und Issues lassen sich auch ohne Token lesen, aber dann gilt ein Limit von 60 Anfragen pro Stunde.
Für private Repos und für den Commit brauchst du einen **Fine-grained Personal Access Token**:

1. <https://github.com/settings/personal-access-tokens/new>
2. *Repository access*: die Repos, für die du Zeit erfassen willst (oder *All repositories*)
3. *Permissions → Repository permissions*:
   - **Contents**: Read and write
   - **Issues**: Read-only
   - (Metadata: Read-only wird automatisch gesetzt)
4. Token erzeugen und kopieren

### 2. `.env` anlegen

```bash
cp .env.example .env
# GITHUB_TOKEN=github_pat_... eintragen
```

`.env` steht in `.gitignore` und `.dockerignore`. Der Token bleibt im Backend und erreicht nie den Browser.

| Variable | Standard | Bedeutung |
|---|---|---|
| `GITHUB_TOKEN` | leer | Fine-grained PAT (siehe oben) |
| `TZ` | `Europe/Vienna` | Zeitzone für Tagessummen und den Nachweis |
| `REPORT_PATH` | `docs/zeitnachweis.md` | Standardpfad des Nachweises (im UI änderbar) |

### 3. Starten

```bash
docker compose up --build
```

Danach läuft die App auf <http://localhost:8080>. Die Zeiten liegen im Docker-Volume `dbdata` und
bleiben bei `docker compose down` erhalten. Erst `docker compose down -v` löscht sie.

## Architektur

```
Browser (Vue 3 + TS + Tailwind)
   │  fetch /api/...
   ▼
Go-Server (net/http, :8080) ── liefert auch die gebauten Frontend-Dateien aus
   │                │
   │ pgx            │ HTTPS + Token, GET-Antworten 60 s gecacht
   ▼                ▼
PostgreSQL       GitHub REST API
```

```
backend/
  main.go               Konfiguration, Routen
  handlers.go           Repos/Issues, Fehler → HTTP-Status
  timer.go              Timer starten/stoppen, Sessions bearbeiten
  export.go             Statistik, Markdown-Commit, PDF
  internal/github/      REST-Client mit Cache und Contents-API
  internal/store/       Postgres-Zugriff, eingebettete SQL-Migrationen
  internal/report/      Zeitberechnung, Markdown- und PDF-Erzeugung (+ Tests)
frontend/src/
  views/                User → Repos → Issues → Übersicht
  components/TimerBar   laufender Timer
Dockerfile              Node baut das Frontend → Go baut das Binary → Alpine-Image (~35 MB)
```

**Datenbank** (`backend/internal/store/migrations/001_init.sql`): `users`, `repos`, `time_entries`
(`issue_number`, `started_at`, `ended_at`, `note`). Ein laufender Timer ist ein Eintrag mit
`ended_at IS NULL`. Ein partieller Unique-Index sorgt dafür, dass es davon höchstens einen gibt.

**API**

| Methode | Pfad | |
|---|---|---|
| GET | `/api/users/{user}/repos` | Repos |
| GET | `/api/repos/{owner}/{repo}/issues?state=open\|closed\|all` | Issues (ohne Pull Requests) |
| GET | `/api/timer` | laufender Timer oder `null` |
| POST | `/api/timer/start` | `{owner, repo, issue_number, issue_title}` |
| POST | `/api/timer/stop` | `{note}` |
| GET | `/api/repos/{owner}/{repo}/entries` | alle Sessions |
| PATCH / DELETE | `/api/entries/{id}` | Session korrigieren / löschen |
| GET | `/api/repos/{owner}/{repo}/stats` | Summen pro Issue und Tag |
| POST | `/api/repos/{owner}/{repo}/report` | `{path?}`: Nachweis committen |
| GET | `/api/repos/{owner}/{repo}/report.pdf` | PDF |

## Entwicklung

```bash
cd backend && go test ./...          # Tests für Zeitberechnung, Export, GitHub-Commit
docker compose up db -d              # nur Postgres (dafür in docker-compose.yml "ports: [5432:5432]" ergänzen)
cd frontend && npm run dev           # Vite mit Proxy auf :8080
```

## Grenzen

- Ein Token, ein Nutzer, kein Login. Die App ist für den lokalen Einsatz gedacht.
- Committen geht nur in Repos, auf die der Token Schreibrechte hat.
- Pro Repo werden höchstens 1000 Issues geladen.
- Laufende Sessions erscheinen erst nach dem Stoppen in Übersicht und Nachweis.
