package shogi

import "errors"

// ── エラー定義 ─────────────────────────────────────────────────────────────────

var (
	ErrNifu          = errors.New("二歩")
	ErrPuchiFuzume   = errors.New("打ち歩詰め")
	ErrKingInCheck   = errors.New("王手放置")
	ErrIllegalMove   = errors.New("不正な指し手")
	ErrMustPromote   = errors.New("強制成りが必要です")
	ErrCannotDrop    = errors.New("その駒は打てません")
)

// ── ルール判定 ─────────────────────────────────────────────────────────────────

// ValidateMove は指し手の合法性を検証する。
// エラーが nil であれば合法手。
func ValidateMove(b Board, hands [2]Hand, move Move, side Side) error {
	if move.Type == DropMove {
		return validateDrop(b, hands, move, side)
	}
	return validateNormal(b, move, side)
}

// validateNormal は盤上の駒を移動する手を検証する
func validateNormal(b Board, move Move, side Side) error {
	piece := b.Get(move.From)

	// 移動元に自分の駒があるか
	if piece.Type == Empty || piece.Side != side {
		return ErrIllegalMove
	}

	// 移動先に自分の駒がないか
	dest := b.Get(move.To)
	if dest.Type != Empty && dest.Side == side {
		return ErrIllegalMove
	}

	// 駒の動きとして合法か
	if !isReachable(b, move.From, move.To, piece) {
		return ErrIllegalMove
	}

	// 強制成り判定（歩・香: 最終段、桂: 最終2段）
	if !move.Promote && mustPromote(piece, move.To, side) {
		return ErrMustPromote
	}

	// 移動後に自玉が王手になっていないか
	nb := applyMove(b, move, side)
	if isInCheck(nb, side) {
		return ErrKingInCheck
	}

	return nil
}

// validateDrop は駒を打つ手を検証する
func validateDrop(b Board, hands [2]Hand, move Move, side Side) error {
	// 持ち駒に該当駒があるか
	if hands[side][move.Piece] <= 0 {
		return ErrCannotDrop
	}

	// 打つ先が空きマスか
	if b.Get(move.To).Type != Empty {
		return ErrIllegalMove
	}

	// 二歩判定（歩のみ）
	if move.Piece == Pawn {
		if isNifu(b, move.To.File, side) {
			return ErrNifu
		}
	}

	// 打ち歩詰め判定（歩のみ）
	if move.Piece == Pawn {
		nb := applyDrop(b, hands, move, side)
		if isPuchiFuzume(nb, hands, move, side) {
			return ErrPuchiFuzume
		}
	}

	// 行き所のない駒の判定
	if !canMoveLater(move.Piece, move.To, side) {
		return ErrIllegalMove
	}

	// 打った後に自玉が王手になっていないか
	nb := applyDrop(b, hands, move, side)
	if isInCheck(nb, side) {
		return ErrKingInCheck
	}

	return nil
}

// ── 詰み・王手判定 ────────────────────────────────────────────────────────────

// IsCheckmate は side が詰んでいるかを判定する
func IsCheckmate(b Board, hands [2]Hand, side Side) bool {
	if !isInCheck(b, side) {
		return false
	}
	return !hasLegalMove(b, hands, side)
}

// IsCheck は side の玉が王手されているかを判定する
func IsCheck(b Board, side Side) bool {
	return isInCheck(b, side)
}

// ── 内部実装 ──────────────────────────────────────────────────────────────────

// isInCheck は side の玉が相手に攻められているか判定する
func isInCheck(b Board, side Side) bool {
	kingPos, found := findKing(b, side)
	if !found {
		return false
	}
	return isAttackedBy(b, kingPos, side.Opponent())
}

// findKing は side の王の位置を返す
func findKing(b Board, side Side) (Position, bool) {
	for rank := 1; rank <= 9; rank++ {
		for file := 1; file <= 9; file++ {
			pos := Position{File: file, Rank: rank}
			p := b.Get(pos)
			if p.Type == King && p.Side == side {
				return pos, true
			}
		}
	}
	return Position{}, false
}

// isAttackedBy は pos が attacker 側に攻められているか判定する
func isAttackedBy(b Board, pos Position, attacker Side) bool {
	for rank := 1; rank <= 9; rank++ {
		for file := 1; file <= 9; file++ {
			from := Position{File: file, Rank: rank}
			p := b.Get(from)
			if p.Type == Empty || p.Side != attacker {
				continue
			}
			if isReachable(b, from, pos, p) {
				return true
			}
		}
	}
	return false
}

// isNifu は指定した筋に side の歩がすでにあるか判定する
func isNifu(b Board, file int, side Side) bool {
	for rank := 1; rank <= 9; rank++ {
		p := b.Get(Position{File: file, Rank: rank})
		if p.Type == Pawn && p.Side == side {
			return true
		}
	}
	return false
}

// isPuchiFuzume は歩を打って即詰みになるか判定する（打ち歩詰め）
func isPuchiFuzume(b Board, hands [2]Hand, move Move, side Side) bool {
	opp := side.Opponent()
	return IsCheckmate(b, hands, opp)
}

