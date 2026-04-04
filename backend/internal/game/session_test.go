package game_test

import (
	"testing"

	"github.com/your-org/go-suisho-shogi/internal/game"
	"github.com/your-org/go-suisho-shogi/pkg/shogi"
)

// ── USI 指し手パーサーテスト ──────────────────────────────────────────────────

func TestParseUSIMove_Normal(t *testing.T) {
	tests := []struct {
		input   string
		wantErr bool
		wantUSI string
	}{
		{"7g7f", false, "7g7f"},
		{"8h2b+", false, "8h2b+"},
		{"5i5h", false, "5i5h"},
		{"", true, ""},
		{"bad", true, ""},
	}

	for _, tt := range tests {
		move, err := game.ParseUSIMove(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseUSIMove(%q): expected error", tt.input)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseUSIMove(%q): unexpected error: %v", tt.input, err)
			continue
		}
		if got := move.USI(); got != tt.wantUSI {
			t.Errorf("ParseUSIMove(%q).USI() = %q, want %q", tt.input, got, tt.wantUSI)
		}
	}
}

func TestParseUSIMove_Drop(t *testing.T) {
	tests := []struct {
		input   string
		wantErr bool
		wantUSI string
	}{
		{"P*5e", false, "P*5e"},
		{"R*1a", false, "R*1a"},
		{"B*9i", false, "B*9i"},
	}

	for _, tt := range tests {
		move, err := game.ParseUSIMove(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseUSIMove(%q): expected error", tt.input)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseUSIMove(%q): unexpected error: %v", tt.input, err)
			continue
		}
		if move.Type != shogi.DropMove {
			t.Errorf("ParseUSIMove(%q): expected DropMove", tt.input)
		}
		if got := move.USI(); got != tt.wantUSI {
			t.Errorf("ParseUSIMove(%q).USI() = %q, want %q", tt.input, got, tt.wantUSI)
		}
	}
}

// ── セッション初期化テスト ────────────────────────────────────────────────────

func TestNewSession_InitialState(t *testing.T) {
	var events []game.Event
	onEvent := func(e game.Event) { events = append(events, e) }

	s := game.NewSessionForTest("test-game-001", "AI", 1800, 5, onEvent)

	if s.Turn != shogi.Sente {
		t.Errorf("expected Sente turn at start, got %v", s.Turn)
	}
	if s.Status != shogi.StatusPlaying {
		t.Errorf("expected StatusPlaying, got %v", s.Status)
	}
	if s.MoveCount != 1 {
		t.Errorf("expected MoveCount=1, got %d", s.MoveCount)
	}
	if s.TimeLeft[shogi.Sente] != 1800*1000 {
		t.Errorf("expected 1800000ms, got %d", s.TimeLeft[shogi.Sente])
	}
}

// ── posToUSI ─────────────────────────────────────────────────────────────────

func TestPosToUSI(t *testing.T) {
	tests := []struct {
		pos  shogi.Position
		want string
	}{
		{shogi.Position{File: 7, Rank: 7}, "7g"},
		{shogi.Position{File: 5, Rank: 5}, "5e"},
		{shogi.Position{File: 1, Rank: 1}, "1a"},
		{shogi.Position{File: 9, Rank: 9}, "9i"},
	}
	for _, tt := range tests {
		if got := game.PosToUSI(tt.pos); got != tt.want {
			t.Errorf("PosToUSI(%v) = %q, want %q", tt.pos, got, tt.want)
		}
	}
}
