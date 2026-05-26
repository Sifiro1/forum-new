package database

// Table creation statements — each uses IF NOT EXISTS so they are safe to run repeatedly

const createUsersTable = `
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

const createCategoriesTable = `
CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

const createPostsTable = `
CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id)
);
`

const createCommentsTable = `
CREATE TABLE IF NOT EXISTS comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (post_id) REFERENCES posts (id),
    FOREIGN KEY (user_id) REFERENCES users (id)
);
`

const createPostCategoriesTable = `
CREATE TABLE IF NOT EXISTS post_categories (
    post_id INTEGER NOT NULL,
    category_id INTEGER NOT NULL,
    PRIMARY KEY (post_id, category_id),
    FOREIGN KEY (post_id) REFERENCES posts (id),
    FOREIGN KEY (category_id) REFERENCES categories (id)
);
`

const createPostLikesTable = `
CREATE TABLE IF NOT EXISTS post_likes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    is_like BOOLEAN NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(post_id, user_id),
    FOREIGN KEY (post_id) REFERENCES posts (id),
    FOREIGN KEY (user_id) REFERENCES users (id)
);
`

const createCommentLikesTable = `
CREATE TABLE IF NOT EXISTS comment_likes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    comment_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    is_like BOOLEAN NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(comment_id, user_id),
    FOREIGN KEY (comment_id) REFERENCES comments (id),
    FOREIGN KEY (user_id) REFERENCES users (id)
);
`

const createSessionsTable = `
CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id)
);
`

// Default seed data inserted once (OR IGNORE skips duplicates)
const insertDefaultCategories = `
INSERT OR IGNORE INTO categories (name, description) VALUES
    ('Go', 'Goroutines, channels, performance and the Go ecosystem'),
    ('Python', 'Python for backend, data science, automation and machine learning'),
    ('JavaScript', 'JavaScript, TypeScript, Node.js and frontend frameworks'),
    ('Rust', 'Systems programming, memory safety and performance'),
    ('Java', 'Java, Spring, JVM and enterprise development'),
    ('C / C++', 'Low-level programming, systems and game development'),
    ('Databases', 'SQL, NoSQL, schema design and query optimization'),
    ('DevOps & Cloud', 'Docker, Kubernetes, CI/CD, AWS, GCP, Azure'),
    ('Algorithms', 'Data structures, algorithms and interview preparation'),
    ('Questions & Help', 'General programming questions — ask away, we help');
`

// Cascade migrations — recreate like tables with ON DELETE CASCADE so that
// deleting a post or comment automatically removes its associated likes.

const updatePostLikesWithCascade = `
DROP TABLE IF EXISTS post_likes_temp;
CREATE TABLE post_likes_temp (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    is_like BOOLEAN NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(post_id, user_id),
    FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
INSERT OR IGNORE INTO post_likes_temp (id, post_id, user_id, is_like, created_at)
SELECT id, post_id, user_id, is_like, created_at FROM post_likes
WHERE post_id IN (SELECT id FROM posts) AND user_id IN (SELECT id FROM users);
DROP TABLE post_likes;
ALTER TABLE post_likes_temp RENAME TO post_likes;
`

const updateCommentLikesWithCascade = `
DROP TABLE IF EXISTS comment_likes_temp;
CREATE TABLE comment_likes_temp (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    comment_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    is_like BOOLEAN NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(comment_id, user_id),
    FOREIGN KEY (comment_id) REFERENCES comments (id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
INSERT OR IGNORE INTO comment_likes_temp (id, comment_id, user_id, is_like, created_at)
SELECT id, comment_id, user_id, is_like, created_at FROM comment_likes
WHERE comment_id IN (SELECT id FROM comments) AND user_id IN (SELECT id FROM users);
DROP TABLE comment_likes;
ALTER TABLE comment_likes_temp RENAME TO comment_likes;
`
