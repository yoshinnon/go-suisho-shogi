package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB はデータベース接続プールのラッパー
type DB struct {
	pool *pgxpool.Pool
}

// New は DB 接続プールを初期化する
func New(ctx context.Context, dsn string) (*DB, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.ParseConfig: %w", err)
	}

	config.MaxConns = 20
	config.MinConns = 2
	config.MaxConnLifetime = 30 * time.Minute
	config.MaxConnIdleTime = 5 * time.Minute
	config.HealthCheckPeriod = 1 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.New: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("db ping: %w", err)
	}

	return &DB{pool: pool}, nil
}

func (d *DB) Close() { d.pool.Close() }

// ── ユーザー ─────────────────────────────────────────────────────────────────

type User struct {
	ID          string
	FirebaseUID string
	Nickname    string
	Email       string
	AvatarURL   string
	Rating      int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// UpsertUser は Firebase UID でユーザーを検索し、なければ作成する
func (d *DB) UpsertUser(ctx context.Context, firebaseUID, email, nickname string) (*User, error) {
	const q = `
		INSERT INTO users (firebase_uid, email, nickname)
		VALUES ($1, $2, $3)
		ON CONFLICT (firebase_uid) DO UPDATE
		  SET email = EXCLUDED.email,
		      updated_at = NOW()
		RETURNING id, firebase_uid, nickname, email, COALESCE(avatar_url,''), rating, created_at, updated_at
	`
	u := &User{}
	err := d.pool.QueryRow(ctx, q, firebaseUID, email, nickname).Scan(
		&u.ID, &u.FirebaseUID, &u.Nickname, &u.Email,
		&u.AvatarURL, &u.Rating, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("UpsertUser: %w", err)
	}
	return u, nil
}

// GetUserByFirebaseUID は Firebase UID でユーザーを取得する
func (d *DB) GetUserByFirebaseUID(ctx context.Context, uid string) (*User, error) {
	const q = `
		SELECT id, firebase_uid, nickname, email, COALESCE(avatar_url,''), rating, created_at, updated_at
		FROM users WHERE firebase_uid = $1
	`
	u := &User{}
	err := d.pool.QueryRow(ctx, q, uid).Scan(
		&u.ID, &u.FirebaseUID, &u.Nickname, &u.Email,
		&u.AvatarURL, &u.Rating, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("GetUserByFirebaseUID: %w", err)
	}
	return u, nil
}

// UpdateUserProfile はニックネーム・アバターURLを更新する
func (d *DB) UpdateUserProfile(ctx context.Context, userID, nickname, avatarURL string) error {
	const q = `
		UPDATE users SET nickname=$2, avatar_url=$3, updated_at=NOW()
		WHERE id=$1
	`
	_, err := d.pool.Exec(ctx, q, userID, nickname, avatarURL)
	return err
}

// ── 対局 ────────────────────────────────────────────────────────────────────

type Game struct {
	ID            string
	SenteID       *string
	GoteID        *string
	Mode          string
	Status        string
	Winner        *string
	TimeLimitSec  int
	SenteTimeLeft int
	GoteTimeLeft  int
	AILevel       *int
	FinalSFEN     *string
	CreatedAt     time.Time
	EndedAt       *time.Time
}

// CreateGame は新しい対局レコードを作成する
func (d *DB) CreateGame(ctx context.Context, senteID, goteID *string, mode string, timeLimitSec, aiLevel int) (*Game, error) {
	const q = `
		INSERT INTO games
		  (sente_id, gote_id, mode, status, time_limit_sec, sente_time_left, gote_time_left, ai_level)
		VALUES ($1, $2, $3, 'PLAYING', $4, $4, $4, NULLIF($5, 0))
		RETURNING id, sente_id, gote_id, mode, status, winner,
		          time_limit_sec, sente_time_left, gote_time_left,
		          ai_level, final_sfen, created_at, ended_at
	`
	g := &Game{}
	err := d.pool.QueryRow(ctx, q, senteID, goteID, mode, timeLimitSec, aiLevel).Scan(
		&g.ID, &g.SenteID, &g.GoteID, &g.Mode, &g.Status, &g.Winner,
		&g.TimeLimitSec, &g.SenteTimeLeft, &g.GoteTimeLeft,
		&g.AILevel, &g.FinalSFEN, &g.CreatedAt, &g.EndedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("CreateGame: %w", err)
	}
	return g, nil
}

// FinishGame は対局を終了状態にする
func (d *DB) FinishGame(ctx context.Context, gameID, winner, finalSFEN string) error {
	const q = `
		UPDATE games
		SET status='FINISHED', winner=$2, final_sfen=$3, ended_at=NOW()
		WHERE id=$1
	`
	_, err := d.pool.Exec(ctx, q, gameID, winner, finalSFEN)
	return err
}

// GetGame は対局情報を取得する
func (d *DB) GetGame(ctx context.Context, gameID string) (*Game, error) {
	const q = `
		SELECT id, sente_id, gote_id, mode, status, winner,
		       time_limit_sec, sente_time_left, gote_time_left,
		       ai_level, final_sfen, created_at, ended_at
		FROM games WHERE id=$1
	`
	g := &Game{}
	err := d.pool.QueryRow(ctx, q, gameID).Scan(
		&g.ID, &g.SenteID, &g.GoteID, &g.Mode, &g.Status, &g.Winner,
		&g.TimeLimitSec, &g.SenteTimeLeft, &g.GoteTimeLeft,
		&g.AILevel, &g.FinalSFEN, &g.CreatedAt, &g.EndedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("GetGame: %w", err)
	}
	return g, nil
}

// ListUserGames はユーザーの対局履歴を返す
func (d *DB) ListUserGames(ctx context.Context, userID string, limit, offset int) ([]Game, error) {
	const q = `
		SELECT id, sente_id, gote_id, mode, status, winner,
		       time_limit_sec, sente_time_left, gote_time_left,
		       ai_level, final_sfen, created_at, ended_at
		FROM games
		WHERE sente_id=$1 OR gote_id=$1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := d.pool.Query(ctx, q, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("ListUserGames: %w", err)
	}
	defer rows.Close()

	var games []Game
	for rows.Next() {
		g := Game{}
		if err := rows.Scan(
			&g.ID, &g.SenteID, &g.GoteID, &g.Mode, &g.Status, &g.Winner,
			&g.TimeLimitSec, &g.SenteTimeLeft, &g.GoteTimeLeft,
			&g.AILevel, &g.FinalSFEN, &g.CreatedAt, &g.EndedAt,
		); err != nil {
			return nil, err
		}
		games = append(games, g)
	}
	return games, nil
}

// ── 棋譜 ────────────────────────────────────────────────────────────────────

type GameMove struct {
	ID          int64
	GameID      string
	MoveNumber  int
	SFENBefore  string
	SFENAfter   string
	MoveUSI     string
	ElapsedMS   int
	CreatedAt   time.Time
}

// InsertMove は棋譜に1手を記録する
func (d *DB) InsertMove(ctx context.Context, gameID string, moveNum int, sfenBefore, sfenAfter, moveUSI string, elapsedMS int) error {
	const q = `
		INSERT INTO game_moves (game_id, move_number, sfen_before, sfen_after, move_usi, elapsed_ms)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := d.pool.Exec(ctx, q, gameID, moveNum, sfenBefore, sfenAfter, moveUSI, elapsedMS)
	return err
}

// ListGameMoves は棋譜を全取得する
func (d *DB) ListGameMoves(ctx context.Context, gameID string) ([]GameMove, error) {
	const q = `
		SELECT id, game_id, move_number, sfen_before, sfen_after, move_usi, elapsed_ms, created_at
		FROM game_moves WHERE game_id=$1 ORDER BY move_number
	`
	rows, err := d.pool.Query(ctx, q, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var moves []GameMove
	for rows.Next() {
		m := GameMove{}
		if err := rows.Scan(
			&m.ID, &m.GameID, &m.MoveNumber, &m.SFENBefore, &m.SFENAfter,
			&m.MoveUSI, &m.ElapsedMS, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		moves = append(moves, m)
	}
	return moves, nil
}
