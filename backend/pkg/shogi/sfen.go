package shogi

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseSFEN は SFEN 文字列を Board と Hand に変換する
// 例: "lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL b - 1"
func ParseSFEN(sfen string) (Board, [2]Hand, Side, error) {
	parts := strings.Fields(sfen)
	if len(parts) < 3 {
		return Board{}, [2]Hand{}, Sente, fmt.Errorf("invalid SFEN: %q", sfen)
	}

	board, err := parseSFENBoard(parts[0])
	if err != nil {
		return Board{}, [2]Hand{}, Sente, err
	}

	var side Side
	switch parts[1] {
	case "b":
		side = Sente
	case "w":
		side = Gote
	default:
		return Board{}, [2]Hand{}, Sente, fmt.Errorf("invalid side: %q", parts[1])
	}

	hands, err := parseSFENHands(parts[2])
	if err != nil {
		return Board{}, [2]Hand{}, Sente, err
	}

	return board, hands, side, nil
}

func parseSFENBoard(s string) (Board, error) {
	var b Board
	ranks := strings.Split(s, "/")
	if len(ranks) != 9 {
		return b, fmt.Errorf("invalid board ranks: %d", len(ranks))
	}

	sfenPiece := map[byte]PieceType{
		'P': Pawn, 'L': Lance, 'N': Knight, 'S': Silver,
		'G': Gold, 'B': Bishop, 'R': Rook, 'K': King,
	}

	for rankIdx, rankStr := range ranks {
		fileIdx := 0
		promote := false
		for i := 0; i < len(rankStr); i++ {
			ch := rankStr[i]
			if ch == '+' {
				promote = true
				continue
			}
			if ch >= '1' && ch <= '9' {
				fileIdx += int(ch - '0')
				promote = false
				continue
			}
			side := Sente
			if ch >= 'a' && ch <= 'z' {
				side = Gote
				ch -= 32
			}
			pt, ok := sfenPiece[ch]
			if !ok {
				return b, fmt.Errorf("unknown piece: %c", ch)
			}
			if promote {
				pt = pt.Promoted()
				promote = false
			}
			b[rankIdx][fileIdx] = Piece{Type: pt, Side: side}
			fileIdx++
		}
	}
	return b, nil
}

func parseSFENHands(s string) ([2]Hand, error) {
	hands := [2]Hand{NewHand(), NewHand()}
	if s == "-" {
		return hands, nil
	}

	sfenPiece := map[byte]PieceType{
		'P': Pawn, 'L': Lance, 'N': Knight, 'S': Silver,
		'G': Gold, 'B': Bishop, 'R': Rook,
	}

	i := 0
	for i < len(s) {
		count := 1
		if s[i] >= '0' && s[i] <= '9' {
			j := i
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			count, _ = strconv.Atoi(s[i:j])
			i = j
		}
		if i >= len(s) {
			break
		}
		ch := s[i]
		side := Sente
		if ch >= 'a' && ch <= 'z' {
			side = Gote
			ch -= 32
		}
		pt, ok := sfenPiece[ch]
		if !ok {
			return hands, fmt.Errorf("unknown hand piece: %c", s[i])
		}
		hands[side][pt] += count
		i++
	}
	return hands, nil
}

// ToSFEN は Board と Hand を SFEN 文字列に変換する
func ToSFEN(b Board, hands [2]Hand, side Side, moveCount int) string {
	// 盤面
	var sb strings.Builder
	for rank := 0; rank < 9; rank++ {
		empty := 0
		for file := 0; file < 9; file++ {
			p := b[rank][file]
			if p.Type == Empty {
				empty++
				continue
			}
			if empty > 0 {
				sb.WriteByte(byte('0' + empty))
				empty = 0
			}
			ch := p.Type.USI()
			if p.Side == Gote {
				ch = strings.ToLower(ch)
			}
			sb.WriteString(ch)
		}
		if empty > 0 {
			sb.WriteByte(byte('0' + empty))
		}
		if rank < 8 {
			sb.WriteByte('/')
		}
	}

	// 手番
	if side == Sente {
		sb.WriteString(" b ")
	} else {
		sb.WriteString(" w ")
	}

	// 持ち駒
	handOrder := []PieceType{Rook, Bishop, Gold, Silver, Knight, Lance, Pawn}
	handStr := ""
	for _, side := range []Side{Sente, Gote} {
		for _, pt := range handOrder {
			cnt := hands[side][pt]
			if cnt == 0 {
				continue
			}
			ch := pt.USI()
			if side == Gote {
				ch = strings.ToLower(ch)
			}
			if cnt > 1 {
				handStr += strconv.Itoa(cnt)
			}
			handStr += ch
		}
	}
	if handStr == "" {
		handStr = "-"
	}
	sb.WriteString(handStr)
	sb.WriteString(fmt.Sprintf(" %d", moveCount))

	return sb.String()
}

// InitialSFEN は平手初期局面の SFEN を返す
const InitialSFEN = "lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL b - 1"
