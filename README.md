# goapp-tutorial

[![CI](https://github.com/TheBraveByte/goapp-tutorial/actions/workflows/ci.yml/badge.svg)](https://github.com/TheBraveByte/goapp-tutorial/actions/workflows/ci.yml)

A small API in Go with sign-up, sign-in and a protected route, built with Gin and MongoDB. It goes with my 2023 article
[Creating a scalable API with Go, Gin and MongoDB Atlas](https://ayaacodes.hashnode.dev/creating-a-scalable-api-with-go-gin-and-mongodb-atlas).

I rewrote the code in December 2026. The folders and main names are the ones in the article. The code inside them is newer.

## Run it

You need Go 1.27 and a MongoDB database, on your machine or on Atlas.

```sh
cp .env.example .env    # then fill in GOAPP_KEY
go run ./cmd/web
```

```sh
curl localhost:8080/sign-up -d '{"name":"Ada","email":"ada@example.com","password":"correct horse"}'
curl localhost:8080/sign-in -d '{"email":"ada@example.com","password":"correct horse"}'
curl localhost:8080/auth/dashboard -H "Authorization: Bearer <token>"
```

| Route | What it does |
|---|---|
| `GET /` | Says hello |
| `POST /sign-up` | Creates an account |
| `POST /sign-in` | Returns a token that lasts 24 hours |
| `GET /auth/dashboard` | Needs the token |

## Where things are

| Folder | What it holds |
|---|---|
| `cmd/web` | Startup, routes and the token check |
| `driver` | The MongoDB connection |
| `handlers` | One function for each route |
| `modules/auth` | Signs and checks tokens |
| `modules/config` | Reads the settings |
| `modules/database` | The interface the handlers use, with the MongoDB code in `query` |
| `modules/encrypt` | Hashes and checks passwords |
| `modules/model` | The user |

What the service promises is written down in [openspec/specs](openspec/specs), and the reasons for the rewrite are in
[openspec/changes/archive](openspec/changes/archive).

## Test it

```sh
go test ./...
MONGODB_TEST_URI=mongodb://localhost:27017 go test ./...    # with the database test
```

It is a tutorial. Before real use it would need rate limits, email confirmation and a way to sign out.
