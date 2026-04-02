<p align="center">
<img src="https://img.shields.io/badge/kood/Sisu-brightgreen?logo=gitea&logoColor=white&labelColor=8A2BE2">
<img src="https://img.shields.io/badge/1.26.0-00ADD8?logo=go&logoColor=white&labelColor=gray">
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

-   **Web Development Fundamentals:** Gained a solid understanding of HTML, HTTP protocols, session management, and cookie handling in a server-rendered application context.
-   **Database Management with SQLite:** Mastered SQL language for data manipulation (CREATE, INSERT, SELECT, UPDATE, DELETE) and designed a robust database schema using SQLite with the `go-sqlite3` driver.
-   **Secure Authentication:** Implemented user registration, login, and logout functionalities, including secure password hashing with bcrypt (cost factor ≥ 9) and UUID-based session management.
-   **Docker Containerization:** Acquired practical experience in creating `Dockerfile`s, building Docker images, running containers, and managing Docker objects for efficient application deployment and environment consistency.
-   **Go Standard Library for Web:** Utilized `net/http` for server implementation and `html/template` for dynamic content rendering, adhering to a strict no-JavaScript policy for core interactions.
-   **Forum Core Features:** Developed and integrated features such as post creation, 2-level threaded comments, category association (many-to-many), and like/dislike reactions.
-   **Data Filtering and Access Control:** Implemented post filtering by category, author, and user reactions, alongside robust access control for authenticated vs. unauthenticated users.
-   **Robust Error Handling:** Implemented graceful handling for HTTP 400, 404, and 500 errors with styled error pages and ensured server stability.
-   **PRG Pattern Implementation:** Applied the Post/Redirect/Get (PRG) pattern for all state-mutating form submissions to prevent duplicate requests.

## Key Features

### 1. User Authentication & Session Management

The application provides secure user registration, login, and logout. Passwords are stored as bcrypt hashes, and sessions are managed using UUIDs and secure HTTP-only cookies with explicit expiration.

### 2. Post and Comment System

Users can create posts with titles and bodies, associating them with one or more categories. The platform supports a 2-level threaded comment system, allowing replies to posts and to top-level comments.

### 3. Interactive Reactions

Authenticated users can express their opinions on posts and comments through like/dislike reactions. Reaction counts are displayed to all users, and the system ensures that users cannot simultaneously like and dislike the same item, with actions toggling or replacing previous reactions.

### 4. Content Organization and Filtering

Posts are organized using a many-to-many category system, displayed as interactive tag chips. Users can filter the post list by category, view their own created posts, or see posts they have liked.

### 5. Public Read Access & Controlled Interactions

All posts, comments, and reaction counts are publicly visible. However, interactive features like creating posts, commenting, and reacting are restricted to authenticated users, with appropriate redirects to the login page for unauthorized attempts.

### 6. Robust HTTP Handling & Error Pages

The application adheres to HTTP best practices, using GET for read operations and POST for write operations, followed by PRG redirects. It includes custom, user-friendly error pages for 400 (Bad Request), 404 (Not Found), and 500 (Internal Server Error), ensuring no sensitive information like stack traces is exposed.

### 7. Dockerized Deployment

The entire application is containerized using Docker, providing a consistent and isolated environment for development and deployment. A `Dockerfile` is provided for easy image building and container execution.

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

> [!CAUTION]
> Open in browser: `http://localhost/`
>
> The production environment configuration is active; the container maps port 80:80 instead of 8080:8080.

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

## Database structure
![Entity Relationship Diagram](./ERD.png)

## Structure

```text
forum/
├── config                      # Application configuration
├── docs/                       # Project documentation (specs, tasks, etc.)
├── internal/
│   ├── forum/                  # Core Business Logic / Service Layer
│   ├── model/                  # Core Business Entities (domain structs)
│   ├── server/                 # HTTP Transport Layer (handlers, middleware, routing)
│   └── storage/                # Data Access Layer
│       ├── migrations/         # Database migration scripts
│       └── sqlite/             # SQLite repository implementation
├── static/                     # Frontend Assets (Images, Stylesheets)
├── templates/                  # HTML Templates (Layouts, Pages, Partials)
├── CONTRIBUTING.md             # Team Collaboration & Git Workflow Guide
├── docker-compose.yaml         # Docker Compose configuration
├── Dockerfile                  # Instructions to build the Docker image
├── go.mod                      # Go Module definitions
├── LICENSE.txt                 # License
├── main.go                     # Application entry point
└── README.md                   # Project Documentation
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

This project is licensed under the [MIT License](https://gitea.kood.tech/villemiettinen1/forum/src/branch/main/LICENSE.txt).
