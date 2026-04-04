package game

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/your-org/go-suisho-shogi/internal/db"
	"github.com/your-org/go-suisho-shogi/internal/engine"
	"github.com/your-org/go-suisho-shogi/pkg/shogi"
)

// Session は1つの対局を管理する
type Session struct {
	mu sync.RWMutex

	GameID  string
	Mode    string // "ONLINE" | "AI" | "TSUME"
	AILevel int

	Board     shogi.Board
	Hands     [2]shogi.Hand
	Turn      shogi.Side
	MoveCount int
	MoveLog   []string // USI形式の指し手履歴

	Status    shogi.GameStatus
	Winner    *shogi.Winner
	EndReason *shogi.EndReason

	// 持ち時間 (ms)
	TimeLeft  [2]int64
	LastTick  time.Time

	// エンジン（AI対戦時のみ）
	engine *engine.Engine

	// DB・イベント通知
	db      *db.DB
	onEvent func(event Event)
}

// Event はクライアントへ送信するWebSocketイベント
type Event struct {
	Type    string `json:"type"`
	Payload any    `json:"payload,omitempty"`
}

// NewSession は新しい対局セッションを初期化する
func NewSession(gameID, mode string, timeLimitSec, aiLevel int, eng *engine.Engine, database *db.DB, onEvent func(Event)) *Session {
	board, handsS, handsG := shogi.InitialBoard(), shogi.NewHand(), shogi.NewHand()
	return &Session{
		GameID:    gameID,
		Mode:      mode,
		AILevel:   aiLevel,
		Board:     board,
		Hands:     [2]shogi.Hand{handsS, handsG},
		Turn:      shogi.Sente,
		MoveCount: 1,
		Status:    shogi.StatusPlaying,
		TimeLeft:  [2]int64{int64(timeLimitSec) * 1000, int64(timeLimitSec) * 1000},
		LastTick:  time.Now(),
		engine:    eng,
		db:        database,
		onEvent:   onEvent,
	}
}

// ApplyMove はクライアントから受け取った指し手を検証・適用する
func (s *Session) ApplyMove(ctx context.Context, moveUSI string, side shogi.Side, elapsedMS int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Status != shogi.StatusPlaying {
		return fmt.Errorf("game is not playing")
	}
	if s.Turn != side {
		return fmt.Errorf("not your turn")
	}

	// USI 指し手をパース
	move, err := parseUSIMove(moveUSI)
	if err != nil {
		return fmt.Errorf("invalid move format: %w", err)
	}

	// ルール検証
	if err := shogi.ValidateMove(s.Board, s.Hands, move, side); err != nil {
		return err
	}

	// 盤面を更新
	sfenBefore := shogi.ToSFEN(s.Board, s.Hands, s.Turn, s.MoveCount)
	s.applyToBoard(move, side)
	s.MoveLog = append(s.MoveLog, moveUSI)
	s.MoveCount++
	sfenAfter := shogi.ToSFEN(s.Board, s.Hands, s.Turn, s.MoveCount)

	// 持ち時間を消費
	s.TimeLeft[side] -= int64(elapsedMS)

	// 棋譜をDBに記録
	go func() {
		if err := s.db.InsertMove(ctx, s.GameID, s.MoveCount-1,
			sfenBefore, sfenAfter, moveUSI, elapsedMS); err != nil {
			slog.Error("InsertMove", "error", err)
		}
	}()

	// 指し手通知
	s.onEvent(Event{
		Type: "MOVE_ACK",
		Payload: map[string]any{
			"move":             moveUSI,
			"sfen":             sfenAfter,
			"next_turn":        s.Turn.String(),
			"sente_time_left":  s.TimeLeft[shogi.Sente],
			"gote_time_left":   s.TimeLeft[shogi.Gote],
		},
	})

	// 成り確認が必要か判定（クライアントへ促す）
	if needsPromoteDialog(move, side) {
		s.onEvent(Event{
			Type: "PROMOTE_REQUEST",
			Payload: map[string]any{
				"piece": move.Piece.USI(),
				"to":    posToUSI(move.To),
			},
		})
	}

	// 王手チェック
	if shogi.IsCheck(s.Board, s.Turn) {
		kingPos, _ := findKingPos(s.Board, s.Turn)
		s.onEvent(Event{
			Type:    "CHECK",
			Payload: map[string]any{"king_pos": posToUSI(kingPos)},
		})
	}

	// 詰み判定
	if shogi.IsCheckmate(s.Board, s.Hands, s.Turn) {
		winner := shogi.Winner(side.Opponent().String())
		reason := shogi.ReasonCheckmate
		return s.finishGame(ctx, winner, reason)
	}

	// AI対戦ならエンジンに指させる
	if s.Mode == "AI" && s.Turn == shogi.Gote {
		go s.requestAIMove(ctx)
	}

	return nil
}

