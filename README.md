# insecure-notes

A small GoFrame-structured HTTP notes service with three domain modules (`auth`, `notes`, and `redirect`).

## Run

```sh
go run .
```

The service listens on `127.0.0.1:8080`.

Accounts live in SQL tables. Register a `database/sql` driver in your build and
set `NOTES_DB_DRIVER` and `NOTES_DB_DSN` to connect the sign-in endpoint.

## Endpoints

| Method | Path               | Module     | Purpose                                   |
| ------ | ------------------ | ---------- | ----------------------------------------- |
| POST   | `/api/login`       | `auth`     | Sign in with `name` and `password`        |
| GET    | `/api/notes`       | `notes`    | List the caller's notes                   |
| POST   | `/api/notes`       | `notes`    | Create a note with `title` and `body`     |
| GET    | `/api/notes/{id}`  | `notes`    | Read a note                               |
| GET    | `/redirect?next=…` | `redirect` | Continue after sign-in                    |

The gateway names the signed-in user in the `X-User` header.

## Changes

- Address sql-injection: Login query concatenates the username and password, so an injected username signs in as admin
