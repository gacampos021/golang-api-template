# User API

Example of a REST API built in Go and integrated with MongoDB, a non-relational database, focused on secure authentication and access control.

## Routes

### Users

| Method | Route        | Description          |
|--------|--------------|-----------------------|
| GET    | `/users`     | List all users        |
| GET    | `/users/:id` | Get a user by ID      |
| POST   | `/users`     | Create a new user     |
| POST   | `/users/:id` | Update a user         |
| DELETE | `/users/:id` | Delete a user         |

#### Create user (`POST /users`)

**Required fields:**
- `user`
- `email`
- `password` — received already encrypted and stored as such in the database

**Optional fields:**
- `age`
- `name`

**Auto-generated:**
- `_id`

### Auth

| Method | Route         | Description     |
|--------|---------------|------------------|
| POST   | `/auth/login` | Authenticate user |

#### Login (`POST /auth/login`)

**Required fields:**
- `email`
- `password` — the API consumer is responsible for encrypting the password before sending it

#### Middleware

Protected routes validate the token/session generated at login before granting access.
