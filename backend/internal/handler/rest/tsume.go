package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/your-org/go-suisho-shogi/internal/auth"
	"github.com/your-org/go-suisho-shogi/internal/db"
)

// TsumeHandler は詰将棋・成績APIを処理する
type TsumeHandler struct {
	db *db.DB
}

func NewTsumeHandler(database *db.DB) *TsumeHandler {
	return &TsumeHandler{db: database}
}

// ── GET /api/v1/tsumeshogi ───────────────────────────────────────────────────

func (h *TsumeHandler) ListProblems(w http.ResponseWriter, r *http.Request) {
	difficulty := 0
	if v := r.URL.Query().Get("difficulty"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			difficulty = n
		}
	}

	problems, err := h.db.ListTsumeProblems(r.Context(), difficulty)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"problems": tsumeProblemsResponse(problems)})
}

// ── GET /api/v1/tsumeshogi/:id ───────────────────────────────────────────────

func (h *TsumeHandler) GetProblem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "id required")
		return
	}
	problem, err := h.db.GetTsumeProblem(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "problem not found")
		return
	}
	writeJSON(w, http.StatusOK, tsumeProblemResponse(problem))
}

// ── POST /api/v1/tsumeshogi/:id/result ──────────────────────────────────────

func (h *TsumeHandler) SubmitResult(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "id required")
		return
	}

	var req struct {
		Solved     bool `json:"solved"`
		ElapsedSec int  `json:"elapsed_sec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}

	user, err := h.db.GetUserByFirebaseUID(r.Context(), claims.UID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	if err := h.db.UpsertTsumeResult(r.Context(), user.ID, id, req.Solved, req.ElapsedSec); err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ── GET /api/v1/users/me/stats ───────────────────────────────────────────────

func (h *TsumeHandler) GetMyStats(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	user, err := h.db.GetUserByFirebaseUID(r.Context(), claims.UID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	stats, err := h.db.GetUserStats(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"total_games":   stats.TotalGames,
		"win_count":     stats.WinCount,
		"lose_count":    stats.LoseCount,
		"draw_count":    stats.DrawCount,
		"win_rate":      stats.WinRate,
		"tsume_solved":  stats.TsumeSolved,
		"tsume_total":   stats.TsumeTotal,
	})
}

// ── GET /api/v1/rankings ─────────────────────────────────────────────────────

func (h *TsumeHandler) GetRankings(w http.ResponseWriter, r *http.Request) {
	// 上位20名のレーティング順
	const q = `
		SELECT id, nickname, rating, avatar_url
		FROM users ORDER BY rating DESC LIMIT 20
	`
	rows, err := h.db.RawQuery(r.Context(), q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rankings": rows})
}

// ── レスポンス変換 ────────────────────────────────────────────────────────────

func tsumeProblemResponse(p *db.TsumeProblem) map[string]any {
	return map[string]any{
		"id":           p.ID,
		"title":        p.Title,
		"difficulty":   p.Difficulty,
		"sfen":         p.SFEN,
		"answer_moves": p.AnswerMoves,
	}
}

func tsumeProblemsResponse(problems []db.TsumeProblem) []map[string]any {
	result := make([]map[string]any, len(problems))
	for i, p := range problems {
		p := p
		result[i] = map[string]any{
			"id":         p.ID,
			"title":      p.Title,
			"difficulty": p.Difficulty,
		}
	}
	return result
}
