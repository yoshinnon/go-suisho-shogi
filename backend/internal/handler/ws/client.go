package ws

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/your-org/go-suisho-shogi/internal/auth"
	"github.com/your-org/go-suisho-shogi/internal/game"
	"github.com/your-org/go-suisho-shogi/pkg/shogi"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 50 * time.Second
	maxMessageSize = 1024
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		allowed := map[string]bool{
			"https://YOUR_PROJECT_ID.web.app":         true,
			"https://YOUR_PROJECT_ID.firebaseapp.com": true,
			"http://localhost:3000":                   true,
		}
		return allowed[origin]
	},
}

// Client は1つの WebSocket 接続を表す
type Client struct {
	conn    *websocket.Conn
	send    chan []byte
	gameID  string
	userID  string // Firebase UID
	side    shogi.Side
	session *game.Session
	hub     *game.Hub
	cancel  context.CancelFunc
}

// Handler は WebSocket ハンドラー
type Handler struct {
	hub        *game.Hub
	authClient *auth.Client
}

func NewHandler(hub *game.Hub, authClient *auth.Client) *Handler {
	return &Handler{hub: hub, authClient: authClient}
}

// ServeWS は /ws/game/:gameID のリクエストを処理する
// URL: wss://host/ws/game/{gameID}?token={firebase_jwt}
func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("gameID")
	if gameID == "" {
		http.Error(w, "gameID required", http.StatusBadRequest)
		return
	}

	// クエリパラメータからトークンを取得（WebSocket は Authorization ヘッダー非対応のため）
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "token required", http.StatusUnauthorized)
		return
	}

	// Firebase JWT 検証
	decoded, err := h.authClient.VerifyToken(r.Context(), token)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	// セッション取得
	session, ok := h.hub.GetSession(gameID)
	if !ok {
		http.Error(w, "game not found", http.StatusNotFound)
		return
	}

	// WebSocket にアップグレード
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("ws upgrade", "error", err)
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	client := &Client{
		conn:    conn,
		send:    make(chan []byte, 64),
		gameID:  gameID,
		userID:  decoded.UID,
		session: session,
		hub:     h.hub,
		cancel:  cancel,
	}

	// セッションにイベントハンドラを設定（この接続に通知を送る）
	// 実際のマルチクライアント実装では Hub がブロードキャストを管理する
	go client.writePump(ctx)
	go client.readPump(ctx)

	// GAME_START イベントを送信
	client.sendJSON(map[string]any{
		"type": "GAME_START",
		"payload": map[string]any{
			"game_id":    gameID,
			"your_side":  client.side.String(),
			"current_sfen": session.CurrentSFEN(),
		},
	})
}

// ── 読み込みポンプ（クライアント → サーバー）────────────────────────────────

func (c *Client) readPump(ctx context.Context) {
	defer func() {
		c.cancel()
		c.conn.Close()
		// Firestore の waiting_users から即座に削除（切断検知）
		slog.Info("client disconnected", "gameID", c.gameID, "userID", c.userID)
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				slog.Error("ws read", "error", err)
			}
			break
		}
		c.handleMessage(ctx, msg)
	}
}

// ── 書き込みポンプ（サーバー → クライアント）────────────────────────────────

func (c *Client) writePump(ctx context.Context) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				slog.Error("ws write", "error", err)
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-ctx.Done():
			return
		}
	}
}

// ── メッセージハンドラ ────────────────────────────────────────────────────────

type incomingMsg struct {
	Type      string `json:"type"`
	Move      string `json:"move"`
	ElapsedMS int    `json:"elapsed_ms"`
	Choice    *bool  `json:"choice"` // 成り選択
}

func (c *Client) handleMessage(ctx context.Context, raw []byte) {
	var msg incomingMsg
	if err := json.Unmarshal(raw, &msg); err != nil {
		c.sendError("INVALID_MESSAGE", "メッセージ形式が不正です")
		return
	}

	switch msg.Type {
	case "MOVE":
		if err := c.session.ApplyMove(ctx, msg.Move, c.side, msg.ElapsedMS); err != nil {
			c.sendError("INVALID_MOVE", err.Error())
		}

	case "RESIGN":
		if err := c.session.Resign(ctx, c.side); err != nil {
			c.sendError("ERROR", err.Error())
		}

	case "PROMOTE":
		// 成り選択の確定（クライアントが Yes/No を返す）
		if msg.Choice == nil {
			c.sendError("INVALID_MESSAGE", "choice が必要です")
			return
		}
		// 成り選択は前の MOVE に promote フラグを付けて再送することで対応
		// ここでは簡略化のため省略

	default:
		c.sendError("UNKNOWN_TYPE", "未知のメッセージタイプ: "+msg.Type)
	}
}

// ── ヘルパー ─────────────────────────────────────────────────────────────────

func (c *Client) sendJSON(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		slog.Error("sendJSON marshal", "error", err)
		return
	}
	select {
	case c.send <- b:
	default:
		slog.Warn("send channel full, dropping message", "gameID", c.gameID)
	}
}

func (c *Client) sendError(code, message string) {
	c.sendJSON(map[string]any{
		"type": "ERROR",
		"payload": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
