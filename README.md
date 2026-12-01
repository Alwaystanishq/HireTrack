# HireTrack

Job application tracker with a Go/Gin API, MongoDB, and a Vite + React frontend.

## Requirements

- Go 1.27+
- Node.js 20+
- MongoDB

## Start the backend

Create `Backend/.env` from `Backend/.env.example` and set a strong `JWT_SECRET`.

```bash
cd Backend
go mod tidy
go run ./cmd/server
```

The API runs at `http://localhost:5000`.

## Start the frontend

```bash
cd Frontend
npm install
npm run dev
```

Open the local URL shown by Vite, normally `http://localhost:5173`. During development, Vite sends API requests to `http://localhost:5000`.

## API endpoints

- `POST /auth/signup`
- `POST /auth/login`
- `POST /applications`
- `GET /applications`
- `PUT /applications/:id`
- `PATCH /applications/:id/status`
