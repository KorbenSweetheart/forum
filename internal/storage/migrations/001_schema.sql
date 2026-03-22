-- Users
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT OR IGNORE INTO users (id, email, username, password_hash) VALUES (1, 'simba@lions.com', 'Simba', 
'$2a$09$vMFUv9zAeXTcUUDJ4mq3ruOZpQA0IFqZGvR0IPp7ekpT8jHHrGvsK'); -- pw: LionKing // Rounds (Cost Factor): 9
INSERT OR IGNORE INTO users (id, email, username, password_hash) VALUES (2, 'timon@friends.com', 'Timon', 
'$2a$09$VbVta1OMhUW69w/yDk81ZuKMHsM8YL1Ao9Bqrx5Y.4.IEo8S2x0b2'); -- pw: Pumbaa // Rounds (Cost Factor): 9
INSERT OR IGNORE INTO users (id, email, username, password_hash) VALUES (3, 'pumbaa@friends.com', 'Pumbaa',
'$2a$09$IXS1HYf.Nx0/FNT9FIOn8ufmO3045z3cr4EGgROODwQcddxJTy3PO'); -- pw: Timon // Rounds (Cost Factor): 9
INSERT OR IGNORE INTO users (id, email, username, password_hash) VALUES (4, 'ed@hyenas.com', 'Ed',
'$2a$09$.D66owVJAGYqc37WBuHiPe/Q6GZLlL3Dbq43YJs9bD.iXdZw0nGpq'); -- pw: edhyena

-- Sessions
CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    expires_at DATETIME NOT NULL DEFAULT (datetime('now', '+7 days')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

-- Posts
CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title TEXT NOT NULL CHECK(length(trim(title)) > 0),
    slug TEXT NOT NULL UNIQUE,
    body TEXT NOT NULL CHECK(length(trim(body)) > 0),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

INSERT OR IGNORE INTO posts (id, user_id, title, slug, body) VALUES (1, 1,
'The Cost of a Shadow: Why Scar Broke the Circle',
'the-cost-of-a-shadow-why-scar-broke-the-circle',
'The tragedy of Mufasa’s fall isn’t just about a throne; 
it’s about the lethal combination of resentment and a fragile ego. 
Scar’s betrayal was never just a "villain doing villain things" 
— it was a calculated response to a lifetime of being second-best.');
INSERT OR IGNORE INTO posts (id, user_id, title, slug, body) VALUES (2, 4,
'Pumbaa and Timon: More Than Just Friends, They’re Ohana',
'pumbaa-and-timon-more-than-just-friends-theyre-ohana',
'Forget simple friendship. 
Timon and Pumbaa represent a profound bond built on loyalty, trust, 
and a shared philosophy that changed the very fabric of the Pride Lands. 
Their "Hakuna Matata" isn’t just about avoiding problems; 
it’s about choosing joy and finding family wherever you make it.');
INSERT OR IGNORE INTO posts (id, user_id, title, slug, body) VALUES (3, 3,
'Recommend a new book to read',
'recommend-a-new-book-to-read',
'"Hakuna Matata" Friends. I have read The Lion King book and The Jungle Book. Could you please recommend what to read next?');


-- Categories
CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE
);

INSERT OR IGNORE INTO categories (id, name, slug) VALUES (1, 'General', 'general');
-- INSERT INTO categories (name, slug) VALUES ('Books', 'books');
INSERT OR IGNORE INTO categories (id, name, slug) VALUES (2, 'Movies', 'movies');
-- INSERT INTO categories (name, slug) VALUES ('Favourite characters', 'favourite-characters');

-- Post categories
CREATE TABLE IF NOT EXISTS post_categories (
    post_id INTEGER NOT NULL,
    category_id INTEGER	NOT NULL,
	FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
	FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE,
	PRIMARY KEY (post_id, category_id)
);

INSERT OR IGNORE INTO post_categories (post_id, category_id) VALUES (1, 2);
INSERT OR IGNORE INTO post_categories (post_id, category_id) VALUES (2, 2);
INSERT OR IGNORE INTO post_categories (post_id, category_id) VALUES (3, 1);

-- Comments
CREATE TABLE IF NOT EXISTS comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    parent_comment_id INTEGER,
    body TEXT NOT NULL CHECK(length(trim(body)) > 0),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id), 
    FOREIGN KEY (parent_comment_id) REFERENCES comments(id) ON DELETE CASCADE
);

-- Reactions
CREATE TABLE IF NOT EXISTS reactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    target_id INTEGER NOT NULL,
    target_type	TEXT NOT NULL CHECK(target_type IN ('posts', 'comments')),
    value INTEGER NOT NULL CHECK(value IN (1, -1)), -- 1 = like, -1 = dislike
    UNIQUE (user_id, target_type, target_id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

INSERT OR IGNORE INTO reactions (id, user_id, target_id, target_type, value) VALUES (1, 3, 3, 'posts', 1);

-- Performance: index to make counting likes/dislikes fast.
-- CREATE INDEX IF NOT EXISTS idx_reactions_target ON reactions(target_type, target_id);