package db

import (
	"context"
	"fmt"
	"time"
)

// ── 詰将棋問題 ────────────────────────────────────────────────────────────────

type TsumeProblem struct {
	ID          string
	Title       string
	Difficulty  int // 3/5/7/9
	SFEN        string
	AnswerMoves []string
	CreatedAt   time.Time
}

// ListTsumeProblems は難易度でフィルタして問題一覧を返す
func (d *DB) ListTsumeProblems(ctx context.Context, difficulty int) ([]TsumeProblem, error) {
	var (
		rows interface{ Next() bool; Scan(...any) error; Close() }
		err  error
	)

	var q string
	var args []any

	if difficulty > 0 {
		q = `SELECT id, title, difficulty, sfen, answer_moves, created_at
			 FROM tsumeshogi_problems WHERE difficulty=$1 ORDER BY created_at`
		args = []any{difficulty}
	} else {
		q = `SELECT id, title, difficulty, sfen, answer_moves, created_at
			 FROM tsumeshogi_problems ORDER BY difficulty, created_at`
	}

	r, err2 := d.pool.Query(ctx, q, args...)
	if err2 != nil {
		return nil, fmt.Errorf("ListTsumeProblems: %w", err2)
	}
	rows = r
	defer r.Close()
	_ = err

	var problems []TsumeProblem
	for rows.Next() {
		p := TsumeProblem{}
		if err := rows.Scan(&p.ID, &p.Title, &p.Difficulty, &p.SFEN,
			&p.AnswerMoves, &p.CreatedAt); err != nil {
			return nil, err
		}
		problems = append(problems, p)
	}
	return problems, nil
}

// GetTsumeProblem は1問取得する
func (d *DB) GetTsumeProblem(ctx context.Context, id string) (*TsumeProblem, error) {
	const q = `SELECT id, title, difficulty, sfen, answer_moves, created_at
			   FROM tsumeshogi_problems WHERE id=$1`
	p := &TsumeProblem{}
	err := d.pool.QueryRow(ctx, q, id).Scan(
		&p.ID, &p.Title, &p.Difficulty, &p.SFEN,
		&p.AnswerMoves, &p.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("GetTsumeProblem: %w", err)
	}
	return p, nil
}

// ── 詰将棋結果 ────────────────────────────────────────────────────────────────

type TsumeResult struct {
	ID         string
	UserID     string
	ProblemID  string
	Solved     bool
	ElapsedSec int
	SolvedAt   time.Time
}

// UpsertTsumeResult は詰将棋の結果を記録（再挑戦時は上書き）
func (d *DB) UpsertTsumeResult(ctx context.Context, userID, problemID string, solved bool, elapsedSec int) error {
	const q = `
		INSERT INTO tsumeshogi_results (user_id, problem_id, solved, elapsed_sec)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, problem_id) DO UPDATE
		  SET solved      = EXCLUDED.solved,
		      elapsed_sec = EXCLUDED.elapsed_sec,
		      solved_at   = NOW()
	`
	_, err := d.pool.Exec(ctx, q, userID, problemID, solved, elapsedSec)
	return err
}

// GetUserTsumeResults はユーザーの詰将棋成績一覧を返す
func (d *DB) GetUserTsumeResults(ctx context.Context, userID string) ([]TsumeResult, error) {
	const q = `
		SELECT id, user_id, problem_id, solved, elapsed_sec, solved_at
		FROM tsumeshogi_results
		WHERE user_id=$1
		ORDER BY solved_at DESC
	`
	rows, err := d.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []TsumeResult
	for rows.Next() {
		r := TsumeResult{}
		if err := rows.Scan(&r.ID, &r.UserID, &r.ProblemID,
			&r.Solved, &r.ElapsedSec, &r.SolvedAt); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, nil
}

// GetUserStats はユーザーの総合成績を返す
type UserStats struct {
	TotalGames  int
	WinCount    int
	LoseCount   int
	DrawCount   int
	WinRate     float64
	TsumeSolved int
	TsumeTotal  int
}

func (d *DB) GetUserStats(ctx context.Context, userID string) (*UserStats, error) {
	// 対局成績
	const gameQ = `
		SELECT
		  COUNT(*) AS total,
		  COUNT(*) FILTER (WHERE
		    (sente_id=$1 AND winner='SENTE') OR
		    (gote_id=$1  AND winner='GOTE')
		  ) AS wins,
		  COUNT(*) FILTER (WHERE winner='DRAW') AS draws
		FROM games
		WHERE (sente_id=$1 OR gote_id=$1)
		  AND status='FINISHED'
	`
	stats := &UserStats{}
	var total, wins, draws int
	err := d.pool.QueryRow(ctx, gameQ, userID).Scan(&total, &wins, &draws)
	if err != nil {
		return nil, fmt.Errorf("GetUserStats games: %w", err)
	}
	stats.TotalGames = total
	stats.WinCount = wins
	stats.DrawCount = draws
	stats.LoseCount = total - wins - draws
	if total > 0 {
		stats.WinRate = float64(wins) / float64(total) * 100
	}

	// 詰将棋成績
	const tsumeQ = `
		SELECT
		  COUNT(*) FILTER (WHERE solved=true)  AS solved,
		  COUNT(*) AS total
		FROM tsumeshogi_results
		WHERE user_id=$1
	`
	err = d.pool.QueryRow(ctx, tsumeQ, userID).Scan(&stats.TsumeSolved, &stats.TsumeTotal)
	if err != nil {
		return nil, fmt.Errorf("GetUserStats tsume: %w", err)
	}

	return stats, nil
}
