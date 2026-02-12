# Deployment Guide 🚀

## Prerequisites
- Docker Engine installed
- Docker Compose installed
- Gemini API Key

## 1. Environment Setup

Create a `.env` file in the `backend` directory:

```env
APP_ENV=production
# Postgres Configuration (Matches docker-compose.prod.yml defaults)
DB_DRIVER=postgres
DB_HOST=db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=production_secret_password
DB_NAME=examprep
DB_SSLMODE=disable

# Secrets
JWT_SECRET=your_secure_random_secret
GEMINI_API_KEY=your_gemini_api_key
CORS_ALLOWED_ORIGINS=*
```

## 2. Build & Run (Docker)

Run the following command in the `backend` directory:

```bash
docker-compose -f docker-compose.prod.yml up -d --build
```

This will:
1. Start a PostgreSQL 15 container (`db`).
2. Build and start the Go backend (`api`).
3. Automatically link them via the internal Docker network.

## 3. Verification

Check if the container is running:

```bash
docker ps
```

View logs:
```bash
docker logs -f examprep-api
```

## 4. Frontend Deployment

For the frontend (Vanilla JS):
1. Configure `api/api-config.js` to point to your production backend URL.
2. Serve the root directory using any static host (Nginx, Apache, Vercel, Netlify).

**Vercel Example:**
- Root Directory: `.`
- Build Command: `None` (Static site)
- Output Directory: `.`
