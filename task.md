# literary-lions-forum

You'll create a web forum that allows users to communicate, associate categories with posts, like/dislike posts & comments, and filter posts.

## The situation

The "Literary Lions" book club is bursting with passionate readers, but their paper-based discussions are becoming a tangled mess. Sticky notes overflow pages, comments get lost in scribbles, and finding past insights feels like navigating a literary labyrinth. New members feel intimidated by the chaotic paper trails, hindering their engagement and knowledge sharing.

The challenge is to design a digital forum that tames the paper pandemonium and fosters a thriving online book club.

This forum should be a haven for bookworms to:

- Spark lively discussions: Imagine a platform where members can dissect chapters, share interpretations, and debate literary merits without the clutter of paper.
- Dive deeper into themes: Enrich the reading experience through dedicated channels(categories) for specific books, genres, in-depth analyses, character studies and author interviews.`
- Preserve insights and recommendations: Past discussions and book reviews can be easily accessed and archived, creating a valuable resource for future members and revisiting past favorites.

By creating a streamlined digital space, we can empower the Literary Lions to embrace the power of online discussions, fostering deeper connections, enriching their reading journeys, and ensuring the book club roars with literary passion for years to come.

# Functional requirements

## Utilize SQLite for Data Management:

- Use SQLite, a lightweight and efficient embedded database, to store forum data (users, posts, comments, etc.).
- Use the go-sqlite3 driver to interface with SQLite.
- Database design: Craft a well-structured database schema using an entity relationship diagram (ERD) to model relationships between entities.
- Query execution: Interact with the database using SQL queries, ensuring the use of at least one SELECT, CREATE, and INSERT query.

## Implement user authentication

During registration, users must specify:

- A unique email address
- A unique username
- A password

To log in, users need to enter their email address and password only. The username is required for display purposes, or tagging users.

- Create login sessions using cookies with expiration dates.

## Enable communication features

- Allow registered users to create posts and comments.
- Allow registered users to associate categories with posts.
- Display posts and comments to all users, even those not registered.

## Implement like/dislike functionality

- Allow registered users to like or dislike posts and comments.
- Display the number of likes and dislikes to all users.

## Add post filtering

- Allow users to filter posts by category, created posts (for registered users), and liked posts (for registered users).

## Dockerize the application

Imagine moving your forum to a new house (server) every time it gets popular. Exhausting, right? Using Docker is like packing everything neatly into boxes (containers), which makes moving a breeze. It sets up your forum on any server instantly, keeping it smooth and buzzing with users, no matter where it lives.

Your mission now is to containerize the forum application utilizing Docker to guarantee efficient management and deployment.

- Craft a Dockerfile to define the application's environment and dependencies within a container.
- Utilize Docker to construct an image encapsulating the application and its required components.
- Spin up a container from the created image, effectively running the application.
- Enhance organization and management by applying metadata to Docker objects such as images and containers.
- Maintain a clean environment by addressing unused objects to optimize resource usage.

# Extra requirements

## Password encryption

Store passwords securely using encryption.

## Session management

Use UUIDs for session management.

# Bonus functionality

You're welcome to implement other bonuses as you see fit. But anything you implement must not change the default functional behavior of your project.

You may use additional feature flags, command line arguments or separate builds to switch your bonus functionality on.

## Suggestions

- A search feature.
- Allow users to upload images or other files.
- User profile page.

# Resources

None

# What you'll learn

During this project, you'll learn about:

- The basics of web development: HTML, HTTP, sessions, and cookies.
- Using and setting up Docker.
- SQL language and database manipulation.
- The basics of encryption.
- Docker essentials: Installation, configuration, image creation, container management, and best practices.

# Deliverables and Review Requirements

- All source code and configuration files
- A README file with:
    - Project overview
    - Setup and installation instructions
    - Usage guide
    - Any additional features or bonus functionality implemented

During the review, be prepared to:

- Demonstrate your application's functionality
- Explain your code and design choices
- Discuss any challenges you faced and how you overcame them


# Testing

Ensures that software works as expected by validating features against requirements. It helps catch bugs early, improves reliability, and maintains high-quality standards in development.

How to do testing?

1. Clone the repository, then build and run the submitted code.
2. Agree on your teamwork: how do you divide testing between reviewers?
3. Test functionality and check compliance with the requirements.
4. Provide feedback in the group chat and request fixes if necessary.
5. Clearly state what changes are mandatory and what are optional fixes.
6. Repeat the testing cycle after submitters make the requested changes for as many times as is needed.

Mandatory

- The forum requires email, username and password for registration.

- The forum detects incorrect email or password during login.

- The forum detects duplicate email or username during registration.

- Users can register successfully.

- Registered users can log in and access features.

- The forum displays a warning message for invalid login attempts.

- Sessions are implemented for user persistence.

- Multiple browser sessions function correctly.

- The code uses at least one CREATE query.

- The code uses at least one INSERT query.

- The code uses at least one SELECT query.

- The database is designed with an Entity Relationship Diagram ERD. *(With clear modeling of relationships between entities)*

- User registration data is stored in the database.

- Posts are stored in the database.

- Comments are stored in the database.

- A Dockerfile is present in the project.

- A Docker image can be built successfully using the Dockerfile.

- The container runs successfully using the created image.

- The project has no unused Docker objects.

- Only registered users can create posts and comments.

- Only registered users can like or dislike posts and comments.

- Empty posts and comments are not allowed.

- Posts can be associated with categories.

- The number of likes and dislikes is displayed and updated correctly.

- Posts cannot be liked and disliked simultaneously.

- Registered users can view their created posts and liked posts.

- The number of likes and dislikes for comments is visible to all users.

- Posts can be filtered by category.

- The server behaves as expected (no crashes).

- The server uses correct HTTP methods (GET, POST, PUT...etc).

- All pages function correctly (no unhandled 404 errors).

- The server uses appropriate HTTP response codes, 2XX, 4XX.

- The interface handles 5XX HTTP response codes gracefully.

- The project handles HTTP status 400 and 500 errors gracefully.

- Only allowed packages are used.

## Extra

- The interface is clear, well set out and navigable.

- It is easy to respond to posts and comments.

- Categories are effective in organising discussions.

- Content has intuitive filtering.

- Error messages are informative and user-friendly.

- SQL queries are effective and efficient.

- The registration process is user-friendly and secure.

- Passwords are secured and encrypted using bcrypt or other strong algorithms.

- UUIDs are used to manage sessions.

- Search functionality is implemented, with advanced search options.

- Users have access to profile pages.

- The project has other bonus features that are not listed in the bonus part.


