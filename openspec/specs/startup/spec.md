# startup Specification

## Purpose

Makes a wrong setup visible before the service accepts requests, and lets open requests finish when it stops.

## Requirements

### Requirement: Required settings
The service SHALL refuse to start without `MONGODB_URI`, or without a `GOAPP_KEY` of at least 32 characters.

#### Scenario: Setting is missing
- **WHEN** one of them is missing, or the key is too short
- **THEN** the service exits with an error that names the setting

### Requirement: Optional settings file
The service SHALL read `.env` when it exists, and variables that are already set SHALL win over it.

#### Scenario: No file
- **WHEN** there is no `.env` and the variables are set
- **THEN** the service starts

### Requirement: Database at start
The service SHALL reach MongoDB before it accepts requests.

#### Scenario: Database is unreachable
- **WHEN** MongoDB doesn't answer
- **THEN** the service exits with an error

### Requirement: Clean stop
The service SHALL give open requests up to 10 seconds to finish when it is told to stop.

#### Scenario: Stop during a request
- **WHEN** the service receives SIGINT or SIGTERM while it handles a request
- **THEN** it takes no new requests, and exits when the open one ends or 10 seconds have passed
