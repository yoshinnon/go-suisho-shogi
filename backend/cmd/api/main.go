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
	"github.com/your-org/go-suisho-shogi/internal/handler/rest"
)

func main() {
	ctx := context.Background()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// ── 設定読み込み ─────────────────────────────────────────────────────────
	dsn := mustEnv("DATABASE_DSN")
	port := getEnv("PORT", "8080")
	credFile := getEnv("FIREBASE_CREDENTIALS", "/secrets/serviceAccountKey.json")

	// ── DB 接続 ──────────────────────────────────────────────────────────────
	database, err := db.New(ctx, dsn)
	if err != nil {
		slog.Error("db.New failed", "error", err)
		os.Exit(1)
	}
	defer database.Close()
	slog.Info("database connected")

	// ── Firebase Auth ─────────────────────────────────────────────────────────
	authClient, err := auth.NewClient(ctx, credFile)
	if err != nil {
		slog.Error("auth.NewClient failed", "error", err)
		os.Exit(1)
	}
	slog.Info("firebase auth initialized")

	// ── ルーティング ─────────────────────────────────────────────────────────
	h := rest.NewHandler(database)
	mux := http.NewServeMux()

	// ヘルスチェック（認証不要）
	mux.HandleFunc("GET /healthz", h.Healthz)

	// 認証ありルート
	protected := authClient.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r)
	}))

	mux.Handle("POST /api/v1/auth/verify", authClient.Middleware(http.HandlerFunc(h.VerifyAuth)))
	mux.Handle("GET /api/v1/users/me", authClient.Middleware(http.HandlerFunc(h.GetMe)))
	mux.Handle("PUT /api/v1/users/me", authClient.Middleware(http.HandlerFunc(h.UpdateMe)))
	mux.Handle("GET /api/v1/users/me/games", authClient.Middleware(http.HandlerFunc(h.ListMyGames)))
	mux.Handle("GET /api/v1/games/{id}", authClient.Middleware(http.HandlerFunc(h.GetGame)))
	mux.Handle("POST /api/v1/games/ai", authClient.Middleware(http.HandlerFunc(h.CreateAIGame)))

	_ = protected // 上記で個別にミドルウェアを適用済み

	// CORS ミドルウェア
	handler := corsMiddleware(loggingMiddleware(mux))

	// ── サーバー起動 ─────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("api server starting", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// ── グレースフルシャットダウン ────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down...")

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server shutdown error", "error", err)
	}
	slog.Info("server stopped")
}

// ── ミドルウェア ─────────────────────────────────────────────────────────────

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		// 許可するオリジン（本番では Firebase Hosting URL に限定）
		allowed := map[string]bool{
			"https://YOUR_PROJECT_ID.web.app":        true,
			"https://YOUR_PROJECT_ID.firebaseapp.com": true,
			"http://localhost:3000":                  true, // 開発用
		}
		if allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		slog.Error("missing required env var", "key", key)
		os.Exit(1)
	}
	return v
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
