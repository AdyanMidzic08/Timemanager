# issuetime

Time tracking for GitHub issues. Enter your GitHub username, pick a repo, start and stop a
timer per issue, and at the end the app writes a time report as `docs/zeitnachweis.md`
straight into the repo. The same report can also be downloaded as a PDF.

![Overview with time per issue, per day and all sessions](docs/screenshot.png)

## Features

- A user's repos with description and number of open issues (private repos too if the token is yours); forks are marked
- Filter your repo list, or search all of GitHub for repos
- Repos of your organizations (e.g. your school's ITP organization), one click away on your repo list
- Issues and pull requests with labels, assignee and an open/closed/all filter
- Start/stop per issue. Only **one** timer runs at a time: starting another issue stops the running one
- The running timer is always visible at the top, with a note field. It survives a reload because the start time is stored in Postgres
- Overview per repo: total time, time per issue, time per day (sessions crossing midnight are split)
- Correct or delete sessions afterwards
- Export: Markdown commit via the GitHub Contents API (`docs: update time report`) and PDF download

## Setup

### 1. Create a GitHub token

Public repos and issues can be read without a token, but then GitHub allows only 60 requests per hour.
For private repos and for the commit you need a **fine-grained personal access token**:

1. <https://github.com/settings/personal-access-tokens/new>
2. *Repository access*: the repos you want to track time for (or *All repositories*)
3. *Permissions → Repository permissions*:
   - **Contents**: Read and write
   - **Issues**: Read-only
   - (Metadata: Read-only is set automatically)
4. Generate the token and copy it

### 2. Create `.env`

```bash
cp .env.example .env
# set GITHUB_TOKEN=github_pat_...
```

`.env` is listed in `.gitignore` and `.dockerignore`. The token stays in the backend and never reaches the browser.

| Variable | Default | Meaning |
|---|---|---|
| `GITHUB_TOKEN` | empty | Fine-grained PAT (see above) |
| `TZ` | `Europe/Vienna` | Time zone for daily totals and the report |
| `REPORT_PATH` | `docs/zeitnachweis.md` | Default path of the report (can be changed in the UI) |

#### Repos in organizations (e.g. a school organization)

A fine-grained token belongs to exactly one owner, either you or one organization, so it cannot see
your own private repos and an organization's private repos at the same time. To see both, use a
classic token instead:

- **Direct link: [Create a classic token with the right scopes](https://github.com/settings/tokens/new?scopes=repo,read:org&description=issuetime)**
  (`repo` and `read:org` are already ticked; pick an expiration and click *Generate token*)
- If the organization uses SAML single sign-on, click *Configure SSO* next to the token and authorize it for the organization.

Your organizations then show up as buttons on your repo list.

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
| GET | `/api/orgs` | organizations of the token owner |
| GET | `/api/orgs/{org}/repos` | repos of an organization |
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
