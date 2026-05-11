# LineDog

Local development environment for the LineDog MVP.

## Prerequisites

- Go 1.26+
- Node.js 24+
- Docker Desktop

## Setup

```powershell
Copy-Item .env.example .env
$env:DOCKER_CONFIG="D:\code\devapps\LineDog\.docker"
docker compose up -d postgres
.\scripts\start-backend.cmd
```

In another shell:

```powershell
Set-Location .\frontend
npm.cmd install
Set-Location ..
.\scripts\start-frontend.cmd
```

Backend health check: <http://localhost:8080/healthz>

Frontend dev server: <http://localhost:5173>

All project cache/data paths are configured under this repository:

- PostgreSQL data: `.data/postgres`
- Docker CLI config: `.docker`
- npm cache: `.npm-cache`
- Go build cache: `.go-cache`
