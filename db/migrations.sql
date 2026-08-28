
CREATE TABLE IF NOT EXISTS users (
    id            SERIAL PRIMARY KEY,
    username      VARCHAR(50) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS boards (
    id             SERIAL PRIMARY KEY,
    title          VARCHAR(200) NOT NULL,
    content        TEXT NOT NULL,
    image_path     TEXT,
    author_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    privacy_status VARCHAR(10) NOT NULL DEFAULT 'public'
                   CHECK (privacy_status IN ('public', 'private')),
    created_at     TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS board_shares (
    board_id INTEGER NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (board_id, user_id)
);

CREATE TABLE IF NOT EXISTS comments (
    id         SERIAL PRIMARY KEY,
    board_id   INTEGER NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    author_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content    TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_boards_privacy   ON boards(privacy_status);
CREATE INDEX IF NOT EXISTS idx_boards_author     ON boards(author_id);
CREATE INDEX IF NOT EXISTS idx_comments_board    ON comments(board_id);
CREATE INDEX IF NOT EXISTS idx_shares_user       ON board_shares(user_id);