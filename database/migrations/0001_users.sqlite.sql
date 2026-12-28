-- The app's users: each signs in with an email and a password.
-- session_number goes up at each sign out, which ends every session that holds
-- an older one. AUTOINCREMENT never gives a deleted user's id to a new one, so
-- an old session cannot become theirs.
CREATE TABLE users (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    name           TEXT NOT NULL,
    email          TEXT NOT NULL UNIQUE,
    password_hash  TEXT NOT NULL,
    session_number INTEGER NOT NULL DEFAULT 1,
    created_at     TIMESTAMP NOT NULL
);
