-- Users
CREATE TABLE
    IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        email TEXT NOT NULL UNIQUE COLLATE NOCASE,
        username TEXT NOT NULL UNIQUE COLLATE NOCASE,
        about TEXT NOT NULL DEFAULT '',
        profile_emoji TEXT NOT NULL DEFAULT '👑',
        password_hash TEXT NOT NULL,
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
    );

-- pw: LionKing // Rounds (Cost Factor): 9
INSERT
OR IGNORE INTO users (id, email, username, about, profile_emoji, password_hash)
VALUES
    (
        1,
        'simba@lions.com',
        'Simba',
        'Former wanderer returned to fulfill my role in the Circle of Life. 
        I am particularly interested in literature exploring the burdens of leadership, 
        the weight of ancestral legacy, and the necessity of confronting one''s past to secure the future.',
        '🦁',
        '$2a$09$vMFUv9zAeXTcUUDJ4mq3ruOZpQA0IFqZGvR0IPp7ekpT8jHHrGvsK'
    );

-- pw: Timon // Rounds (Cost Factor): 9
INSERT
OR IGNORE INTO users (id, email, username, about, profile_emoji, password_hash)
VALUES
    (
        2,
        'timon@friends.com',
        'Timon',
        'The visionary behind the "Hakuna Matata" philosophy. 
        I specialize in avoiding responsibility and finding the finest gourmet grubs in the jungle. 
        If a book doesn’t have a happy ending or a snappy catchphrase, I probably won''t finish it.',
        '🦝',
        '$2a$09$VbVta1OMhUW69w/yDk81ZuKMHsM8YL1Ao9Bqrx5Y.4.IEo8S2x0b2'
    );

-- pw: Pumbaa // Rounds (Cost Factor): 9
INSERT
OR IGNORE INTO users (id, email, username, about, profile_emoji, password_hash)
VALUES
    (
        3,
        'pumbaa@friends.com',
        'Pumbaa',
        'A loyal friend with a sensitive soul and a bit of a gas problem. 
        I appreciate stories about outcasts finding a place where they belong. 
        I may look tough, but I’ve been known to shed a tear over a well-written biography.',
        '🐗',
        '$2a$09$IXS1HYf.Nx0/FNT9FIOn8ufmO3045z3cr4EGgROODwQcddxJTy3PO'
    );

-- pw: edhyena
INSERT
OR IGNORE INTO users (id, email, username, about, profile_emoji, password_hash)
VALUES
    (
        4,
        'ed@hyenas.com',
        'Ed',
        '<em>Hee-hee-hee-ha-ha!</em> [Aggressive tongue lolling]. 
        <em>Cackles hysterically while chewing on the "Edit Profile" button.</em>',
        '🐾',
        '$2a$09$.D66owVJAGYqc37WBuHiPe/Q6GZLlL3Dbq43YJs9bD.iXdZw0nGpq'
    );

-- Sessions
CREATE TABLE
    IF NOT EXISTS sessions (
        id TEXT PRIMARY KEY,
        user_id INTEGER NOT NULL,
        expires_at DATETIME NOT NULL DEFAULT (datetime ('now', '+7 days')),
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
    );

-- Posts
CREATE TABLE
    IF NOT EXISTS posts (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        author_id INTEGER NOT NULL,
        title TEXT NOT NULL CHECK (length (trim(title)) > 0),
        slug TEXT NOT NULL UNIQUE,
        body TEXT NOT NULL CHECK (length (trim(body)) > 0),
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (author_id) REFERENCES users (id)
    );

INSERT
OR IGNORE INTO posts (id, author_id, title, slug, body)
VALUES
    (
        1,
        1,
        'The Cost of a Shadow: Why Scar Broke the Circle',
        'the-cost-of-a-shadow-why-scar-broke-the-circle',
        'The tragedy of Mufasa''s fall isn''t just about a throne; 
it''s about the lethal combination of resentment and a fragile ego. 
Scar''s betrayal was never just a "villain doing villain things" 
— it was a calculated response to a lifetime of being second-best.'
    ),
    (
        2,
        4,
        'Pumbaa and Timon: More Than Just Friends, They''re Ohana',
        'pumbaa-and-timon-more-than-just-friends-theyre-ohana',
        'Forget simple friendship. 
Timon and Pumbaa represent a profound bond built on loyalty, trust, 
and a shared philosophy that changed the very fabric of the Pride Lands. 
Their "Hakuna Matata" isn''t just about avoiding problems; 
it''s about choosing joy and finding family wherever you make it.'
    ),
    (
        3,
        3,
        'Recommend a new book to read',
        'recommend-a-new-book-to-read',
        '"Hakuna Matata" Friends. I have read The Lion King book and The Jungle Book. 
        Could you please recommend what to read next?'
    ),
    (
        4,
        2,
        'Welcome to the Pride Lands',
        'welcome-to-the-pride-lands',
        'Join the conversation about literature, legacy, and the "Circle of Life." 
        We value deep analysis and respectful debate among all members of the pride.'
    ),
    (
        5,
        3,
        'The Philosophy of Leadership',
        'the-philosophy-of-leadership',
        'Mufasa represents the archetype of the "Just King." 
        How do modern literary protagonists measure up against his standards of duty and responsibility?'
    ),
    (
        6,
        1,
        'The Rise of a King: The Early Years of Mufasa',
        'the-rise-of-a-king-the-early-years-of-mufasa',
        'A chronological look at the formative experiences that shaped the Pride Lands'' greatest ruler. 
        This post examines his early training under Ahadi and the growing ideological rift with his brother, Taka.'
    ),
    (
        7,
        2,
        'Hans Zimmer and the Sound of Africa',
        'hans-zimmer-and-the-sound-of-africa',
        'Analyzing the fusion of Western orchestral elements with Lebo M''s traditional choral arrangements. 
        How did this specific soundscape redefine the standards for animated film scores?'
    );

