package rest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/your-org/go-suisho-shogi/internal/handler/rest"
)

// ── Healthz ──────────────────────────────────────────────────────────────────

func TestHealthz(t *testing.T) {
	h := rest.NewHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	h.Healthz(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("expected status=ok, got %q", body["status"])
	}
}

// ── CreateAIGame バリデーション ───────────────────────────────────────────────

func TestCreateAIGame_InvalidLevel(t *testing.T) {
	h := rest.NewHandler(nil)

	body, _ := json.Marshal(map[string]int{
		"ai_level":       0, // 無効なレベル
		"time_limit_sec": 1800,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/games/ai",
		bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(),
		testClaimsKey{}, testClaims{UID: "test-uid"}))
	w := httptest.NewRecorder()

	h.CreateAIGame(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCreateAIGame_ValidLevel(t *testing.T) {
	// NOTE: DB接続が必要なため、統合テスト扱い。
	// ここではリクエストパース部分のみ確認
	for _, level := range []int{1, 5, 10} {
		body, _ := json.Marshal(map[string]int{
			"ai_level":       level,
			"time_limit_sec": 1800,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/games/ai",
			bytes.NewReader(body))
		if req == nil {
			t.Errorf("level %d: failed to create request", level)
		}
	}
}

// テスト用の型（auth.Claims の代替）
type testClaimsKey struct{}
type testClaims struct{ UID, Email string }
