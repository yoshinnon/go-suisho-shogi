package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/your-org/go-suisho-shogi/internal/auth"
	"github.com/your-org/go-suisho-shogi/internal/db"
)

type Handler struct {
	db *db.DB
}

func NewHandler(database *db.DB) *Handler {
	return &Handler{db: database}
}

// ── ヘルパー ─────────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ── POST /api/v1/auth/verify ─────────────────────────────────────────────────

// VerifyAuth はトークン検証済みユーザーをDBにupsertし、プロフィールを返す
func (h *Handler) VerifyAuth(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// ニックネームの初期値はメールアドレスのローカル部
	nickname := claims.Email
	if idx := len(claims.Email); idx > 0 {
		for i, c := range claims.Email {
			if c == '@' {
				nickname = claims.Email[:i]
				break
			}
		}
	}

	user, err := h.db.UpsertUser(r.Context(), claims.UID, claims.Email, nickname)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, userResponse(user))
}

// ── GET /api/v1/users/me ─────────────────────────────────────────────────────

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	user, err := h.db.GetUserByFirebaseUID(r.Context(), claims.UID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, userResponse(user))
}

// ── PUT /api/v1/users/me ─────────────────────────────────────────────────────

func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	var req struct {
		Nickname  string `json:"nickname"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Nickname == "" {
		writeError(w, http.StatusBadRequest, "nickname is required")
		return
	}

	user, err := h.db.GetUserByFirebaseUID(r.Context(), claims.UID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	if err := h.db.UpdateUserProfile(r.Context(), user.ID, req.Nickname, req.AvatarURL); err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	user.Nickname = req.Nickname
	user.AvatarURL = req.AvatarURL
	writeJSON(w, http.StatusOK, userResponse(user))
}

// ── GET /api/v1/users/me/games ───────────────────────────────────────────────

func (h *Handler) ListMyGames(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	user, err := h.db.GetUserByFirebaseUID(r.Context(), claims.UID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	limit := 20
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	games, err := h.db.ListUserGames(r.Context(), user.ID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"games": gamesResponse(games)})
}

// ── GET /api/v1/games/:id ────────────────────────────────────────────────────

func (h *Handler) GetGame(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("id")
	if gameID == "" {
		writeError(w, http.StatusBadRequest, "game id required")
		return
	}

	game, err := h.db.GetGame(r.Context(), gameID)
	if err != nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	moves, err := h.db.ListGameMoves(r.Context(), gameID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"game":  gameResponse(game),
		"moves": movesResponse(moves),
	})
}

// ── POST /api/v1/games/ai ────────────────────────────────────────────────────

func (h *Handler) CreateAIGame(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	var req struct {
		AILevel      int `json:"ai_level"`
		TimeLimitSec int `json:"time_limit_sec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.AILevel < 1 || req.AILevel > 10 {
		writeError(w, http.StatusBadRequest, "ai_level must be 1-10")
		return
	}
	if req.TimeLimitSec < 1800 || req.TimeLimitSec > 10800 {
		req.TimeLimitSec = 1800
	}

	user, err := h.db.GetUserByFirebaseUID(r.Context(), claims.UID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	game, err := h.db.CreateGame(r.Context(), &user.ID, nil, "AI", req.TimeLimitSec, req.AILevel)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"game": gameResponse(game)})
}

// ── GET /healthz ─────────────────────────────────────────────────────────────

func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ── レスポンス変換ヘルパー ────────────────────────────────────────────────────

func userResponse(u *db.User) map[string]any {
	displayName := u.Nickname
	if displayName == "" {
		displayName = u.FirebaseUID
	}
	return map[string]any{
		"id":           u.ID,
		"nickname":     u.Nickname,
		"display_name": displayName,
		"email":        u.Email,
		"avatar_url":   u.AvatarURL,
		"rating":       u.Rating,
		"created_at":   u.CreatedAt,
	}
}

func gameResponse(g *db.Game) map[string]any {
	return map[string]any{
		"id":              g.ID,
		"sente_id":        g.SenteID,
		"gote_id":         g.GoteID,
		"mode":            g.Mode,
		"status":          g.Status,
		"winner":          g.Winner,
		"time_limit_sec":  g.TimeLimitSec,
		"sente_time_left": g.SenteTimeLeft,
		"gote_time_left":  g.GoteTimeLeft,
		"ai_level":        g.AILevel,
		"final_sfen":      g.FinalSFEN,
		"created_at":      g.CreatedAt,
		"ended_at":        g.EndedAt,
	}
}

func gamesResponse(games []db.Game) []map[string]any {
	result := make([]map[string]any, len(games))
	for i, g := range games {
		g := g
		result[i] = gameResponse(&g)
	}
	return result
}

func movesResponse(moves []db.GameMove) []map[string]any {
	result := make([]map[string]any, len(moves))
	for i, m := range moves {
		result[i] = map[string]any{
			"move_number": m.MoveNumber,
			"sfen_before": m.SFENBefore,
			"sfen_after":  m.SFENAfter,
			"move_usi":    m.MoveUSI,
			"elapsed_ms":  m.ElapsedMS,
		}
	}
	return result
}
