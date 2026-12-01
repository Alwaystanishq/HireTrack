# HireTrack

HireTrack is a personal job-application tracker. Create an account, add roles to a visual pipeline, and keep each application's details and progress up to date.

## Features

- Sign up and log in with email and password authentication
- Store each user's applications separately
- Add and edit a company, role, application date, and status
- Organize applications in Applied, Interview, Offer, and Closed columns
- Move applications by drag and drop or with the stage selector
- Set an application status to rejected or withdrawn

## Tech stack

- **Frontend:** React 19, Vite, and CSS
- **Backend:** Go 1.27, Gin, and JWT authentication
- **Database:** MongoDB
- **Security:** bcrypt password hashing

## Prerequisites

- Go 1.27 or later
- Node.js 20 or later
- A running MongoDB instance (local or hosted)

## Run locally

Start MongoDB first, then run the backend and frontend in separate terminals.

### 1. Configure and start the backend

```bash
cd Backend
cp .env.example .env
```

Update `Backend/.env` with your MongoDB connection string and a long, random `JWT_SECRET`:

```env
MONGODB_URI=mongodb://localhost:27017
JWT_SECRET=replace-with-a-long-random-secret
PORT=5000
```

Then start the API:

```bash
go run ./cmd/server
```

The API is available at `http://localhost:5000`. If `PORT` is omitted, the server uses `8080`; in that case, update the frontend proxy or set `PORT=5000` as shown above.

### 2. Start the frontend

```bash
cd Frontend
npm install
npm run dev
```

Open the Vite URL printed in the terminal, normally `http://localhost:5173`. In development, requests to `/api` are proxied to `http://localhost:5000`.

## Environment variables

| Variable | Required | Description |
| --- | --- | --- |
| `MONGODB_URI` | Yes | MongoDB connection string. The app uses the `hiretrack` database. |
| `JWT_SECRET` | Yes | Secret used to sign 24-hour JWTs. Use a strong, private value. |
| `PORT` | No | API port; defaults to `8080`. Use `5000` for the included Vite development proxy. |
| `VITE_API_URL` | No | API base URL for the frontend. Defaults to `/api`. Set this when deploying the frontend and API separately. |

## API

Authentication endpoints return a JWT. All application endpoints require an `Authorization: Bearer <token>` header.

| Method | Endpoint | Description |
| --- | --- | --- |
| `POST` | `/auth/signup` | Create an account (passwords must be at least 8 characters). |
| `POST` | `/auth/login` | Log in and receive a JWT. |
| `POST` | `/applications` | Create an application. |
| `GET` | `/applications` | List the signed-in user's applications. |
| `PUT` | `/applications/:id` | Update an application's details. |
| `PATCH` | `/applications/:id/status` | Update an application's status. |

Valid statuses are `applied`, `interview`, `offer`, `rejected`, and `withdrawn`.

## Production build

```bash
cd Frontend
npm run build
```

The production frontend is written to `Frontend/dist`. Configure `VITE_API_URL` with the public API URL when the frontend is not served behind a reverse proxy that maps `/api` to the Go server.