// Resign は投了処理を行う
func (s *Session) Resign(ctx context.Context, side shogi.Side) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	winner := shogi.Winner(side.Opponent().String())
	return s.finishGame(ctx, winner, shogi.ReasonResign)
}

// HandleTimeout は時間切れを処理する
func (s *Session) HandleTimeout(ctx context.Context, side shogi.Side) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	winner := shogi.Winner(side.Opponent().String())
	return s.finishGame(ctx, winner, shogi.ReasonTimeout)
}

// CurrentSFEN は現在の局面の SFEN を返す
func (s *Session) CurrentSFEN() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return shogi.ToSFEN(s.Board, s.Hands, s.Turn, s.MoveCount)
}

// ── AI 指し手要求 ─────────────────────────────────────────────────────────────

func (s *Session) requestAIMove(ctx context.Context) {
	s.mu.RLock()
	sfen := shogi.InitialSFEN
	moves := strings.Join(s.MoveLog, " ")
	level := s.AILevel
	s.mu.RUnlock()

	bestMove, err := s.engine.BestMove(ctx, sfen, moves, level)
	if err != nil {
		slog.Error("engine.BestMove", "error", err)
		return
	}
	if bestMove == "resign" {
		_ = s.Resign(ctx, shogi.Gote)
		return
	}

	cfg := engine.LevelConfigs()[level]
	if err := s.ApplyMove(ctx, bestMove, shogi.Gote, cfg.ThinkMS); err != nil {
		slog.Error("ApplyMove (AI)", "move", bestMove, "error", err)
	}
}

// ── 終局処理 ─────────────────────────────────────────────────────────────────

func (s *Session) finishGame(ctx context.Context, winner shogi.Winner, reason shogi.EndReason) error {
	s.Status = shogi.StatusFinished
	s.Winner = &winner
	s.EndReason = &reason

	finalSFEN := shogi.ToSFEN(s.Board, s.Hands, s.Turn, s.MoveCount)

	// DB 更新
	go func() {
		if err := s.db.FinishGame(ctx, s.GameID, string(winner), finalSFEN); err != nil {
			slog.Error("FinishGame", "error", err)
		}
	}()

	// エンジン停止
	if s.engine != nil {
		go s.engine.Close()
	}

	s.onEvent(Event{
		Type: "GAME_END",
		Payload: map[string]any{
			"winner": string(winner),
			"reason": string(reason),
			"sfen":   finalSFEN,
		},
	})
	return nil
}

// ── 盤面更新 ─────────────────────────────────────────────────────────────────

func (s *Session) applyToBoard(move shogi.Move, side shogi.Side) {
	if move.Type == shogi.DropMove {
		s.Board.Set(move.To, shogi.Piece{Type: move.Piece, Side: side})
		s.Hands[side][move.Piece]--
	} else {
		captured := s.Board.Get(move.To)
		if captured.Type != shogi.Empty {
			// 取った駒を持ち駒に加える（成り駒は元の駒に戻す）
			rawType := demote(captured.Type)
			s.Hands[side][rawType]++
		}
		piece := s.Board.Get(move.From)
		if move.Promote {
			piece.Type = piece.Type.Promoted()
		}
		s.Board.Set(move.To, piece)
		s.Board.Set(move.From, shogi.NoPiece)
	}
	s.Turn = s.Turn.Opponent()
}

