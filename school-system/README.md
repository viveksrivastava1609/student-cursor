# School System Web App

Full-stack school management starter app:

- **Backend:** Go + Gin
- **Frontend:** React + Vite
- **Data handled:** Student personal info + subject marks
- **Dashboard:** Class-wise summary (count, average, topper)
- **Variable manager:** `.env` based configuration for BE and FE

## Project Structure

```text
school-system/
  backend/
  frontend/
```

## Backend Setup (Go + Gin)

1. Copy env template:
   - `cp backend/.env.example backend/.env`
2. Install dependencies:
   - `cd backend && go mod tidy`
3. Run server:
   - `go run ./cmd/server`

Backend runs on `http://localhost:8080`.

### Backend Environment Variables

| Variable | Default | Description |
|---|---|---|
| `APP_PORT` | `8080` | Gin server port |
| `CLIENT_URL` | `http://localhost:5173` | Allowed frontend origin for CORS |

## Frontend Setup (React)

1. Copy env template:
   - `cp frontend/.env.example frontend/.env`
2. Install dependencies:
   - `cd frontend && npm install`
3. Run app:
   - `npm run dev`

Frontend runs on `http://localhost:5173`.

### Frontend Environment Variables

| Variable | Default | Description |
|---|---|---|
| `VITE_API_BASE_URL` | `http://localhost:8080` | Backend API base URL |

## API Endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/health` | Health check |
| `GET` | `/api/students` | List all students |
| `POST` | `/api/students` | Add student |
| `PUT` | `/api/students/:id` | Update student |
| `DELETE` | `/api/students/:id` | Delete student |
| `GET` | `/api/dashboard/class-summary` | Class-wise dashboard metrics |

## Notes

- Repository is currently in-memory for fast development.
- You can later replace repository implementation with PostgreSQL/MySQL while keeping handlers unchanged.
