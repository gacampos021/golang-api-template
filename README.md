# User API

Example of a REST API built in Go and integrated with MongoDB, a non-relational database, focused on secure authentication and access control.

## Running

Create a `.env` file in the project root:

```
URI_MONGO=mongodb+srv://...
JWT_SECRET=a-long-random-string
```

Optional: `PORT` (default `8080`) and `MONGO_DATABASE` (default `users`).

```
go run ./cmd/api
```

## Project structure

```
cmd/api/main.go        wires everything together and starts the server
internal/config/       loads environment variables
internal/database/     MongoDB connection
internal/models/       database documents
internal/dto/          request and response bodies
internal/repository/   MongoDB queries
internal/service/      business rules
internal/handler/      HTTP handlers
internal/middleware/   JWT authentication
internal/routes/       route registration
pkg/token/             JWT generation and validation
```

## Routes

### Users

| Method | Route        | Auth | Description      |
|--------|--------------|------|------------------|
| POST   | `/users`     | no   | Create a new user |
| GET    | `/users`     | yes  | List all users   |
| GET    | `/users/:id` | yes  | Get a user by ID |
| POST   | `/users/:id` | yes  | Update a user    |
| DELETE | `/users/:id` | yes  | Delete a user    |

#### Create user (`POST /users`)

**Required fields:**
- `user`
- `email`
- `password` — sent in plain text (over HTTPS) and hashed with bcrypt by the server before being stored

**Optional fields:**
- `name`
- `age`

**Auto-generated:**
- `id`

Returns `409` if the email or username already exists.

#### Update user (`POST /users/:id`)

Accepts `name` and/or `age`. Only the fields sent are changed.

Responses never include the password.

### Auth

| Method | Route    | Description       |
|--------|----------|-------------------|
| POST   | `/login` | Authenticate user |

#### Login (`POST /login`)

**Required fields:**
- `email`
- `password` — plain text (over HTTPS); the server compares it against the stored bcrypt hash

Returns a JWT valid for 24 hours:

```json
{ "token": "eyJhbGci...", "user": "email@example.com" }
```

#### Middleware

Protected routes require the header:

```
Authorization: Bearer <token>
```

Missing or invalid tokens return `401`.

## Errors

Errors are returned as `{ "error": "message" }`:

| Status | When |
|--------|------|
| 400 | Invalid JSON, missing fields or invalid ID |
| 401 | Invalid credentials or token |
| 404 | User not found |
| 409 | Email or username already exists |
| 500 | Unexpected error |
