## Architecture
![Architecture](docs/images/DS.png)

### Frontend
- React App that defines components to show the notification. Uses websocket with backend

### Database
- Postegres instance that stores all notification and user preferences

### Backend
- Subscribes all notifications types
- If needed, sends email
- Uses websocket with frontend for real time communication
- Stores all notifications it receives in the DB


## project Structure
- This project is organized into clearly defined directories, each serving a specific purpose within the system.

```
.
├── README.md
├── backend
│   ├── Dockerfile
│   ├── README.md
│   ├── go.mod / go.sum              # Go module files
│   ├── internal                     # Core backend logic
│   │   ├── api                      # REST API and routing
│   │   │   ├── handlers.go          # Defines HTTP route handlers
│   │   │   └── routes.go            # Registers API endpoints
│   │   ├── broker                   # Pub/Sub subscriber logic
│   │   │   └── subscriber.go
│   │   ├── config                   # Configuration and environment management
│   │   │   └── config.go
│   │   ├── db                       # Database connection and models
│   │   │   ├── db.go
│   │   │   └── models.go
│   │   ├── email                    # Email notification sending
│   │   │   └── email.go
│   │   └── ws                       # WebSocket manager for frontend communication
│   │       └── manager.go
│   └── main.go                      # Entry point for the backend service
├── db
│   ├── Dockerfile                   # PostgreSQL container setup
│   ├── init.sh                      # Database initialization script
│   └── schema.sql                   # SQL schema definition
├── docker-compose.yaml              # Docker orchestration for all services
├── docs
│   └── images
│       └── DS.png                   # Architecture diagram
├── endpoint.yaml                    # API endpoint definitions
├── frontend
│   ├── Dockerfile                   # Frontend container setup (React + Nginx)
│   ├── README.md
│   ├── nginx.conf                   # Nginx reverse proxy configuration
│   ├── package.json / package-lock.json
│   ├── src                          # React source code
│   │   ├── api                      # API wrapper for backend requests
│   │   │   └── notifications.js
│   │   ├── components               # UI components
│   │   ├── assets                   # Static files (e.g. icons)
│   │   └── main.jsx / App.jsx       # Entry points and main app logic
│   └── vite.config.js               # Vite configuration
├── mock-publisher
│   ├── Dockerfile                   # Container for mock Pub/Sub publisher
│   ├── main.go                      # Publishes test notifications to the topic
│   └── go.mod / go.sum
├── scripts
│   ├── init_pubsub.sh               # Initializes Pub/Sub topics and subscriptions
│   ├── push-containers.sh           # Pushes built containers to a registry
│   └── rebuild.sh                   # Cleans and rebuilds the local environment
└── terraform
    ├── main.tf                      # Infrastructure definitions
    ├── provider.tf                  # Cloud provider configuration
    └── variables.tf                 # Terraform variables
```

## Run locally
- You can run the entire system locally using Docker Compose — this will start the backend, frontend, database, Pub/Sub emulator, and mock publisher.

### Prerequisites
- Docker
- Docker Compose

```shell
cd scripts
docker compose up --build
```
- To open use the website, go to http://localhost:5173