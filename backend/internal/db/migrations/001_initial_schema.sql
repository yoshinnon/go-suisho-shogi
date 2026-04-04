-- 001_initial_schema.sql
-- Go-Suisho-Shogi 初期スキーマ

-- ── 拡張機能 ──────────────────────────────────────────────────────────────────
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ── ENUM 型 ───────────────────────────────────────────────────────────────────
CREATE TYPE game_mode   AS ENUM ('ONLINE', 'AI', 'TSUME');
CREATE TYPE game_status AS ENUM ('WAITING', 'PLAYING', 'FINISHED', 'ABORTED');
CREATE TYPE game_winner AS ENUM ('SENTE', 'GOTE', 'DRAW');

-- ── users ─────────────────────────────────────────────────────────────────────
CREATE TABLE users (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    firebase_uid VARCHAR(128) UNIQUE NOT NULL,
    nickname     VARCHAR(50)  NOT NULL,
    email        VARCHAR(255) UNIQUE NOT NULL,
    avatar_url   TEXT,
    rating       INTEGER     NOT NULL DEFAULT 1500,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON COLUMN users.nickname IS 'ニックネーム（重複可能、表示優先度: nickname > firebase_uid）';

-- ── user_settings ─────────────────────────────────────────────────────────────
CREATE TABLE user_settings (
    user_id              UUID        PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    two_fa_enabled       BOOLEAN     NOT NULL DEFAULT FALSE,
    preferred_time_limit INTEGER     NOT NULL DEFAULT 1800,
    sound_enabled        BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ── games ─────────────────────────────────────────────────────────────────────
CREATE TABLE games (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    sente_id        UUID        REFERENCES users(id),
    gote_id         UUID        REFERENCES users(id),
    mode            game_mode   NOT NULL,
    status          game_status NOT NULL DEFAULT 'WAITING',
    winner          game_winner,
    time_limit_sec  INTEGER     NOT NULL DEFAULT 1800,
    sente_time_left INTEGER     NOT NULL,
    gote_time_left  INTEGER     NOT NULL,
    ai_level        SMALLINT    CHECK (ai_level BETWEEN 1 AND 10),
    final_sfen      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at        TIMESTAMPTZ
);

CREATE INDEX idx_games_sente  ON games(sente_id);
CREATE INDEX idx_games_gote   ON games(gote_id);
CREATE INDEX idx_games_status ON games(status);

-- ── game_moves ────────────────────────────────────────────────────────────────
CREATE TABLE game_moves (
    id          BIGSERIAL   PRIMARY KEY,
    game_id     UUID        NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    move_number INTEGER     NOT NULL,
    sfen_before TEXT        NOT NULL,
    sfen_after  TEXT        NOT NULL,
    move_usi    VARCHAR(10) NOT NULL,
    elapsed_ms  INTEGER     NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (game_id, move_number)
);

CREATE INDEX idx_game_moves_game ON game_moves(game_id, move_number);

-- ── ratings ───────────────────────────────────────────────────────────────────
CREATE TABLE ratings (
    id            UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID    NOT NULL REFERENCES users(id),
    game_id       UUID    NOT NULL REFERENCES games(id),
    rating_before INTEGER NOT NULL,
    rating_after  INTEGER NOT NULL,
    delta         INTEGER NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ratings_user ON ratings(user_id, created_at DESC);

-- ── tsumeshogi_problems ───────────────────────────────────────────────────────
CREATE TABLE tsumeshogi_problems (
    id           UUID     PRIMARY KEY DEFAULT gen_random_uuid(),
    title        TEXT     NOT NULL,
    difficulty   SMALLINT NOT NULL CHECK (difficulty IN (3, 5, 7, 9)),
    sfen         TEXT     NOT NULL,
    answer_moves TEXT[]   NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tsume_difficulty ON tsumeshogi_problems(difficulty);

-- ── tsumeshogi_results ────────────────────────────────────────────────────────
CREATE TABLE tsumeshogi_results (
    id          UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID    NOT NULL REFERENCES users(id),
    problem_id  UUID    NOT NULL REFERENCES tsumeshogi_problems(id),
    solved      BOOLEAN NOT NULL,
    elapsed_sec INTEGER NOT NULL,
    solved_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, problem_id)
);

-- ── updated_at 自動更新トリガー ───────────────────────────────────────────────
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER trg_user_settings_updated_at
    BEFORE UPDATE ON user_settings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();
