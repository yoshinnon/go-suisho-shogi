package shogi

// ── 駒の種類 ────────────────────────────────────────────────────────────────

type PieceType int

const (
	Empty PieceType = iota
	Pawn            // 歩
	Lance           // 香
	Knight          // 桂
	Silver          // 銀
	Gold            // 金
	Bishop          // 角
	Rook            // 飛
	King            // 王/玉
	// 成り駒
	ProPawn   // と
	ProLance  // 成香
	ProKnight // 成桂
	ProSilver // 成銀
	ProBishop // 馬
	ProRook   // 龍
)

// USI表記との対応
var pieceUSI = map[PieceType]string{
	Pawn: "P", Lance: "L", Knight: "N", Silver: "S",
	Gold: "G", Bishop: "B", Rook: "R", King: "K",
	ProPawn: "+P", ProLance: "+L", ProKnight: "+N", ProSilver: "+S",
	ProBishop: "+B", ProRook: "+R",
}

func (p PieceType) USI() string { return pieceUSI[p] }

func (p PieceType) CanPromote() bool {
	return p == Pawn || p == Lance || p == Knight ||
		p == Silver || p == Bishop || p == Rook
}

func (p PieceType) Promoted() PieceType {
	switch p {
	case Pawn:
		return ProPawn
	case Lance:
		return ProLance
	case Knight:
		return ProKnight
	case Silver:
		return ProSilver
	case Bishop:
		return ProBishop
	case Rook:
		return ProRook
	}
	return p
}

// ── 手番 ────────────────────────────────────────────────────────────────────

type Side int

const (
	Sente Side = iota // 先手
	Gote              // 後手
)

func (s Side) Opponent() Side {
	if s == Sente {
		return Gote
	}
	return Sente
}

func (s Side) String() string {
	if s == Sente {
		return "SENTE"
	}
	return "GOTE"
}

// ── 盤面座標 ─────────────────────────────────────────────────────────────────

type Position struct {
	File int // 筋: 1〜9（右が1）
	Rank int // 段: 1〜9（上が1）
}

func (p Position) IsValid() bool {
	return p.File >= 1 && p.File <= 9 && p.Rank >= 1 && p.Rank <= 9
}

// ── 盤面上の駒 ────────────────────────────────────────────────────────────────

type Piece struct {
	Type PieceType
	Side Side
}

var NoPiece = Piece{Type: Empty}

// ── 持ち駒 ────────────────────────────────────────────────────────────────────

type Hand map[PieceType]int

func NewHand() Hand {
	return Hand{
		Pawn: 0, Lance: 0, Knight: 0, Silver: 0,
		Gold: 0, Bishop: 0, Rook: 0,
	}
}

// ── 盤面 ──────────────────────────────────────────────────────────────────────

// Board は 9x9 の将棋盤。board[rank-1][file-1] でアクセス
type Board [9][9]Piece

func (b *Board) Get(pos Position) Piece {
	return b[pos.Rank-1][pos.File-1]
}

func (b *Board) Set(pos Position, p Piece) {
	b[pos.Rank-1][pos.File-1] = p
}

// ── 指し手 ────────────────────────────────────────────────────────────────────

type MoveType int

const (
	NormalMove MoveType = iota
	DropMove            // 打ち
)

type Move struct {
	Type    MoveType
	From    Position  // NormalMove: 移動元、DropMove: 未使用
	To      Position  // 移動先
	Piece   PieceType // DropMove: 打つ駒の種類
	Promote bool      // 成るかどうか
}

// USI形式の指し手文字列に変換
// 例: 7g7f, P*5e, 8h2b+
func (m Move) USI() string {
	files := []string{"", "9", "8", "7", "6", "5", "4", "3", "2", "1"}
	ranks := []string{"", "a", "b", "c", "d", "e", "f", "g", "h", "i"}

	if m.Type == DropMove {
		return m.Piece.USI() + "*" + files[m.To.File] + ranks[m.To.Rank]
	}

	s := files[m.From.File] + ranks[m.From.Rank] +
		files[m.To.File] + ranks[m.To.Rank]
	if m.Promote {
		s += "+"
	}
	return s
}

// ── ゲーム状態 ────────────────────────────────────────────────────────────────

type GameStatus string

const (
	StatusWaiting  GameStatus = "WAITING"
	StatusPlaying  GameStatus = "PLAYING"
	StatusFinished GameStatus = "FINISHED"
	StatusAborted  GameStatus = "ABORTED"
)

type Winner string

const (
	WinnerSente Winner = "SENTE"
	WinnerGote  Winner = "GOTE"
	WinnerDraw  Winner = "DRAW"
)

type EndReason string

const (
	ReasonCheckmate EndReason = "CHECKMATE"
	ReasonResign    EndReason = "RESIGN"
	ReasonTimeout   EndReason = "TIMEOUT"
	ReasonAbort     EndReason = "ABORT"
)

// ── 初期盤面 ──────────────────────────────────────────────────────────────────

// InitialBoard は平手の初期盤面を返す
func InitialBoard() Board {
	var b Board

	// 後手の駒（上段）
	goteBack := []PieceType{Lance, Knight, Silver, Gold, King, Gold, Silver, Knight, Lance}
	for i, pt := range goteBack {
		b[0][i] = Piece{Type: pt, Side: Gote}
	}
	b[1][1] = Piece{Type: Rook, Side: Gote}
	b[1][7] = Piece{Type: Bishop, Side: Gote}
	for i := 0; i < 9; i++ {
		b[2][i] = Piece{Type: Pawn, Side: Gote}
	}

	// 先手の駒（下段）
	senteBack := []PieceType{Lance, Knight, Silver, Gold, King, Gold, Silver, Knight, Lance}
	for i, pt := range senteBack {
		b[8][i] = Piece{Type: pt, Side: Sente}
	}
	b[7][7] = Piece{Type: Rook, Side: Sente}
	b[7][1] = Piece{Type: Bishop, Side: Sente}
	for i := 0; i < 9; i++ {
		b[6][i] = Piece{Type: Pawn, Side: Sente}
	}

	return b
}

func InitialHands() (Hand, Hand) {
	return NewHand(), NewHand()
}
