# Design

## Context

The article names the folders `cmd/web`, `driver`, `handlers` and `modules`, and walks through `Connection`, `GoAppDB`,
`InsertUser`, `Hash` and `Verify`. A reader comes here to find them.

## Goals / Non-Goals

**Goals:** keep that layout, make each package testable without a database, and remove what is unsafe.

**Non-Goals:** refresh tokens, sign-out, rate limits and email confirmation.

## Decisions

- **A bearer token instead of a session cookie.** This is an API, and the cookie held the plain password. The alternative
  was a cookie with only the token, which also needs protection against cross-site requests.
- **A unique index instead of a lookup before the insert.** Between a lookup and an insert, a second sign-up can pass.
- **Dependencies are passed in.** The packages shared an empty global config, so logging an error crashed with a nil
  pointer. Handlers now receive the database and the tokens, and the tests give them a database in memory.
- **Packages return errors, and only `main` exits.** `log.Fatal` in a package stopped the server for every user.
- **The same answer for an unknown email and a wrong password.** Sign-up still shows whether an email is taken.

## Risks / Trade-offs

- A token can't be revoked before its 24 hours end. Sign-out would need a store of revoked tokens.
- The old `.env` stays in the Git history, so its password has to be changed in MongoDB Atlas.