// mustPromote は駒が強制的に成る必要があるか判定する
func mustPromote(p Piece, to Position, side Side) bool {
	if side == Sente {
		switch p.Type {
		case Pawn, Lance:
			return to.Rank == 1
		case Knight:
			return to.Rank <= 2
		}
	} else {
		switch p.Type {
		case Pawn, Lance:
			return to.Rank == 9
		case Knight:
			return to.Rank >= 8
		}
	}
	return false
}

// canMoveLater は打った後に動ける手が存在するか（行き所のない駒の判定）
func canMoveLater(pt PieceType, to Position, side Side) bool {
	if side == Sente {
		switch pt {
		case Pawn, Lance:
			return to.Rank > 1
		case Knight:
			return to.Rank > 2
		}
	} else {
		switch pt {
		case Pawn, Lance:
			return to.Rank < 9
		case Knight:
			return to.Rank < 8
		}
	}
	return true
}

// hasLegalMove は side が合法手を1つでも持つか判定する
func hasLegalMove(b Board, hands [2]Hand, side Side) bool {
	// 盤上の駒の移動
	for rank := 1; rank <= 9; rank++ {
		for file := 1; file <= 9; file++ {
			from := Position{File: file, Rank: rank}
			p := b.Get(from)
			if p.Type == Empty || p.Side != side {
				continue
			}
			for tr := 1; tr <= 9; tr++ {
				for tf := 1; tf <= 9; tf++ {
					to := Position{File: tf, Rank: tr}
					for _, promote := range []bool{false, true} {
						m := Move{Type: NormalMove, From: from, To: to, Promote: promote}
						if validateNormal(b, m, side) == nil {
							return true
						}
					}
				}
			}
		}
	}
	// 持ち駒の打ち
	for pt, cnt := range hands[side] {
		if cnt <= 0 {
			continue
		}
		for rank := 1; rank <= 9; rank++ {
			for file := 1; file <= 9; file++ {
				to := Position{File: file, Rank: rank}
				m := Move{Type: DropMove, To: to, Piece: pt}
				if validateDrop(b, hands, m, side) == nil {
					return true
				}
			}
		}
	}
	return false
}

// applyMove は盤面に指し手を適用した新しい盤面を返す（破壊的変更なし）
func applyMove(b Board, move Move, side Side) Board {
	nb := b
	piece := nb.Get(move.From)
	nb.Set(move.From, NoPiece)
	if move.Promote {
		piece.Type = piece.Type.Promoted()
	}
	nb.Set(move.To, piece)
	return nb
}

// applyDrop は打ち手を適用した新しい盤面を返す
func applyDrop(b Board, hands [2]Hand, move Move, side Side) Board {
	nb := b
	nb.Set(move.To, Piece{Type: move.Piece, Side: side})
	return nb
}

// isReachable は piece が from から to へ移動できるか判定する（簡略版）
// 完全実装では各駒の移動範囲・障害物チェックを行う
func isReachable(b Board, from, to Position, piece Piece) bool {
	if from == to {
		return false
	}
	df := to.File - from.File
	dr := to.Rank - from.Rank

	// 先手基準（後手は反転）
	if piece.Side == Gote {
		dr = -dr
		df = -df
	}

	switch piece.Type {
	case Pawn:
		return df == 0 && dr == -1
	case Lance:
		if df != 0 || dr >= 0 {
			return false
		}
		return isPathClear(b, from, to)
	case Knight:
		return (df == 1 || df == -1) && dr == -2
	case Silver:
		return (abs(df) <= 1 && abs(dr) <= 1) &&
			!(df == 0 && dr == 1) &&
			!(df == 1 && dr == 1 && false) // 真横・真後ろ以外
	case Gold, ProPawn, ProLance, ProKnight, ProSilver:
		return isGoldMove(df, dr)
	case Bishop:
		if abs(df) != abs(dr) {
			return false
		}
		return isPathClear(b, from, to)
	case Rook:
		if df != 0 && dr != 0 {
			return false
		}
		return isPathClear(b, from, to)
	case King:
		return abs(df) <= 1 && abs(dr) <= 1
	case ProBishop:
		if abs(df) <= 1 && abs(dr) <= 1 {
			return true
		}
		if abs(df) != abs(dr) {
			return false
		}
		return isPathClear(b, from, to)
	case ProRook:
		if abs(df) <= 1 && abs(dr) <= 1 {
			return true
		}
		if df != 0 && dr != 0 {
			return false
		}
		return isPathClear(b, from, to)
	}
	return false
}

func isGoldMove(df, dr int) bool {
	// 金の動き: 前・左前・右前・左・右・後ろ（斜め後ろ以外）
	return (abs(df) <= 1 && abs(dr) <= 1) && !(abs(df) == 1 && dr == 1)
}

func isPathClear(b Board, from, to Position) bool {
	df := sign(to.File - from.File)
	dr := sign(to.Rank - from.Rank)
	cur := Position{File: from.File + df, Rank: from.Rank + dr}
	for cur != to {
		if b.Get(cur).Type != Empty {
			return false
		}
		cur.File += df
		cur.Rank += dr
	}
	return true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sign(x int) int {
	if x > 0 {
		return 1
	} else if x < 0 {
		return -1
	}
	return 0
}
