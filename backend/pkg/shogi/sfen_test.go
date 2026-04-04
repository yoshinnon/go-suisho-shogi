package shogi_test

import (
	"testing"

	"github.com/your-org/go-suisho-shogi/pkg/shogi"
)

// ── SFEN パース エッジケース ──────────────────────────────────────────────────

func TestParseSFEN_WithHands(t *testing.T) {
	// 持ち駒ありの局面
	sfen := "4k4/9/9/9/9/9/9/9/4K4 b 2P3p 10"
	board, hands, side, err := shogi.ParseSFEN(sfen)
	if err != nil {
		t.Fatalf("ParseSFEN error: %v", err)
	}
	if side != shogi.Sente {
		t.Errorf("expected Sente")
	}
	if hands[shogi.Sente][shogi.Pawn] != 2 {
		t.Errorf("expected Sente hand Pawn=2, got %d", hands[shogi.Sente][shogi.Pawn])
	}
	if hands[shogi.Gote][shogi.Pawn] != 3 {
		t.Errorf("expected Gote hand Pawn=3, got %d", hands[shogi.Gote][shogi.Pawn])
	}
	// 王の位置確認
	sKing := board.Get(shogi.Position{File: 5, Rank: 9})
	if sKing.Type != shogi.King || sKing.Side != shogi.Sente {
		t.Errorf("expected Sente King at 5i")
	}
	gKing := board.Get(shogi.Position{File: 5, Rank: 1})
	if gKing.Type != shogi.King || gKing.Side != shogi.Gote {
		t.Errorf("expected Gote King at 5a")
	}
}

func TestParseSFEN_PromotedPieces(t *testing.T) {
	// 成り駒を含む局面
	sfen := "4k4/9/9/4+R4/9/9/9/9/4K4 b - 1"
	board, _, _, err := shogi.ParseSFEN(sfen)
	if err != nil {
		t.Fatalf("ParseSFEN error: %v", err)
	}
	// 5六に先手の龍（成り飛車）
	ryu := board.Get(shogi.Position{File: 5, Rank: 4})
	if ryu.Type != shogi.ProRook {
		t.Errorf("expected ProRook at 5d, got %v", ryu.Type)
	}
	if ryu.Side != shogi.Sente {
		t.Errorf("expected Sente ProRook")
	}
}

func TestParseSFEN_GoteHand(t *testing.T) {
	// 後手の持ち駒
	sfen := "4k4/9/9/9/9/9/9/9/4K4 w RBGSNLPrbgsnlp 1"
	_, hands, side, err := shogi.ParseSFEN(sfen)
	if err != nil {
		t.Fatalf("ParseSFEN error: %v", err)
	}
	if side != shogi.Gote {
		t.Errorf("expected Gote turn")
	}
	if hands[shogi.Sente][shogi.Rook] != 1 {
		t.Errorf("expected Sente Rook=1")
	}
	if hands[shogi.Gote][shogi.Rook] != 1 {
		t.Errorf("expected Gote Rook=1")
	}
}

// ── 駒の成り変換 ──────────────────────────────────────────────────────────────

func TestPromoted(t *testing.T) {
	tests := []struct {
		from shogi.PieceType
		want shogi.PieceType
	}{
		{shogi.Pawn, shogi.ProPawn},
		{shogi.Lance, shogi.ProLance},
		{shogi.Knight, shogi.ProKnight},
		{shogi.Silver, shogi.ProSilver},
		{shogi.Bishop, shogi.ProBishop},
		{shogi.Rook, shogi.ProRook},
		{shogi.Gold, shogi.Gold},   // 金は成れない
		{shogi.King, shogi.King},   // 王は成れない
	}
	for _, tt := range tests {
		got := tt.from.Promoted()
		if got != tt.want {
			t.Errorf("Promoted(%v) = %v, want %v", tt.from, got, tt.want)
		}
	}
}

func TestCanPromote(t *testing.T) {
	tests := []struct {
		pt   shogi.PieceType
		want bool
	}{
		{shogi.Pawn, true}, {shogi.Lance, true}, {shogi.Knight, true},
		{shogi.Silver, true}, {shogi.Bishop, true}, {shogi.Rook, true},
		{shogi.Gold, false}, {shogi.King, false},
		{shogi.ProPawn, false}, {shogi.ProRook, false},
	}
	for _, tt := range tests {
		if got := tt.pt.CanPromote(); got != tt.want {
			t.Errorf("CanPromote(%v) = %v, want %v", tt.pt, got, tt.want)
		}
	}
}

// ── 初期盤面の検証 ────────────────────────────────────────────────────────────

func TestInitialBoard_PieceCount(t *testing.T) {
	board := shogi.InitialBoard()

	senteCount := 0
	goteCount  := 0
	for rank := 1; rank <= 9; rank++ {
		for file := 1; file <= 9; file++ {
			p := board.Get(shogi.Position{File: file, Rank: rank})
			if p.Type == shogi.Empty { continue }
			if p.Side == shogi.Sente { senteCount++ } else { goteCount++ }
		}
	}

	// 初期配置: 各側20枚（歩9 + 香2 + 桂2 + 銀2 + 金2 + 角1 + 飛1 + 王1 = 20）
	if senteCount != 20 {
		t.Errorf("expected 20 sente pieces, got %d", senteCount)
	}
	if goteCount != 20 {
		t.Errorf("expected 20 gote pieces, got %d", goteCount)
	}
}
