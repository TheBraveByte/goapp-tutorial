# accounts Specification

## Purpose

Lets a person register with an email and a password, sign in, and reach the routes that need an account.

## Requirements

### Requirement: Sign-up
The service SHALL create an account from a name, a valid email and a password of 8 characters to 72 bytes.

#### Scenario: New account
- **WHEN** the request is valid and the email is free
- **THEN** the service answers 201 with the account's ID

#### Scenario: Invalid details
- **WHEN** the name is missing, the email is invalid, or the password is too short or too long
- **THEN** the service answers 400 and creates nothing

### Requirement: One account for an email
The service SHALL allow one account for each email, without regard to letter case.

#### Scenario: Email is taken
- **WHEN** someone signs up with an email that has an account
- **THEN** the service answers 409 and the first account stays as it was

#### Scenario: Two sign-ups at once
- **WHEN** two sign-ups with the same new email arrive at the same moment
- **THEN** one gets 201 and the other gets 409

### Requirement: Password storage
The service SHALL store a password only as a hash, and MUST NOT return it or the hash in a response.

#### Scenario: Stored account
- **WHEN** an account is created
- **THEN** the database holds a hash and not the password

### Requirement: Sign-in
The service SHALL return a token that is valid for 24 hours when the email and password match an account.

#### Scenario: Right details
- **WHEN** the email and password match
- **THEN** the service answers 200 with a token

#### Scenario: Wrong details
- **WHEN** the email has no account or the password is wrong
- **THEN** the service answers 401 with the same message in both cases

### Requirement: Protected routes
The service SHALL answer routes under `/auth` only for a valid token in the `Authorization: Bearer` header.

#### Scenario: Valid token
- **WHEN** `GET /auth/dashboard` carries a token from sign-in
- **THEN** the service answers 200 with the account's email

#### Scenario: Missing or invalid token
- **WHEN** the token is missing, expired, changed or signed with another key
- **THEN** the service answers 401 and keeps running

### Requirement: Internal errors
The service SHALL answer 500 without the cause when something fails on its side, and SHALL log the cause.

#### Scenario: Database is unreachable
- **WHEN** the database fails during a request
- **THEN** the response has a general message and the log has the error
