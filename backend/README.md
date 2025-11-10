# Backend Service

This Go backend handles REST APIs, broker consumption, database interactions, and email sending.

## Project Structure
```
.
├── Dockerfile           # Docker image definition
├── README.md            # Project documentation
├── go.mod               # Go module definition
├── go.sum               # Go module checksums
├── internal             # Application code
│   ├── api              # REST API layer
│   │   ├── handlers.go  # HTTP handlers
│   │   └── routes.go    # Route definitions
│   ├── broker           # Message broker integration
│   │   └── subscriber.go# Broker consumer logic
│   ├── config           # Configuration loader
│   │   └── config.go    # Env/config parsing
│   ├── db               # Database layer
│   │   ├── db.go        # DB connection and query functions
│   │   └── models.go    # Data models mapping to tables
│   └── email            # Email sending logic
│       └── email.go
└── main.go              # Entry point: initializes services and starts server
```

## Overview

- **REST API:** Exposed via `internal/api` with routes and handlers.
- **Broker:** Consumes messages in `internal/broker/subscriber.go`.
- **Database:** Postgres integration in `internal/db`, including models and CRUD logic.
- **Email:** Sending emails via API in `internal/email`.
- **Configuration:** Loaded from env or config files in `internal/config`.