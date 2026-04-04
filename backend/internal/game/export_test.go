package game

// テストから内部関数にアクセスするためのエクスポート

// ParseUSIMove をテストから呼び出せるように公開
func ParseUSIMove(s string) (Move, error) {
	return parseUSIMove(s)
}

// PosToUSI をテストから呼び出せるように公開
func PosToUSI(pos Position) string {
	return posToUSI(pos)
}

// NewSessionForTest はDBなしでテスト用セッションを作成する
func NewSessionForTest(gameID, mode string, timeLimitSec, aiLevel int, onEvent func(Event)) *Session {
	return NewSession(gameID, mode, timeLimitSec, aiLevel, nil, nil, onEvent)
}

// Move と Position の型エイリアス（テストパッケージから参照するため）
type Move = shogi.Move
type Position = shogi.Position
