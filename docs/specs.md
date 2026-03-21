# Literary Lions Forum — Software Requirements & Commissioning Specification

---

## Document Control

| Field       | Value                                                                 |
|-------------|-----------------------------------------------------------------------|
| Title       | Literary Lions Forum — Software Requirements & Commissioning Specification |
| Version     | 1.0                                                                   |
| Date        | 2026-03-12                                                            |
| Status      | **Proposed — Implementation Ready**                                   |
| Go module   | `forum`                                                               |
| Audience    | Development Team (3 contributors), School Assessors, Book Club Representative |

### Revision History

| Version | Date       | Author | Changes           |
|---------|------------|--------|-------------------|
| 1.0     | 2026-03-12 | Ilir   | Initial proposal specification |

---

## Table of Contents

1. [Project Context](#1-project-context)
2. [Stakeholders & Roles](#2-stakeholders--roles)
3. [Glossary](#3-glossary)
4. [Scope & Constraints](#4-scope--constraints)
5. [Functional Requirements](#5-functional-requirements)
6. [Data Model & Entity Relationships](#6-data-model--entity-relationships)
7. [Business Rules & Validations](#7-business-rules--validations)
8. [UX & Page-Level Specification](#8-ux--page-level-specification)
9. [HTTP Route Catalog](#9-http-route-catalog)
10. [Project Management Guide](#10-project-management-guide)
11. [Requirement-to-Test Traceability Matrix](#11-requirement-to-test-traceability-matrix)

---

## 1. Project Context

### 1.1 Background

The Literary Lions is a book club currently not engaging in meaningful discussions for the lack of an online platform.

### 1.2 Objective

Commission and deliver a server-rendered web forum that will become a permanent, accessible digital space. The forum must support:

- Organised book and topic discussions via posts and categories
- Threaded commentary on posts (maximum two levels deep)
- Community engagement via like/dislike reactions
- Simple discovery via category- and user-based filters

### 1.3 Success Definition

The project is considered a success when:

1. Every item in the Mandatory Acceptance Criteria (Section 11) is verified as passing.
2. The Docker container runs the application without manual configuration beyond `docker run`.
3. Reviewers confirm that the interface is navigable without a technical background.

---

## 2. Stakeholders & Roles

### 2.1 Project Team (3 contributors)

| Role                   | Responsibilities                                                                 | Owns                                      |
|------------------------|----------------------------------------------------------------------------------|-------------------------------------------|
| **Lead Developer**     | Architecture decisions, auth & session system, database schema, code review      | Backend: auth, storage, services, routing |
| **Feature Developer**  | Posts, comments, categories, reactions, filtering logic, route handlers           | Backend: handlers, business logic         |
| **Frontend Developer** | HTML templates (all pages), CSS (Stack Overflow–inspired), forms, error pages    | `static/` — templates and CSS            |


---

## 3. Glossary

| Term                    | Definition in this project                                                                                                     |
|-------------------------|--------------------------------------------------------------------------------------------------------------------------------|
| **Post**                | A discussion thread initiated by a registered user; analogous to a Stack Overflow "question"                                  |
| **Comment**             | A response to a post or to another top-level comment; maximum depth 2                                                         |
| **Top-level comment**   | A comment whose `parent_comment_id` is NULL (direct reply to a post; depth = 1)                                               |
| **Level-2 comment**     | A comment whose `parent_comment_id` references a top-level comment (depth = 2)                                                |
| **Category**            | A label organising posts by topic (e.g., "Science Fiction", "Character Study"); maps to Stack Overflow "tag"                  |
| **Reaction**            | A single like (`+1`) or dislike (`-1`) applied by a registered user to a post or comment; mutually exclusive per target       |
| **Session**             | An authenticated user context stored server-side, identified by a UUID v4, conveyed to the client via a signed HTTP cookie    |
| **PRG**                 | Post/Redirect/Get — browser redirect pattern applied after every state-mutating form submission to prevent duplicate requests |
| **WP-inspired schema**  | A relational model that mirrors WordPress's entity relationships but uses forum-specific table and column names                |
| **ERD**                 | Entity Relationship Diagram — textual form in this document; a Graphviz/DOT visual is maintained separately                   |
| **Depth**               | Nesting level of a comment: 1 = direct reply to post, 2 = reply to a depth-1 comment                                         |

---

## 4. Scope & Constraints

### 4.1 In Scope

- User registration and login with bcrypt password hashing
- Cookie-based session management with UUID v4 or v7 *(for better database indexing - Ivan should love this!)* session IDs and expiration dates
- Creating and viewing posts with 2-level threaded comments
- Associating posts with one or more categories (many-to-many)
- Like/dislike reactions on posts and comments (per-user, mutually exclusive)
- Post filtering by category, by the current user's own posts, and by the current user's liked posts
- Public read access (posts, comments, reaction counts) for unauthenticated visitors
- Graceful HTTP error handling (400, 404, 500) with styled error pages
- Containerisation via Docker with a single `Dockerfile`

### 4.2 Out of Scope (this version)

- User roles or moderation controls (all authenticated users are equal)
- Post or comment editing / deletion by users
- Email verification or password-reset flows
- Full-text search (bonus only — must not affect default behaviour when absent)
- User profile pages (bonus only)
- File/image upload (bonus only)
- Any database other than SQLite, or any driver other than `go-sqlite3`
- Any third-party HTTP web framework (use `net/http` standard library only)

### 4.3 Fixed Technical Constraints

| Constraint      | Specification                                                                                      |
|-----------------|----------------------------------------------------------------------------------------------------|
| Language        | Go (module: `forum`)                                                                               |
| Go version      | 1.25+                                                                                              |
| Database        | SQLite, via `github.com/mattn/go-sqlite3` driver only                                             |
| Templating      | `html/template` (Go standard library)                                                             |
| HTTP server     | `net/http` (Go standard library)                                                                  |
| CSS             | Plain CSS only; no preprocessors, no build-step frameworks                                        |
| Container       | Single-stage or multi-stage `Dockerfile` in repository root                                       |
| Allowed packages | Standard library + `github.com/mattn/go-sqlite3` + a UUID library + `golang.org/x/crypto` (bcrypt) |

### 4.4 Confirmed Design Decisions

| Decision                   | Value                                                                                             |
|----------------------------|---------------------------------------------------------------------------------------------------|
| Database schema style      | WP-inspired entity relationships; forum-specific table and column names                           |
| Category model             | Many-to-many (a post can belong to multiple categories via a junction table)                      |
| Comment threading          | Two levels maximum; `parent_comment_id` nullable; depth validated in the service layer            |
| User roles                 | None — all authenticated users share equal permissions                                            |
| Interaction model          | Strict no-JavaScript; all interactions are HTML form POSTs with server-side PRG redirects         |
| UI design reference        | Stack Overflow — adapted for book club context (sidebar, card layout, vote controls, tag chips)   |
| Session identifier         | UUID v4 or v7                                                                                     |
| Password storage           | bcrypt, cost factor ≥ 12                                                                          |
| Bonus features             | Optional; require a feature flag, CLI argument, or separate build; must not alter default behaviour |

---

## 5. Functional Requirements

Requirement IDs: `FR-<DOMAIN>-<NN>`.  
Priority: **M** = Mandatory (graded) · **S** = Should have · **C** = Could have (bonus).

### 5.1 Authentication — `FR-AUTH`

| ID          | Pri | Requirement                                                                                                                       |
|-------------|-----|-----------------------------------------------------------------------------------------------------------------------------------|
| FR-AUTH-01  | M   | The registration form shall collect a unique email address, a unique username, and a password. All three fields are required.     |
| FR-AUTH-02  | M   | The system shall reject a registration where the supplied email already exists and display an informative error message.           |
| FR-AUTH-03  | M   | The system shall reject a registration where the supplied username already exists and display an informative error message.        |
| FR-AUTH-04  | M   | On successful registration, the system shall persist the user record and create an authenticated session.                         |
| FR-AUTH-05  | M   | The login form shall collect an email address and password only (username is not required for login).                             |
| FR-AUTH-06  | M   | The system shall reject a login where no user with the supplied email exists and display a warning message.                        |
| FR-AUTH-07  | M   | The system shall reject a login where the supplied password does not match the stored hash and display a warning message.          |
| FR-AUTH-08  | M   | Passwords shall be stored as bcrypt hashes (cost ≥ 12). Plaintext passwords must never be persisted.                             |
| FR-AUTH-09  | M   | An authenticated session shall be created on successful login and destroyed on logout.                                            |

### 5.2 Session Management — `FR-SESS`

| ID          | Pri | Requirement                                                                                                                       |
|-------------|-----|-----------------------------------------------------------------------------------------------------------------------------------|
| FR-SESS-01  | M   | Sessions shall be stored server-side and identified by a UUID v4.                                                                |
| FR-SESS-02  | M   | The session identifier shall be delivered to the client via an HTTP cookie with an explicit expiration date.                       |
| FR-SESS-03  | M   | The system shall support multiple simultaneous independent sessions without interference.                                           |
| FR-SESS-04  | M   | Accessing any authenticated route without a valid session shall redirect the user to the login page.                              |
| FR-SESS-05  | S   | Session cookies shall carry `HttpOnly` and `SameSite=Strict` attributes.                                                         |

### 5.3 Posts — `FR-POST`

| ID          | Pri | Requirement                                                                                                                       |
|-------------|-----|-----------------------------------------------------------------------------------------------------------------------------------|
| FR-POST-01  | M   | Only authenticated users may create posts. Unauthenticated access to the post creation form shall redirect to login.              |
| FR-POST-02  | M   | A post must have a non-empty title and non-empty body. The system shall reject blank submissions with an informative error.        |
| FR-POST-03  | M   | A post must be associated with at least one category at creation time.                                                            |
| FR-POST-04  | M   | On successful creation, the post shall be persisted to the database and the user redirected (PRG) to the post detail page.        |
| FR-POST-05  | M   | All posts shall be visible to unauthenticated visitors (read-only).                                                               |
| FR-POST-06  | M   | The post list page shall display each post's title, author username, creation date, category tag chips, and reaction counts.      |
| FR-POST-07  | M   | Authenticated users shall have access to a "My Posts" filtered view showing only posts they created.                             |

### 5.4 Comments — `FR-COMM`

| ID          | Pri | Requirement                                                                                                                       |
|-------------|-----|-----------------------------------------------------------------------------------------------------------------------------------|
| FR-COMM-01  | M   | Only authenticated users may create comments. Unauthenticated attempts shall be rejected with an appropriate response.            |
| FR-COMM-02  | M   | A comment must have non-empty content. The system shall reject blank submissions with an informative error.                       |
| FR-COMM-03  | M   | A comment may be a direct reply to a post (depth 1, `parent_comment_id` = NULL) or a reply to a depth-1 comment (depth 2).       |
| FR-COMM-04  | M   | The system shall reject any attempt to reply to a depth-2 comment. This validation occurs in the service layer.                   |
| FR-COMM-05  | M   | All comments shall be visible to unauthenticated visitors.                                                                        |
| FR-COMM-06  | M   | Comments shall be displayed threaded under their parent post: depth-1 comments first, each followed by its depth-2 replies.       |
| FR-COMM-07  | M   | Comments shall be persisted to the database on successful creation.                                                               |

### 5.5 Categories — `FR-CAT`

| ID          | Pri | Requirement                                                                                                                       |
|-------------|-----|-----------------------------------------------------------------------------------------------------------------------------------|
| FR-CAT-01   | M   | Categories shall be pre-seeded in the database at application start if none exist; users do not type free-text category names.    |
| FR-CAT-02   | M   | The post creation form shall present all available categories as selectable checkboxes.                                           |
| FR-CAT-03   | M   | A post may be associated with multiple categories simultaneously (many-to-many via junction table).                               |
| FR-CAT-04   | M   | Category names shall be displayed as tag chips on post cards; each chip is a link that filters the post list to that category.    |

### 5.6 Reactions (Like / Dislike) — `FR-REACT`

| ID          | Pri | Requirement                                                                                                                       |
|-------------|-----|-----------------------------------------------------------------------------------------------------------------------------------|
| FR-REACT-01 | M   | Only authenticated users may like or dislike a post or comment.                                                                  |
| FR-REACT-02 | M   | A user may not simultaneously like and dislike the same target. Activating the opposite reaction replaces the current one.        |
| FR-REACT-03 | M   | Activating the same reaction a user already holds shall remove it (toggle off).                                                   |
| FR-REACT-04 | M   | The aggregate like count and dislike count for each post and comment shall be visible to all users.                               |
| FR-REACT-05 | M   | Reactions are submitted via HTML form POST; counts update correctly after the PRG redirect.                                       |
| FR-REACT-06 | M   | Authenticated users shall have access to a "My Liked Posts" filtered view.                                                       |

### 5.7 Filtering — `FR-FILTER`

| ID           | Pri | Requirement                                                                                                                      |
|--------------|-----|----------------------------------------------------------------------------------------------------------------------------------|
| FR-FILTER-01 | M   | Any user shall be able to filter the post list by category via a GET query parameter.                                            |
| FR-FILTER-02 | M   | Authenticated users shall be able to filter the post list to show only their own created posts.                                  |
| FR-FILTER-03 | M   | Authenticated users shall be able to filter the post list to show only posts they have liked.                                    |
| FR-FILTER-04 | M   | Filter controls shall be rendered in the sidebar; the active filter shall be visually indicated.                                 |
| FR-FILTER-05 | M   | No filter combination shall produce a server crash or unhandled error.                                                           |

### 5.8 Public Access — `FR-ACCESS`

| ID            | Pri | Requirement                                                                                                                     |
|---------------|-----|---------------------------------------------------------------------------------------------------------------------------------|
| FR-ACCESS-01  | M   | The post list, individual post detail (with comments and reaction counts), and category browsing are accessible without login.  |
| FR-ACCESS-02  | M   | The like/dislike controls, post creation form, and comment form shall be hidden from (not merely disabled for) unauthenticated visitors. |
| FR-ACCESS-03  | M   | The navigation bar shall reflect authentication state: login/register links when unauthenticated; username and logout when authenticated. |

### 5.9 HTTP Behaviour & Error Handling — `FR-HTTP`

| ID          | Pri | Requirement                                                                                                                       |
|-------------|-----|-----------------------------------------------------------------------------------------------------------------------------------|
| FR-HTTP-01  | M   | Read operations (viewing posts, comments, categories) shall use HTTP GET.                                                        |
| FR-HTTP-02  | M   | Write operations (register, login, create post, create comment, react, logout) shall use HTTP POST.                              |
| FR-HTTP-03  | M   | Successful POST operations shall redirect with HTTP 303 See Other (PRG pattern).                                                 |
| FR-HTTP-04  | M   | Requests for non-existent resources shall return HTTP 404 with a styled error page.                                              |
| FR-HTTP-05  | M   | Malformed or invalid requests shall return HTTP 400 with an informative user-facing message.                                     |
| FR-HTTP-06  | M   | Unhandled server errors shall return HTTP 500 with a styled error page. The server must not crash or leak stack traces to the client. |
| FR-HTTP-07  | M   | Successful data retrieval responses shall use HTTP 200.                                                                           |
| FR-HTTP-08  | M   | Authentication-required routes accessed without a session shall return HTTP 302 redirect to login.                               |

### 5.10 Containerisation — `FR-DOCKER`

| ID           | Pri | Requirement                                                                                                                     |
|--------------|-----|---------------------------------------------------------------------------------------------------------------------------------|
| FR-DOCKER-01 | M   | A `Dockerfile` shall exist in the repository root.                                                                              |
| FR-DOCKER-02 | M   | The Dockerfile shall produce a working image: `docker build` must succeed without manual intervention.                          |
| FR-DOCKER-03 | M   | Running the image via `docker run` shall start the forum and serve HTTP traffic.                                                |
| FR-DOCKER-04 | M   | Docker image and container objects shall carry metadata labels (at minimum: `maintainer`, `version`, `description`).            |
| FR-DOCKER-05 | M   | The repository shall contain no dangling images, exited containers, or unused volumes at submission time.                       |
| FR-DOCKER-06 | S   | A `docker-compose.yaml` shall be provided for one-command local startup.                                                        |

### 5.11 Bonus Features (Optional) — `FR-BONUS`

| ID           | Pri | Requirement                                                                                                                     |
|--------------|-----|---------------------------------------------------------------------------------------------------------------------------------|
| FR-BONUS-01  | C   | Full-text search may be implemented behind a CLI flag or feature toggle; must not change default behaviour when absent.         |
| FR-BONUS-02  | C   | User profile pages may be implemented as additive read-only views; must not gate any mandatory feature.                         |
| FR-BONUS-03  | C   | Image upload for posts may be supported behind a feature toggle.                                                                |

---

## 6. Data Model & Entity Relationships

### 6.1 Design Philosophy (WP-Inspired)

This schema mirrors WordPress's core relational model, adapted for a forum domain:

| WordPress concept                          | Forum equivalent             |
|--------------------------------------------|-------------------------------|
| `wp_users`                                 | `users`                       |
| `wp_posts` (post_type = 'post')            | `posts`                       |
| `wp_posts` (post_type = 'comment')         | `comments`                    |
| `wp_terms` + `wp_term_taxonomy`            | `categories`                  |
| `wp_term_relationships`                    | `post_categories` (junction)  |
| *(custom)*                                 | `sessions`                    |
| *(custom)*                                 | `reactions`                   |

### 6.2 Entity Definitions

#### `users`

| Column          | Type     | Constraints                                   |
|-----------------|----------|-----------------------------------------------|
| `id`            | INTEGER  | PRIMARY KEY AUTOINCREMENT                     |
| `email`         | TEXT     | NOT NULL, UNIQUE                              |
| `username`      | TEXT     | NOT NULL, UNIQUE                              |
| `password_hash` | TEXT     | NOT NULL                                      |
| `created_at`    | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP           |

#### `sessions`

| Column       | Type     | Constraints                                            |
|--------------|----------|--------------------------------------------------------|
| `id`         | TEXT     | PRIMARY KEY (UUID v4 string)                           |
| `user_id`    | INTEGER  | NOT NULL, FOREIGN KEY → `users(id)` ON DELETE CASCADE  |
| `expires_at` | DATETIME | NOT NULL                                               |
| `created_at` | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP                    |

#### `posts`

| Column       | Type     | Constraints                                            |
|--------------|----------|--------------------------------------------------------|
| `id`         | INTEGER  | PRIMARY KEY AUTOINCREMENT                             |
| `user_id`    | INTEGER  | NOT NULL, FOREIGN KEY → `users(id)`                   |
| `title`      | TEXT     | NOT NULL, CHECK(length(trim(title)) > 0)              |
| `body`       | TEXT     | NOT NULL, CHECK(length(trim(body)) > 0)               |
| `created_at` | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP                   |

#### `categories`

| Column  | Type    | Constraints               |
|---------|---------|---------------------------|
| `id`    | INTEGER | PRIMARY KEY AUTOINCREMENT |
| `name`  | TEXT    | NOT NULL, UNIQUE          |
| `slug`  | TEXT    | NOT NULL, UNIQUE          |

#### `post_categories` *(junction)*

| Column        | Type    | Constraints                                                       |
|---------------|---------|-------------------------------------------------------------------|
| `post_id`     | INTEGER | NOT NULL, FOREIGN KEY → `posts(id)` ON DELETE CASCADE            |
| `category_id` | INTEGER | NOT NULL, FOREIGN KEY → `categories(id)` ON DELETE CASCADE       |
|               |         | PRIMARY KEY (`post_id`, `category_id`)                           |

#### `comments`

| Column              | Type     | Constraints                                                                     |
|---------------------|----------|---------------------------------------------------------------------------------|
| `id`                | INTEGER  | PRIMARY KEY AUTOINCREMENT                                                       |
| `post_id`           | INTEGER  | NOT NULL, FOREIGN KEY → `posts(id)` ON DELETE CASCADE                          |
| `user_id`           | INTEGER  | NOT NULL, FOREIGN KEY → `users(id)`                                            |
| `parent_comment_id` | INTEGER  | NULLABLE, FOREIGN KEY → `comments(id)` — NULL = depth 1                       |
| `body`              | TEXT     | NOT NULL, CHECK(length(trim(body)) > 0)                                        |
| `created_at`        | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP                                             |

> Depth-2 enforcement is the responsibility of the **service layer**, not a DB constraint, because SQLite lacks a direct `CHECK` for recursive depth. A depth-1 comment has `parent_comment_id = NULL`; a depth-2 comment has a `parent_comment_id` that itself has `parent_comment_id = NULL`.

#### `reactions`

| Column        | Type    | Constraints                                                                        |
|---------------|---------|------------------------------------------------------------------------------------|
| `id`          | INTEGER | PRIMARY KEY AUTOINCREMENT                                                          |
| `user_id`     | INTEGER | NOT NULL, FOREIGN KEY → `users(id)`                                               |
| `target_type` | TEXT    | NOT NULL, CHECK(target_type IN ('post', 'comment'))                               |
| `target_id`   | INTEGER | NOT NULL                                                                           |
| `value`       | INTEGER | NOT NULL, CHECK(value IN (1, -1)) — `1` = like, `-1` = dislike                   |
|               |         | UNIQUE (`user_id`, `target_type`, `target_id`)                                    |

The UNIQUE constraint on `(user_id, target_type, target_id)` enforces one-reaction-per-user-per-target at the database level.

### 6.3 Relationship Map (ERD — text form; Graphviz DOT to be generated separately)

```
users       ──<  sessions          one user → many sessions
users       ──<  posts             one user → many posts
users       ──<  comments          one user → many comments
users       ──<  reactions         one user → many reactions

posts       >──< categories        many-to-many via post_categories
posts       ──<  comments          one post → many (depth-1) comments
posts       ──<  reactions         one post → many reactions  (target_type = 'post')

comments    ──<  comments          self-ref: one depth-1 comment → many depth-2 comments
comments    ──<  reactions         one comment → many reactions  (target_type = 'comment')
```
---

## 7. Business Rules & Validations

### 7.1 Registration

| Rule ID    | Rule                                                                                                          |
|------------|---------------------------------------------------------------------------------------------------------------|
| BR-REG-01  | `email` must be non-empty and match a basic format containing `@` and a domain-like suffix.                   |
| BR-REG-02  | `username` must be 3–32 characters; only alphanumerics, underscores, and hyphens are allowed.                 |
| BR-REG-03  | `password` must be at least 8 characters.                                                                    |
| BR-REG-04  | `email` must be unique; a duplicate returns HTTP 400 with an explicit error message.                          |
| BR-REG-05  | `username` must be unique; a duplicate returns HTTP 400 with an explicit error message.                       |
| BR-REG-06  | The raw password is **never** stored; `bcrypt.GenerateFromPassword` (cost ≥ 12) produces `password_hash`.    |

### 7.2 Login

| Rule ID      | Rule                                                                                                        |
|--------------|-------------------------------------------------------------------------------------------------------------|
| BR-LOGIN-01  | The login form accepts only `email` and `password`.                                                        |
| BR-LOGIN-02  | If no user with the given email is found, respond with a **generic** "invalid credentials" warning — do not reveal whether the email exists. |
| BR-LOGIN-03  | If the password does not match the hash, respond with the same generic warning.                             |
| BR-LOGIN-04  | On success, insert a new `sessions` row and set the session cookie (`HttpOnly`, `SameSite=Strict`).        |

### 7.3 Session Lifecycle

| Rule ID     | Rule                                                                                                         |
|-------------|--------------------------------------------------------------------------------------------------------------|
| BR-SESS-01  | Session IDs are UUID v4 or v7 strings generated server-side.                                                 |
| BR-SESS-02  | `expires_at` is set to 24 hours after creation by default.                                                   |
| BR-SESS-03  | On every authenticated request, `expires_at` is checked; expired sessions are treated as invalid and the cookie is cleared. |
| BR-SESS-04  | On logout, the session row is deleted and the cookie is invalidated (Max-Age=0).                             |

### 7.4 Post Content

| Rule ID    | Rule                                                                                           |
|------------|------------------------------------------------------------------------------------------------|
| BR-POST-01 | `title` trimmed of whitespace must not be empty.                                               |
| BR-POST-02 | `body` trimmed of whitespace must not be empty.                                                |
| BR-POST-03 | At least one category ID must be submitted with the post.                                      |
| BR-POST-04 | All submitted category IDs must exist in the `categories` table; unknown IDs are rejected with HTTP 400. |

### 7.5 Comment Content & Threading

| Rule ID    | Rule                                                                                                                                   |
|------------|----------------------------------------------------------------------------------------------------------------------------------------|
| BR-COMM-01 | `body` trimmed of whitespace must not be empty.                                                                                        |
| BR-COMM-02 | `post_id` must reference an existing post.                                                                                             |
| BR-COMM-03 | If `parent_comment_id` is supplied, it must reference a comment on the same post with `parent_comment_id = NULL` (i.e., depth 1).     |
| BR-COMM-04 | The service layer must reject any comment submission that would result in depth > 2, regardless of client input or form rendering.     |

### 7.6 Reactions

| Rule ID     | Rule                                                                                                                          |
|-------------|-------------------------------------------------------------------------------------------------------------------------------|
| BR-REACT-01 | If a row exists for `(user_id, target_type, target_id)` with the **same** `value`, **delete** it (toggle off).               |
| BR-REACT-02 | If a row exists with the **opposite** `value`, **update** the value (replace reaction).                                       |
| BR-REACT-03 | If no row exists, **insert** a new one.                                                                                       |
| BR-REACT-04 | `target_type` must be `'post'` or `'comment'`; any other value returns HTTP 400.                                             |
| BR-REACT-05 | `target_id` must be a valid existing record of the type indicated by `target_type`; a missing target returns HTTP 404.       |

---

## 8. UX & Page-Level Specification

### 8.1 Design Reference: Stack Overflow Adapted for Book Club

The UI adopts Stack Overflow's landmark regions, repurposed for forum content. There is no JavaScript; all interactions are plain HTML forms.

| Stack Overflow region | Literary Lions equivalent                                                                  |
|-----------------------|--------------------------------------------------------------------------------------------|
| Top navigation bar    | Site name + auth controls (Login/Register or Username/Logout)                              |
| Left sidebar          | Filter panel (All Posts · My Posts · My Liked Posts) + full category list                 |
| Main content area     | Post list (index) or post detail with comments                                             |
| Question card         | Post card: title, body excerpt, author, date, category tag chips, like/dislike score       |
| Answer card           | Top-level comment card; depth-2 replies indented beneath it                               |
| Vote widget           | Like (▲) and Dislike (▼) as `<form method="POST">` buttons; net score between them        |
| Tag row               | Category tag chips; each is an `<a href="/?category=<slug>">` link                        |

### 8.2 Page Inventory

| Page            | Route           | Auth required      | Description                                                         |
|-----------------|-----------------|--------------------|---------------------------------------------------------------------|
| Post List       | `GET /`         | No                 | Index of all posts, filterable. Sidebar with filters and categories. |
| Post Detail     | `GET /post/{id}` | No                | Full post body, threaded comments, reaction widgets.                 |
| New Post        | `GET /post/new` | Yes → redirect     | Form: title, body, category checkboxes.                             |
| Register        | `GET /register` | No                 | Registration form. PRG to home on success.                          |
| Login           | `GET /login`    | No                 | Login form. PRG to home on success.                                 |
| Logout          | `POST /logout`  | Yes                | Clears session cookie. PRG to home.                                 |
| Error 400       | (any)           | No                 | Styled bad-request error page.                                      |
| Error 404       | (any)           | No                 | Styled not-found page.                                              |
| Error 500       | (any)           | No                 | Styled server-error page — no stack trace exposed.                  |

### 8.3 Shared Layout (all pages)

```
┌─────────────────────────────────────────────────────────────┐
│  TOP NAV  [Literary Lions]              [Login] [Register]  │
│                  — or when logged in —  [username][Logout]  │
├──────────────┬──────────────────────────────────────────────┤
│  LEFT        │  MAIN CONTENT AREA                           │
│  SIDEBAR     │                                              │
│              │                                              │
│  Filters:    │  (post list cards                            │
│  · All Posts │   or post detail with comments)              │
│  · My Posts* │                                              │
│  · Liked*    │                                              │
│              │                                              │
│  Categories: │                                              │
│  · Sci-Fi    │                                              │
│  · Mystery   │                                              │
│  · ...       │                                              │
└──────────────┴──────────────────────────────────────────────┘
* Visible only when authenticated
```

### 8.4 Post Card Layout (Post List page)

```
┌──────────────────────────────────────────────────────────────┐
│  [▲ 12]  Title of Post                                       │
│  [▼  3]  Posted by username · Mar 12, 2026                   │
│          [Sci-Fi] [Character Study]                          │
│          Body excerpt (first ~200 chars)…                    │
│                          [View Post → 4 comments]            │
└──────────────────────────────────────────────────────────────┘
```

- `[▲]` and `[▼]` are `<form method="POST">` submit buttons with hidden `target_type` and `target_id` fields.
- For unauthenticated users, vote buttons are replaced by static count labels only.

### 8.5 Post Detail Layout

```
POST TITLE
By: username | Mar 12, 2026 | [Category] [Category]

[▲ 12] [▼ 3]
Full post body text here.

──── 4 Comments ──────────────────────────────────────────────

  [▲ 5] [▼ 1]  username · Mar 12
               Top-level comment text.

               ↳ [▲ 2] [▼ 0]  other_user · Mar 13
                               Reply to above comment.

               ── Reply ────────────────────────────────────
               [                                           ]
               [Submit Reply]              (authenticated)

  [▲ 3] [▼ 2]  another_user · Mar 12
               Another top-level comment.

── Add Comment ───────────────────────────────────────────────
[                                                            ]
[Submit Comment]                             (authenticated)
```

### 8.6 Form Flow (PRG)

All form submissions follow the Post/Redirect/Get pattern:

```
User submits form
        │
        ▼
POST /path  (server validates; writes to DB if valid)
        │
  ╔═════╧══════════════════════╗
  ║ Validation fails           ║  → Re-render form with inline error message (HTTP 200 + HTML)
  ╚════════════════════════════╝
        │
  ╔═════╧══════════════════════╗
  ║ Success                    ║  → HTTP 303 Redirect to appropriate GET route
  ╚════════════════════════════╝
```

### 8.7 Filter Query Parameters

| Filter          | Query parameter       | Auth required                         |
|-----------------|-----------------------|---------------------------------------|
| All posts       | *(none)*              | No                                    |
| By category     | `?category=<slug>`    | No                                    |
| My posts        | `?filter=mine`        | Yes — redirect to login if absent     |
| My liked posts  | `?filter=liked`       | Yes — redirect to login if absent     |

### 8.8 Error Page Requirements

| Status | Page must show                                                                              |
|--------|---------------------------------------------------------------------------------------------|
| 400    | "Bad Request" heading, description of the problem, link back to the relevant page or home   |
| 404    | "Page Not Found" heading, friendly message, link to home                                    |
| 500    | "Something went wrong" heading, generic user-friendly message, **no stack trace**, link to home |

---

## 9. HTTP Route Catalog

| Method | Path                   | Auth | Handler purpose                      | Success      | Error codes              |
|--------|------------------------|------|--------------------------------------|--------------|--------------------------|
| GET    | `/`                    | No   | Post list with optional filters      | 200          | 500                      |
| GET    | `/post/new`            | Yes  | Render new-post form                 | 200          | 302→`/login`, 500        |
| POST   | `/post/new`            | Yes  | Create post                          | 303→`/post/{id}` | 400, 302→`/login`, 500 |
| GET    | `/post/{id}`           | No   | Post detail + threaded comments      | 200          | 404, 500                 |
| POST   | `/post/{id}/comment`   | Yes  | Create comment on post               | 303→`/post/{id}` | 400, 302→`/login`, 403, 500 |
| POST   | `/post/{id}/react`     | Yes  | Like or dislike a post               | 303→`/post/{id}` | 400, 302→`/login`, 500 |
| POST   | `/comment/{id}/react`  | Yes  | Like or dislike a comment            | 303→`/post/{post_id}` | 400, 302→`/login`, 500 |
| GET    | `/register`            | No   | Render registration form             | 200          | 500                      |
| POST   | `/register`            | No   | Register a new user                  | 303→`/`      | 400, 500                 |
| GET    | `/login`               | No   | Render login form                    | 200          | 500                      |
| POST   | `/login`               | No   | Authenticate user, create session    | 303→`/`      | 400, 500                 |
| POST   | `/logout`              | Yes  | Destroy session, clear cookie        | 303→`/`      | 302→`/login`, 500        |

---

## 10. Project Management Guide

### 10.1 Delivery Phases

#### Phase 1 — Authentication

**Goal:** Users can register, log in, and log out; session cookies are working.

**Deliverables:**
- Registration handler: validation, bcrypt hashing, duplicate detection
- Login handler: session creation (UUID v4, cookie with expiry)
- Logout handler: session deletion, cookie expiry
- Registration and login HTML pages (Stack Overflow–style forms)
- Auth middleware for all protected routes

**Gate:** Register a new user → log in → see username in nav bar → log out → session cookie is set and cleared correctly.

---

#### Phase 2 — Posts & Categories

**Goal:** Authenticated users can create posts with categories; all users can read them.

**Deliverables:**
- Category seed data (at minimum 6 book-club-relevant categories)
- New-post form with category checkboxes
- Post list page (home) — Stack Overflow card layout
- Post detail page (full body; comments section placeholder)
- Sidebar category filter links (functional)

**Gate:** Create a post with two categories → appears on home with tag chips → click a tag chip → only posts in that category shown.

---

#### Phase 3 — Comments & Reactions

**Goal:** Authenticated users can comment (2 levels) and react on posts and comments.

**Deliverables:**
- Top-level comment form and threaded display (post detail)
- Level-2 reply form and display (indented under parent comment)
- Server-side depth validation (reject depth > 2)
- Like/dislike form controls on post cards and post detail
- Reaction count display for all users
- "My Liked Posts" filter
- "My Posts" filter

**Gate:** Create a post → add a comment → reply to the comment → attempt a third-level reply (must be rejected) → like the post → "My Liked Posts" contains it → unauthenticated browser can view everything but sees no interaction controls.

---

#### Phase 4 — Hardening & Docker

**Goal:** All error paths work gracefully; Docker image is submission-ready; project is clean.

**Deliverables:**
- Styled 400, 404, 500 error pages
- HTTP method and status code audit — all routes comply with Section 9
- `Dockerfile` finalised with metadata labels
- `docker build` + `docker run` verified end-to-end in a clean environment
- No dangling Docker objects
- `README.md` updated with setup, usage, and feature guide

**Gate:** Full grading checklist walkthrough against Section 11. Docker image builds and runs on a fresh machine.

---

#### Phase 5 — Bonus (Optional)

**Goal:** Optional features that do not alter default behaviour.

**Deliverables (any, all, or none):**
- Full-text search (behind `--search` CLI flag or build tag)
- User profile pages at `/user/{username}`
- Image upload for post bodies (behind `--uploads` CLI flag)

**Gate:** Default behaviour is unchanged with no flags. Bonus features work correctly when enabled.

---

### 10.2 Responsibility Matrix (Team of 3)


| Area                          | Ivan          | Ilir             | Ville              | Kate |
|-------------------------------|:--------------:|:-----------------:|:------------------:|:----:|
| DB schema + migrations        | **Owner**      | Reviewer          | —                  | —    |
| Auth (register/login/session) | **Owner**      | Reviewer          | Reviewer           | —    |
| Post CRUD + category logic    | Reviewer       | **Owner**         | —                  | —    |
| Comment CRUD + threading      | Reviewer       | **Owner**         | —                  | —    |
| Reactions logic               | Reviewer       | **Owner**         | —                  | —    |
| Filtering logic               | Reviewer       | **Owner**         | —                  | —    |
| HTTP routing + middleware     | **Owner**      | Contributor       | —                  | —    |
| HTML templates (all pages)    | Reviewer       | Reviewer          | **Owner**          | Contributor  |
| CSS (SO-inspired design)      | —              | —                 | Contributor       | **Owner**   |
| Error pages                   | —              | Contributor       | **Owner**          | Reviewer |
| Dockerfile + docker-compose   | **Owner**      | —                 | —                  | —    |
| README                        | **Owner**      | Contributor       | Contributor        | Contributor |
| Grading checklist audit       | **Owner**      | **Owner**         | **Owner**          | **Owner**|



### 10.3 Definition of Done

A feature is **Done** when all of the following are true:

- [ ] Code merged to `main` with a descriptive commit message citing the relevant `FR-` ID
- [ ] Validation is entirely server-side (no dependence on client JavaScript)
- [ ] PRG pattern is followed for all state-mutating routes
- [ ] The page/feature renders and functions correctly with JavaScript disabled in browser
- [ ] HTTP status codes match the route catalog (Section 9)
- [ ] No sensitive data (passwords, raw session IDs) is logged or rendered in HTML responses
- [ ] Peer-reviewed by at least one other team member before merge
- [ ] Corresponding row in the traceability matrix (Section 11) updated to **Pass**

---

## 11. Requirement-to-Test Traceability Matrix

This matrix maps every **Mandatory** grading check from `task.md` to its requirement ID, verification method, and responsible delivery phase.

| #  | Grading Check (from task.md)                           | Requirement IDs                         | Verification Method                                                                                  | Phase |
|----|--------------------------------------------------------|-----------------------------------------|------------------------------------------------------------------------------------------------------|-------|
| 1  | Forum requires email, username and password for registration | FR-AUTH-01                         | Submit registration with each field missing in turn; expect rejection and error message              | 1     |
| 2  | Forum detects incorrect email during login             | FR-AUTH-06                              | Submit login with a non-existent email; expect warning message                                       | 1     |
| 3  | Forum detects incorrect password during login          | FR-AUTH-07                              | Submit login with correct email, wrong password; expect warning message                              | 1     |
| 4  | Forum detects duplicate email during registration      | FR-AUTH-02                              | Register twice with the same email; expect error on second attempt                                   | 1     |
| 5  | Forum detects duplicate username during registration   | FR-AUTH-03                              | Register twice with the same username; expect error on second attempt                                | 1     |
| 6  | Users can register successfully                        | FR-AUTH-01, FR-AUTH-04                  | Complete valid registration; confirm redirect and session cookie set                                 | 1     |
| 7  | Registered users can log in and access features        | FR-AUTH-09, FR-SESS-01                  | Log in; confirm session cookie; access post-creation form                                            | 1     |
| 8  | Forum displays warning message for invalid login       | FR-AUTH-06, FR-AUTH-07                  | Submit invalid credentials; confirm warning message is rendered in the page                          | 1     |
| 9  | Sessions implemented for user persistence              | FR-SESS-01, FR-SESS-02                  | Inspect cookie after login; refresh page; confirm user remains authenticated                         | 1     |
| 10 | Multiple browser sessions function correctly           | FR-SESS-03                              | Open two private browser windows; log in as different users; verify independent sessions             | 1     |
| 11 | Code uses at least one CREATE query                    | §6.4                                    | Inspect storage initialisation code; confirm `CREATE TABLE` statements present                       | 0     |
| 12 | Code uses at least one INSERT query                    | §6.4                                    | Register a user; inspect storage code for `INSERT INTO users`                                        | 1     |
| 13 | Code uses at least one SELECT query                    | §6.4                                    | Load post list; inspect storage code for `SELECT` statement                                          | 2     |
| 14 | Database designed with ERD                             | §6.2, §6.3                              | Review ERD text in Section 6 and corresponding Graphviz diagram                                      | 0     |
| 15 | User registration data stored in database              | FR-AUTH-04, BR-REG-06                   | Register user; query `users` table; row exists with hashed (not plaintext) password                  | 1     |
| 16 | Posts stored in database                               | FR-POST-04                              | Create post; query `posts` table; row exists                                                         | 2     |
| 17 | Comments stored in database                            | FR-COMM-07                              | Create comment; query `comments` table; row exists                                                   | 3     |
| 18 | Dockerfile is present                                  | FR-DOCKER-01                            | `ls Dockerfile` at repository root                                                                   | 0     |
| 19 | Docker image builds successfully                       | FR-DOCKER-02                            | `docker build -t forum .` completes without error                                                    | 4     |
| 20 | Container runs successfully                            | FR-DOCKER-03                            | `docker run -p 8080:8080 forum` serves HTTP; visit `localhost:8080`                                  | 4     |
| 21 | No unused Docker objects                               | FR-DOCKER-05                            | `docker system df` shows zero dangling/unused objects after cleanup                                  | 4     |
| 22 | Only registered users can create posts                 | FR-POST-01, FR-ACCESS-02                | Visit `/post/new` without session; expect redirect to `/login`                                       | 2     |
| 23 | Only registered users can create comments              | FR-COMM-01, FR-ACCESS-02                | POST to `/post/{id}/comment` without session; expect 302 redirect or 403                             | 3     |
| 24 | Only registered users can like or dislike              | FR-REACT-01                             | POST to react endpoint without session; expect redirect to login                                     | 3     |
| 25 | Empty posts not allowed                                | FR-POST-02, BR-POST-01, BR-POST-02      | Submit post form with blank title; submit with blank body; expect error both times                   | 2     |
| 26 | Empty comments not allowed                             | FR-COMM-02, BR-COMM-01                  | Submit comment form with blank body; expect error                                                    | 3     |
| 27 | Posts can be associated with categories                | FR-POST-03, FR-CAT-03                   | Create post with 2 categories; confirm both tag chips appear on card                                 | 2     |
| 28 | Like/dislike counts displayed and updated correctly    | FR-REACT-04, FR-REACT-05                | Like a post; verify count increments; like again (toggle off); verify decrement                      | 3     |
| 29 | Posts cannot be liked and disliked simultaneously      | FR-REACT-02, BR-REACT-01–03             | Like then dislike the same post; verify like=0, dislike=1; dislike again (toggle); verify dislike=0  | 3     |
| 30 | Registered users can view their created posts          | FR-POST-07, FR-FILTER-02                | Log in; use "My Posts" filter; confirm only own posts shown                                          | 3     |
| 31 | Registered users can view their liked posts            | FR-REACT-06, FR-FILTER-03               | Like a post; use "My Liked Posts" filter; confirm it appears                                         | 3     |
| 32 | Like/dislike counts for comments visible to all        | FR-REACT-04                             | Visit post detail without login; confirm comment reaction counts are visible                         | 3     |
| 33 | Posts can be filtered by category                      | FR-FILTER-01, FR-CAT-04                 | Click a category tag chip; confirm only posts in that category appear                                | 2     |
| 34 | Server does not crash                                  | FR-HTTP-06                              | Submit malformed requests; perform normal workflows; server continues responding throughout           | 4     |
| 35 | Server uses correct HTTP methods                       | FR-HTTP-01, FR-HTTP-02                  | Inspect all route handlers; reads are GET, writes are POST; verify with route catalog (Section 9)    | All   |
| 36 | All pages function correctly (no unhandled 404s)       | FR-HTTP-04                              | Navigate every route in the route catalog; no page returns an unhandled blank error                  | 4     |
| 37 | Server uses appropriate HTTP response codes            | FR-HTTP-03–07                           | Use `curl -I` or browser dev tools; verify expected codes per Section 9 for each route               | 4     |
| 38 | Interface handles 5XX errors gracefully                | FR-HTTP-06                              | Trigger a server error (or send a deliberately invalid request); confirm styled 500 page is shown    | 4     |
| 39 | Project handles HTTP 400 and 500 gracefully            | FR-HTTP-05, FR-HTTP-06                  | Trigger both error types; confirm styled pages with no exposed stack traces                          | 4     |

### 11.1 Extra & Bonus Traceability

| #  | Grading Check                                    | Requirement IDs        | Notes                                                                                          |
|----|--------------------------------------------------|------------------------|------------------------------------------------------------------------------------------------|
| B1 | Passwords secured with bcrypt                    | FR-AUTH-08, BR-REG-06  | Inspect code for `bcrypt.GenerateFromPassword`; inspect DB column for non-plaintext hash       |
| B2 | UUIDs used for session management                | FR-SESS-01, BR-SESS-01 | Inspect session creation code; confirm UUID v4 format in cookie value                         |
| B3 | Interface is clear, well-organised, navigable    | §8 (all)               | Reviewer walkthrough against Stack Overflow–inspired layout spec in Section 8                  |
| B4 | Easy to respond to posts and comments            | FR-COMM-03, §8.5       | Reviewer UX check: reply forms accessible and depth-2 replies correctly indented               |
| B5 | Categories are effective in organising content   | FR-CAT-01–04           | Reviewer: tag chips display correctly; filter works; categories seeded at startup              |
| B6 | Content filtering is intuitive                   | FR-FILTER-01–05, §8.7  | Reviewer: all three filter modes work; active filter is visually indicated in sidebar          |
| B7 | Error messages are informative and user-friendly | FR-HTTP-04–06, §8.8    | Reviewer: each error page uses plain language with no technical jargon or stack traces         |
| B8 | SQL queries are effective and efficient          | §6.4                   | Code review: no N+1 query patterns; joins used where appropriate                               |
| B9 | Search functionality (bonus)                     | FR-BONUS-01            | Tested separately only when `--search` flag is provided; default behaviour unchanged without it |
| B10| User profile pages (bonus)                       | FR-BONUS-02            | Tested separately only when implemented; no mandatory feature depends on it                    |

---

*End of document — Literary Lions Forum Specification v1.0*