-- Categories
CREATE TABLE
    IF NOT EXISTS categories (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        "name" TEXT NOT NULL UNIQUE,
        "slug" TEXT NOT NULL UNIQUE
    );

INSERT
OR IGNORE INTO categories (id, "name", "slug")
VALUES
    (1, 'General', 'general'),
    (2, 'Books', 'books'),
    (3, 'Movies', 'movies'),
    (4, 'Biographies', 'biographies'),
    (5, 'Music', 'music');

-- INSERT INTO categories (name, slug) VALUES ('Favourite characters', 'favourite-characters');
-- Post categories
CREATE TABLE
    IF NOT EXISTS post_categories (
        post_id INTEGER NOT NULL,
        category_id INTEGER NOT NULL,
        FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE,
        FOREIGN KEY (category_id) REFERENCES categories (id) ON DELETE CASCADE,
        PRIMARY KEY (post_id, category_id)
    );

INSERT
OR IGNORE INTO post_categories (post_id, category_id)
VALUES
    (1, 3);

INSERT
OR IGNORE INTO post_categories (post_id, category_id)
VALUES
    (2, 3);

INSERT
OR IGNORE INTO post_categories (post_id, category_id)
VALUES
    (3, 2);

INSERT
OR IGNORE INTO post_categories (post_id, category_id)
VALUES
    (4, 1);

INSERT
OR IGNORE INTO post_categories (post_id, category_id)
VALUES
    (5, 1);

INSERT
OR IGNORE INTO post_categories (post_id, category_id)
VALUES
    (6, 4);

INSERT
OR IGNORE INTO post_categories (post_id, category_id)
VALUES
    (7, 5);


-- Comments
CREATE TABLE
    IF NOT EXISTS comments (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        author_id INTEGER NOT NULL,
        post_id INTEGER NOT NULL,
        parent_comment_id INTEGER,
        body TEXT NOT NULL CHECK (length (trim(body)) > 0),
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE,
        FOREIGN KEY (author_id) REFERENCES users (id) ON DELETE CASCADE,
        FOREIGN KEY (parent_comment_id) REFERENCES comments (id) ON DELETE CASCADE,
        UNIQUE (id, post_id)
    );

INSERT OR IGNORE INTO comments (id, post_id, author_id, parent_comment_id, body)
VALUES
    (1, 1, 2, NULL, 'I think Scar''s actions were driven by a deep-seated jealousy and a desire for power. He felt overshadowed by Mufasa and wanted to prove himself. It''s a tragic story of how envy can lead to destructive choices.'),
    (2, 1, 4, NULL, 'Scar''s betrayal is a classic example of how unchecked ambition and resentment can lead to devastating consequences. He was willing to destroy his own family to achieve his goals, which ultimately led to his downfall.'),
    (3, 1, 1, NULL, 'I see Scar as a tragic figure who was consumed by his own insecurities and desire for recognition. His actions were driven by a need to assert himself and break free from Mufasa''s shadow, but it ultimately led to his isolation and demise.'),
    (4, 2, 1, NULL, 'Timon and Pumbaa''s friendship is truly inspiring. They show us that family isn''t just about blood relations, but about the bonds we create with others. Their carefree philosophy of "Hakuna Matata" teaches us to find joy in the present moment and to support each other through life''s challenges.'),
    (5, 3, 1, NULL, 'I''d recommend "The Art of War" by Sun Tzu. It''s a timeless classic that offers valuable insights into strategy, leadership, and conflict resolution. Plus, it''s a great read for anyone interested in history and philosophy.');

-- Reactions
CREATE TABLE
    IF NOT EXISTS reactions (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        user_id INTEGER NOT NULL,
        post_id INTEGER NOT NULL,
        comment_id INTEGER,
        "type" VARCHAR(7) NOT NULL CHECK ("type" IN ('view', 'like', 'dislike')),
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
        FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE,
        FOREIGN KEY (comment_id) REFERENCES comments (id) ON DELETE CASCADE,
        CONSTRAINT unique_reaction UNIQUE (user_id, post_id, comment_id, "type"),
        -- Check that if comment_id is not null, then the comment is associated with the same post.
        CONSTRAINT fk_reaction_comment_same_post FOREIGN KEY (comment_id, post_id) REFERENCES comments (id, post_id) ON DELETE CASCADE
    );

CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_like_or_dislike ON reactions (user_id, post_id, comment_id, "type")
WHERE
    "type" IN ('like', 'dislike');

INSERT
OR IGNORE INTO reactions (id, user_id, post_id, comment_id, "type")
VALUES
    (1, 3, 3, NULL, 'like');

-- Performance: index to make counting likes/dislikes fast.
-- CREATE INDEX IF NOT EXISTS idx_reactions_target ON reactions(target_type, target_id);
