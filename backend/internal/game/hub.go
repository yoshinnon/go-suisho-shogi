package game

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/your-org/go-suisho-shogi/internal/db"
	"github.com/your-org/go-suisho-shogi/internal/engine"
)

// Hub は全対局セッションを管理する
type Hub struct {
	mu       sync.RWMutex
	sessions map[string]*Session // gameID -> Session

	db          *db.DB
	enginePath  string
	evalDir     string
	engineHashMB int
	engineThreads int
}

// NewHub は Hub を初期化する
func NewHub(database *db.DB, enginePath, evalDir string, hashMB, threads int) *Hub {
	return &Hub{
		sessions:      make(map[string]*Session),
		db:            database,
		enginePath:    enginePath,
		evalDir:       evalDir,
		engineHashMB:  hashMB,
		engineThreads: threads,
	}
}

// CreateOnlineSession はオンライン対局セッションを作成する
func (h *Hub) CreateOnlineSession(gameID string, timeLimitSec int, onEvent func(Event)) *Session {
	h.mu.Lock()
	defer h.mu.Unlock()

	s := NewSession(gameID, "ONLINE", timeLimitSec, 0, nil, h.db, onEvent)
	h.sessions[gameID] = s
	slog.Info("session created", "gameID", gameID, "mode", "ONLINE")
	return s
}

// CreateAISession は AI 対局セッションを作成する（エンジンプロセスを起動）
func (h *Hub) CreateAISession(ctx context.Context, gameID string, timeLimitSec, aiLevel int, onEvent func(Event)) (*Session, error) {
	eng, err := engine.New(ctx, h.enginePath, h.evalDir, h.engineHashMB, h.engineThreads)
	if err != nil {
		return nil, fmt.Errorf("engine.New: %w", err)
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	s := NewSession(gameID, "AI", timeLimitSec, aiLevel, eng, h.db, onEvent)
	h.sessions[gameID] = s
	slog.Info("session created", "gameID", gameID, "mode", "AI", "level", aiLevel)
	return s, nil
}

// GetSession は gameID に対応するセッションを返す
func (h *Hub) GetSession(gameID string) (*Session, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	s, ok := h.sessions[gameID]
	return s, ok
}

// RemoveSession はセッションを削除する（対局終了時）
func (h *Hub) RemoveSession(gameID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.sessions, gameID)
	slog.Info("session removed", "gameID", gameID)
}

// ActiveCount は現在アクティブなセッション数を返す
func (h *Hub) ActiveCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.sessions)
}
