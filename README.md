# issuetime

Time tracking for GitHub issues. Enter your GitHub username, pick a repo, start and stop a
timer per issue, and at the end the app writes a time report as `docs/zeitnachweis.md`
straight into the repo. The same report can also be downloaded as a PDF.

![Overview with time per issue, per day and all sessions](docs/screenshot.png)

## Features

- A user's repos with description and number of open issues (private repos too if the token is yours); forks are marked
- Filter your repo list, or search all of GitHub for repos
- Issues and pull requests with labels, assignee and an open/closed/all filter
- Start/stop per issue. Only **one** timer runs at a time: starting another issue stops the running one
- The running timer is always visible at the top, with a note field. It survives a reload because the start time is stored in Postgres
- Overview per repo: total time, time per issue, time per day (sessions crossing midnight are split)
- Correct or delete sessions afterwards
- Export: Markdown commit via the GitHub Contents API (`docs: update time report`) and PDF download

## Setup

### 1. Create a GitHub token

You should create a token before the first start. Without one the app still works for public repos,
but GitHub then allows only 60 requests per hour (about 10 searches per minute), you cannot see your
private repos, and the report cannot be committed.

**Direct link: [Create a fine-grained token on GitHub](https://github.com/settings/personal-access-tokens/new)**
(or: GitHub → your avatar → *Settings* → *Developer settings* → *Personal access tokens* → *Fine-grained tokens* → *Generate new token*)

1. **Token name**: e.g. `issuetime`
2. **Expiration**: pick a date (when it expires, create a new token and replace it in `.env`)
3. **Repository access**: *Only select repositories* (the repos you want to track time for) or *All repositories*
4. **Permissions → Repository permissions**:
   - **Contents**: Read and write (needed to commit the report)
   - **Issues**: Read-only
   - **Pull requests**: Read-only
   - (Metadata: Read-only is set automatically)
5. Click **Generate token** and copy it right away. GitHub shows it only once; it starts with `github_pat_`.

More about tokens: [GitHub docs: Managing your personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)

### 2. Put the token into `.env`

```bash
cp .env.example .env
```

Open `.env` and paste the token after `GITHUB_TOKEN=`:

```
GITHUB_TOKEN=github_pat_...
```

If the app is already running, restart it with `docker compose up --build` so it picks up the token.

`.env` is listed in `.gitignore` and `.dockerignore`. The token stays in the backend and never reaches the browser.

| Variable | Default | Meaning |
|---|---|---|
| `GITHUB_TOKEN` | empty | Fine-grained PAT (see above) |
| `TZ` | `Europe/Vienna` | Time zone for daily totals and the report |
| `REPORT_PATH` | `docs/zeitnachweis.md` | Default path of the report (can be changed in the UI) |

### 3. Run

```bash
docker compose up --build
```

The app then runs at <http://localhost:8080>. The tracked times live in the Docker volume `dbdata`
and survive `docker compose down`. Only `docker compose down -v` deletes them.

## Architecture

```
Browser (Vue 3 + TS + Tailwind)
   │  fetch /api/...
   ▼
Go server (net/http, :8080) ── also serves the built frontend files
   │                │
   │ pgx            │ HTTPS + token, GET responses cached for 60 s
   ▼                ▼
PostgreSQL       GitHub REST API
```

```
backend/
  main.go               configuration, routes
  handlers.go           repos/issues/search, errors → HTTP status
  timer.go              start/stop the timer, edit sessions
  export.go             stats, Markdown commit, PDF
  internal/github/      REST client with cache and Contents API
  internal/store/       Postgres access, embedded SQL migrations
  internal/report/      time calculation, Markdown and PDF generation (+ tests)
frontend/src/
  views/                user → repos → issues → overview
  components/TimerBar   running timer
Dockerfile              Node builds the frontend → Go builds the binary → Alpine image (~35 MB)
```

**Database** (`backend/internal/store/migrations/001_init.sql`): `users`, `repos`, `time_entries`
(`issue_number`, `started_at`, `ended_at`, `note`). A running timer is an entry with
`ended_at IS NULL`. A partial unique index makes sure there is at most one of them.

**API**

| Method | Path | |
|---|---|---|
| GET | `/api/users/{user}/repos` | repos |
| GET | `/api/search/repos?q=...` | search all of GitHub (first 50 hits) |
| GET | `/api/repos/{owner}/{repo}/issues?state=open\|closed\|all` | issues and pull requests |
| GET | `/api/timer` | running timer or `null` |
| POST | `/api/timer/start` | `{owner, repo, issue_number, issue_title}` |
| POST | `/api/timer/stop` | `{note}` |
| GET | `/api/repos/{owner}/{repo}/entries` | all sessions |
| PATCH / DELETE | `/api/entries/{id}` | correct / delete a session |
| GET | `/api/repos/{owner}/{repo}/stats` | totals per issue and day |
| POST | `/api/repos/{owner}/{repo}/report` | `{path?}`: commit the report |
| GET | `/api/repos/{owner}/{repo}/report.pdf` | PDF |

## Development

```bash
cd backend && go test ./...          # tests for time calculation, export, GitHub client
docker compose up db -d              # Postgres only (add "ports: [5432:5432]" in docker-compose.yml)
cd frontend && npm run dev           # Vite with a proxy to :8080
```

## Limitations

- One token, one user, no login. The app is meant to run locally.
- Committing only works in repos the token has write access to.
- At most 1000 issues are loaded per repo.
- GitHub search returns only the first 50 hits and allows about 10 searches per minute without a token.
- Running sessions only appear in the overview and report after they are stopped.