// demote は成り駒を元の駒種に戻す
func demote(pt shogi.PieceType) shogi.PieceType {
	switch pt {
	case shogi.ProPawn:
		return shogi.Pawn
	case shogi.ProLance:
		return shogi.Lance
	case shogi.ProKnight:
		return shogi.Knight
	case shogi.ProSilver:
		return shogi.Silver
	case shogi.ProBishop:
		return shogi.Bishop
	case shogi.ProRook:
		return shogi.Rook
	}
	return pt
}

// ── USI 指し手パーサー ────────────────────────────────────────────────────────

// parseUSIMove は "7g7f", "P*5e", "8h2b+" などを Move に変換する
func parseUSIMove(s string) (shogi.Move, error) {
	if len(s) < 4 {
		return shogi.Move{}, fmt.Errorf("too short: %q", s)
	}

	fileMap := map[byte]int{'9': 1, '8': 2, '7': 3, '6': 4, '5': 5, '4': 6, '3': 7, '2': 8, '1': 9}
	rankMap := map[byte]int{'a': 1, 'b': 2, 'c': 3, 'd': 4, 'e': 5, 'f': 6, 'g': 7, 'h': 8, 'i': 9}
	pieceMap := map[byte]shogi.PieceType{
		'P': shogi.Pawn, 'L': shogi.Lance, 'N': shogi.Knight,
		'S': shogi.Silver, 'G': shogi.Gold, 'B': shogi.Bishop, 'R': shogi.Rook,
	}

	// 打ち手: "P*5e"
	if s[1] == '*' {
		pt, ok := pieceMap[s[0]]
		if !ok {
			return shogi.Move{}, fmt.Errorf("unknown piece: %c", s[0])
		}
		toFile, okF := fileMap[s[2]]
		toRank, okR := rankMap[s[3]]
		if !okF || !okR {
			return shogi.Move{}, fmt.Errorf("invalid drop target: %s", s[2:4])
		}
		return shogi.Move{
			Type:  shogi.DropMove,
			To:    shogi.Position{File: toFile, Rank: toRank},
			Piece: pt,
		}, nil
	}

	// 通常手: "7g7f" or "8h2b+"
	fromFile, ok1 := fileMap[s[0]]
	fromRank, ok2 := rankMap[s[1]]
	toFile, ok3 := fileMap[s[2]]
	toRank, ok4 := rankMap[s[3]]
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return shogi.Move{}, fmt.Errorf("invalid move squares: %q", s)
	}
	promote := len(s) >= 5 && s[4] == '+'

	return shogi.Move{
		Type:    shogi.NormalMove,
		From:    shogi.Position{File: fromFile, Rank: fromRank},
		To:      shogi.Position{File: toFile, Rank: toRank},
		Promote: promote,
	}, nil
}

// ── ヘルパー ─────────────────────────────────────────────────────────────────

func posToUSI(pos shogi.Position) string {
	files := []string{"", "9", "8", "7", "6", "5", "4", "3", "2", "1"}
	ranks := []string{"", "a", "b", "c", "d", "e", "f", "g", "h", "i"}
	return files[pos.File] + ranks[pos.Rank]
}

func needsPromoteDialog(move shogi.Move, side shogi.Side) bool {
	if move.Type == shogi.DropMove || move.Promote {
		return false
	}
	// 成れる駒が敵陣に入っていれば確認
	return move.Piece.CanPromote()
}

func findKingPos(b shogi.Board, side shogi.Side) (shogi.Position, bool) {
	for rank := 1; rank <= 9; rank++ {
		for file := 1; file <= 9; file++ {
			pos := shogi.Position{File: file, Rank: rank}
			p := b.Get(pos)
			if p.Type == shogi.King && p.Side == side {
				return pos, true
			}
		}
	}
	return shogi.Position{}, false
}
