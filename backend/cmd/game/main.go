package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/your-org/go-suisho-shogi/internal/auth"
	"github.com/your-org/go-suisho-shogi/internal/db"
	"github.com/your-org/go-suisho-shogi/internal/game"
	"github.com/your-org/go-suisho-shogi/internal/handler/ws"
)

func main() {
	ctx := context.Background()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// ── 設定読み込み ─────────────────────────────────────────────────────────
	dsn         := mustEnv("DATABASE_DSN")
	port        := getEnv("PORT", "8080")
	credFile    := getEnv("FIREBASE_CREDENTIALS", "/secrets/serviceAccountKey.json")
	enginePath  := getEnv("ENGINE_PATH", "./engine/YaneuraOu")
	evalDir     := getEnv("ENGINE_EVAL_DIR", "./engine/eval")
	hashMB      := getEnvInt("ENGINE_HASH_MB", 4096)
	threads     := getEnvInt("ENGINE_THREADS", 2)

	// ── DB 接続 ──────────────────────────────────────────────────────────────
	database, err := db.New(ctx, dsn)
	if err != nil {
		slog.Error("db.New", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	// ── Firebase Auth ─────────────────────────────────────────────────────────
	authClient, err := auth.NewClient(ctx, credFile)
	if err != nil {
		slog.Error("auth.NewClient", "error", err)
		os.Exit(1)
	}

	// ── ゲームハブ ────────────────────────────────────────────────────────────
	hub := game.NewHub(database, enginePath, evalDir, hashMB, threads)
	slog.Info("game hub initialized",
		"enginePath", enginePath,
		"evalDir", evalDir,
		"hashMB", hashMB,
		"threads", threads,
	)

	// ── ルーティング ─────────────────────────────────────────────────────────
	wsHandler := ws.NewHandler(hub, authClient)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","active_sessions":` +
			itoa(hub.ActiveCount()) + `}`))
	})

	// WebSocket エンドポイント
	// wss://host/ws/game/{gameID}?token={jwt}
	mux.HandleFunc("GET /ws/game/{gameID}", wsHandler.ServeWS)

	// ── サーバー起動 ─────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 0, // WebSocket は無制限
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		slog.Info("game server starting", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// ── グレースフルシャットダウン ────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down game server...")

	// WebSocket 接続を全て閉じてから終了（30秒猶予）
	shutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		slog.Error("shutdown error", "error", err)
	}
	slog.Info("game server stopped")
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// WebSocket 接続はログが煩雑になるためスキップ
		if r.Header.Get("Upgrade") == "websocket" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		slog.Error("missing required env var", "key", key)
		os.Exit(1)
	}
	return v
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n := 0
	fmt.Sscanf(v, "%d", &n)
	if n == 0 {
		return def
	}
	return n
}

func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}

// fmt をインポートするための宣言
var _ = fmt.Sprintf
