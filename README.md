
# Reddit Clone

[![CI/CD](https://github.com/StepanIlyushin/reddit_clone/actions/workflows/ci.yml/badge.svg)](https://github.com/StepanIlyushin/reddit_clone/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Reddit-like web application backend written in Go.

My goal in this project was to implement the backend, database layer, testing, containerization, and CI/CD pipeline for a pre-built frontend. The frontend (`static/`) is taken from the open [VK Education Go course repository](https://gitlab.com/vk-golang/lectures/-/tree/master/seminars?ref_type=heads).

## Tech Stack

- **Language:** Go (`net/http`)
- **Database:** PostgreSQL
- **Authentication:** JWT (JSON Web Tokens)
- **Containerization:** Docker, Docker Compose
- **CI/CD:** GitHub Actions (`ubuntu-latest` for CI, self-hosted runner for CD)

## Features

- User registration and login with JWT authentication
- Create, view (all, by category, by user), and delete posts
- Add and delete comments on posts
- Upvote, downvote, and remove votes on posts
- Auth and request logging middleware
- Integration tests running against a PostgreSQL instance
- CI/CD pipeline (tests, Docker image build check, and auto-deploy on `main`)

## Screenshots

<details>
<summary>Click to view screenshots</summary>

### Main Feed
![Main feed](docs/main-page.png)

### Post & Comments
![Comment creation](docs/post-page.png)

</details>

## Project Structure

```text
.
├── .github/workflows/
│   └── ci.yml                 # GitHub Actions CI/CD pipeline
├── api/
│   └── openapi.yaml           # OpenAPI specification (in Russian)
├── cmd/redditclone/
│   └── main.go                # Application entry point
├── internal/
│   ├── handler/               # HTTP handlers and integration tests
│   ├── httputil/              # HTTP response helper
│   ├── middleware/            # Auth and logging middleware
│   ├── post/                  # Post domain models
│   ├── storage/postgres/      # PostgreSQL repositories (users, posts, comments, votes)
│   └── user/                  # User domain models
├── migrations/
│   └── 00001_init.sql         # Initial database schema
├── static/                    # Pre-built frontend (HTML, CSS, JS)
├── .env.example               # Example environment variables
├── Dockerfile
└── docker-compose.yml

```

## API Specification

The full API contract is available in [`api/openapi.yaml`](api/openapi.yaml).

*Note: the API contract descriptions are written in Russian.*

## Quick Start

### Prerequisites

* Docker and Docker Compose

### Run Locally

1. Clone the repository:
```bash
git clone https://github.com/StepanIlyushin/reddit_clone.git
cd reddit_clone

```


2. Create a `.env` file from the example and fill in your values:
```bash
cp .env.example .env

```


3. Build and start the application and PostgreSQL:
```bash
docker compose up -d --build

```


4. Open the app in your browser at `http://localhost:8080`.

To stop the containers:

```bash
docker compose down

```

## Running Tests

Integration tests run against PostgreSQL. Make sure your database is running and environment variables are configured, then execute:

```bash
go test -v ./...

```

## CI/CD Pipeline

The workflow in [`.github/workflows/ci.yml`](.github/workflows/ci.yml) consists of two jobs:

* **`build` (CI):** Runs on every push and pull request using `ubuntu-latest` with a PostgreSQL service container. Executes `go test -v ./...` and verifies the Docker image build (`docker build .`).
* **`deploy` (CD):** Runs only on pushes to `main` after `build` succeeds. Uses a `self-hosted` runner to deploy the updated containers via `docker compose up -d --build`.

## Observability Experiment (Separate Branch)

> [!NOTE]
> The [`monitoring`](https://github.com/StepanIlyushin/reddit_clone/tree/feat/monitoring) branch is based on an earlier in-memory version of the application and is kept separately from `main`.

It includes a pre-configured observability stack (`observability_stack/`) with **Docker Compose**, where I implemented basic metrics collection to explore how application monitoring works:

- **Metrics:** VictoriaMetrics
- **Logs:** VictoriaLogs
- **Visualization:** Grafana

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
