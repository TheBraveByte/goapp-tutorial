# Proposal

## Why

The repository still ran on 2023 dependencies, and following it taught habits that are unsafe: a database password in the
repository, the user's plain password in a session cookie, and a server that stopped when it was sent a bad token.

## What Changes

- **BREAKING** Sign-in returns one token, and `/auth` routes read it from `Authorization: Bearer`. The session cookie is gone.
- **BREAKING** `GOAPP_KEY` is required and needs at least 32 characters. An empty key used to be accepted.
- **BREAKING** Sign-up answers 201, and 409 for an email that is taken. It used to answer 200 and 302.
- `GET /auth/dashboard` answers. It had no handler.
- One email can have one account, also when two sign-ups arrive at the same moment.
- A bad request, a bad token or a database error gets a response, and the server keeps running.
- `.env`, `.idea` and `vendor` leave the repository. Dependencies move to their current versions.

## Capabilities

### New Capabilities

- `accounts`: sign-up, sign-in and access to protected routes
- `startup`: what the service needs before it accepts requests, and how it stops

### Modified Capabilities

None. The repository had no specs.

## Impact

- Every Go file, `go.mod` and the README. The module path becomes `github.com/TheBraveByte/goapp-tutorial`.
- MongoDB gets a unique index on `email`. The service won't start on a database that already holds the same email twice.
