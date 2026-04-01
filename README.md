<p align="center">
<img src="https://img.shields.io/badge/kood/Sisu-brightgreen?logo=gitea&logoColor=white&labelColor=8A2BE2">
<img src="https://img.shields.io/badge/1.26.0-00ADD8?logo=go&logoColor=white&labelColor=gray">
<!-- <img src="https://img.shields.io/badge/platforms-Linux%20|%20macOS-green.svg"> -->
<img src="https://img.shields.io/badge/license-MIT-green.svg">
</p>

# Forum

> [!NOTE]
> Project Context: Developed in 2026 as part of the Go Module within a project-based coding program.

---
## Task learning objectives:

- The basics of web development: HTML, HTTP, sessions, and cookies.
- Using and setting up Docker.
- SQL language and database manipulation.
- The basics of encryption.
- Docker essentials: Installation, configuration, image creation, container management, and best practices.

## Key learnings and Results:

- some learning

## Key Features

### 1. Some feature

The application

## Installation

### Prerequisites

* **Go:** Version 1.22 or higher.
* **Docker:** Version 29.3.0 or higher.

## Quick Start

### 1. Clone the project repo.

```bash
git clone https://gitea.kood.tech/villemiettinen1/forum
cd forum
```

### 2. Build Docker Image

> [!TIP]
> Use the manual option if you want to practice or learn how it works.

#### 2.1 Automatic Option (Docker Compose)

1 Run docker compose
```bash
docker compose up -d --build   
```

### 2.2 Manual Option

2. Run docker commands one by one
```bash
# Example: docker build -t forum:v1.0 . 
docker build -t <image-tag> .
# Example: docker run -d -p 80:80 -v forum_data:/app/data --name forum-container forum:v1.0
docker run -d -p 80:80 -v forum_data:/app/data --name <container-name> <image-tag>
```

### 2.3 Without Docker

Run the project directly with Go:

```bash
mkdir -p data/sqlite
go run .
```

Then open `http://localhost:8080` in your browser.

### Usefil Commands

```bash
docker help
docker ps -a
docker logs <container-name>
```

## Structure

```text
forum/
├── cmd/
│   └── forum/
│       └── main.go             # Application entry point (Wires dependencies & starts App)
├── config/
│   └── local/
│       └── local.json          # Configuration for local environment
├── internal/
│   ├── app/                    # Composition Root (Initializes Core, Repository, Web)
│   ├── config/                 # Configuration structs and parsing logic
│   ├── controller/
│   │   └── httpserver/         # HTTP Transport Layer
│   │       ├── cookies/        # Secure Cookie logic (Session management)
│   │       ├── handlers/       # HTTP Handlers (Presentation logic)
│   │       ├── middleware/     # Request processing (Log, Recover, Context)
│   │       ├── router.go       # Route registration and routes
│   │       ├── server.go       # HTTP Server lifecycle (Graceful shutdown)
│   │       └── templates.go    # Custom Template Engine (Clone & Parse)
│   ├── domain/                 # Core Business Entities (structs that we need)
│   ├── lib/                    # Any useful functions or helpers not related to some of the layers.
│   │   └── e/                  # Error wrapping utilities
│   ├── storage/                # Data Access Layer (e.g. db requests and logic)
│   │   └── sqlite/
│   └── service/
│       └── business logic/     # Business Logic (user registration, retriving posts, comments and so on)
├── pkg/                        # Reusable Library Code (No domain dependencies)
│   ├── cache/                  # Thread-safe Cache with Janitor (if needed)
│   └── logger/                 # Structured Logger setup
├── static/                     # Frontend Assets
│   ├── assets/                 # Images & Icons
│   ├── css/                    # Stylesheets
│   └── templates/              # HTML Templates (Layouts, Pages, Partials)
├── go.mod                      # Go Module definitions
├── CONTRIBUTING.md             # Team Collaboration & Git Workflow Guide
├── docker-compose.yaml
├── Dockerfile
├── LICENSE.txt                 # License
├── README.md                   # Project Documentation
└── TODO.md                     # Todo list to mark some ideas, tasks and so on. Not required since we can mark items as issues in Git.
```

---
> [!CAUTION]
> ## ⚖️ Academic Integrity Disclaimer
> This project was submitted as part of the Go Module within a project-based coding program. It is intended for portfolio purposes only.
>
> If you are a student currently enrolled in a similar course, please be aware that using any part of this code may violate your institution's academic honesty policy.
>
> Use this as a reference, but write your own code!

## License

This project is licensed under the [MIT License](https://github.com/KorbenSweetheart/car-catalog/blob/main/LICENSE.txt).
