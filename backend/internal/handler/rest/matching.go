package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/your-org/go-suisho-shogi/internal/auth"
	"github.com/your-org/go-suisho-shogi/internal/db"
	"github.com/your-org/go-suisho-shogi/internal/game"
)

// MatchingHandler はマッチング関連のAPIを処理する
type MatchingHandler struct {
	db          *db.DB
	lobbyClient *game.LobbyClient // Firestore ロビー操作
	hub         *game.Hub
}

func NewMatchingHandler(database *db.DB, lobby *game.LobbyClient, hub *game.Hub) *MatchingHandler {
	return &MatchingHandler{db: database, lobbyClient: lobby, hub: hub}
}

// ── POST /api/v1/lobby/enter ─────────────────────────────────────────────────
// 自分を待機部屋に登録する

func (h *MatchingHandler) EnterLobby(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	var req struct {
		TimeLimitSec int `json:"time_limit_sec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.TimeLimitSec < 1800 {
		req.TimeLimitSec = 1800
	}

	user, err := h.db.GetUserByFirebaseUID(r.Context(), claims.UID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	if err := h.lobbyClient.EnterWaiting(r.Context(),
		claims.UID, user.Nickname, user.AvatarURL, user.Rating, req.TimeLimitSec); err != nil {
		writeError(w, http.StatusInternalServerError, "lobby error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "waiting"})
}

// ── DELETE /api/v1/lobby/leave ────────────────────────────────────────────────
// 待機部屋から退出する

func (h *MatchingHandler) LeaveLobby(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	if err := h.lobbyClient.LeaveWaiting(r.Context(), claims.UID); err != nil {
		writeError(w, http.StatusInternalServerError, "lobby error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "left"})
}

// ── POST /api/v1/lobby/request ────────────────────────────────────────────────
// 対戦申請を送る

func (h *MatchingHandler) SendRequest(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	var req struct {
		ToUserID     string `json:"to_user_id"` // Firebase UID
		TimeLimitSec int    `json:"time_limit_sec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ToUserID == "" {
		writeError(w, http.StatusBadRequest, "to_user_id required")
		return
	}

	user, err := h.db.GetUserByFirebaseUID(r.Context(), claims.UID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	requestID := uuid.New().String()
	if err := h.lobbyClient.SendMatchRequest(r.Context(),
		requestID, claims.UID, req.ToUserID, user.Nickname, req.TimeLimitSec); err != nil {
		writeError(w, http.StatusInternalServerError, "lobby error")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"request_id": requestID})
}

// ── POST /api/v1/games/start ─────────────────────────────────────────────────
// 両者が Yes → サーバー側で対局を作成し、WebSocket URL を返す

func (h *MatchingHandler) StartGame(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	var req struct {
		MatchRequestID string `json:"match_request_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.MatchRequestID == "" {
		writeError(w, http.StatusBadRequest, "match_request_id required")
		return
	}

	// マッチング申請を取得・検証
	matchReq, err := h.lobbyClient.GetMatchRequest(r.Context(), req.MatchRequestID)
	if err != nil {
		writeError(w, http.StatusNotFound, "match request not found")
		return
	}
	if matchReq.Status != "ACCEPTED" {
		writeError(w, http.StatusBadRequest, "match request not accepted")
		return
	}
	// 申請の当事者のみ呼び出し可能
	if claims.UID != matchReq.FromUserID && claims.UID != matchReq.ToUserID {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	// 有効期限チェック
	if time.Now().After(matchReq.ExpiresAt) {
		writeError(w, http.StatusGone, "match request expired")
		return
	}

	// 両ユーザーを DB から取得
	senteUser, err := h.db.GetUserByFirebaseUID(r.Context(), matchReq.FromUserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	goteUser, err := h.db.GetUserByFirebaseUID(r.Context(), matchReq.ToUserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	// 対局を DB に作成
	dbGame, err := h.db.CreateGame(r.Context(),
		&senteUser.ID, &goteUser.ID, "ONLINE", matchReq.TimeLimitSec, 0)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	// Firestore にゲームセッション作成（リアルタイム同期用）
	timeLimitMS := int64(matchReq.TimeLimitSec) * 1000
	if err := h.lobbyClient.CreateGameSession(r.Context(),
		dbGame.ID, matchReq.FromUserID, matchReq.ToUserID, timeLimitMS); err != nil {
		writeError(w, http.StatusInternalServerError, "firestore error")
		return
	}

	// Hub にオンラインセッションを作成
	onEvent := func(e game.Event) {
		// WebSocket ハブへのブロードキャストは Hub が管理
		// ここでは Firestore 更新のみ行う
	}
	h.hub.CreateOnlineSession(dbGame.ID, matchReq.TimeLimitSec, onEvent)

	// 両者の待機部屋エントリを削除
	h.lobbyClient.RemoveWaitingBoth(r.Context(), matchReq.FromUserID, matchReq.ToUserID)

	// マッチング申請を完了に更新
	_ = h.lobbyClient.UpdateMatchRequest(r.Context(), req.MatchRequestID, "COMPLETED")

	// WebSocket URL と対局トークンを返す
	// ※ 本番では game_token を短命な JWT として発行するべき
	gameToken := generateGameToken(dbGame.ID, claims.UID)

	writeJSON(w, http.StatusCreated, map[string]any{
		"game_id":    dbGame.ID,
		"game_token": gameToken,
		"ws_url":     fmt.Sprintf("/ws/game/%s?token=%s", dbGame.ID, gameToken),
		"sente_id":   matchReq.FromUserID,
		"gote_id":    matchReq.ToUserID,
	})
}

// generateGameToken は WebSocket 接続用の短命トークンを生成する
// ※ 本番では Firebase Custom Token や短命 JWT を使用すること
func generateGameToken(gameID, userID string) string {
	// 簡易実装: UUID ベースのトークン（本番では署名付きJWT推奨）
	return uuid.New().String()
}

// LobbyClient は Firestore ロビー操作の型エイリアス（循環参照回避用）
type LobbyClient = interface {
	EnterWaiting(ctx context.Context, userID, nickname, avatarURL string, rating, timeLimitSec int) error
	LeaveWaiting(ctx context.Context, userID string) error
	SendMatchRequest(ctx context.Context, requestID, fromUserID, toUserID, fromNickname string, timeLimitSec int) error
	GetMatchRequest(ctx context.Context, requestID string) (*MatchRequest, error)
	CreateGameSession(ctx context.Context, gameID, senteUID, goteUID string, timeLimitMS int64) error
	UpdateMatchRequest(ctx context.Context, requestID, status string) error
	RemoveWaitingBoth(ctx context.Context, userIDA, userIDB string)
}

// MatchRequest は rest パッケージでの型定義（lobby パッケージを参照）
type MatchRequest struct {
	RequestID    string
	FromUserID   string
	ToUserID     string
	FromNickname string
	TimeLimitSec int
	Status       string
	ExpiresAt    time.Time
}
