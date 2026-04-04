/**
 * 将棋ロジック（SFENパース・駒の動き）のユニットテスト
 * gameStore.ts の parseSFEN と canPromote を対象とする。
 */

import { describe, it, expect } from 'vitest';

// ── SFEN パーサー（gameStore.ts からインライン抽出して単体テスト可能にする） ──

type PieceType =
  | 'FU' | 'KY' | 'KE' | 'GI' | 'KI' | 'KA' | 'HI' | 'OU'
  | '+FU' | '+KY' | '+KE' | '+GI' | '+KA' | '+HI';
type Side = 'SENTE' | 'GOTE';
interface Piece { type: PieceType; side: Side; }
type Board = (Piece | null)[][];

const sfenMap: Record<string, PieceType> = {
  P: 'FU', L: 'KY', N: 'KE', S: 'GI', G: 'KI', B: 'KA', R: 'HI', K: 'OU',
};

function parseSFEN(boardStr: string): Board {
  const board: Board = Array.from({ length: 9 }, () => Array(9).fill(null));
  boardStr.split('/').forEach((row, rankIdx) => {
    let fileIdx = 0;
    let promote = false;
    for (const ch of row) {
      if (ch === '+')                    { promote = true;  continue; }
      if (ch >= '1' && ch <= '9')        { fileIdx += parseInt(ch); promote = false; continue; }
      const upper = ch.toUpperCase();
      const side: Side = ch === upper ? 'SENTE' : 'GOTE';
      const base = sfenMap[upper];
      if (base) {
        const type: PieceType = promote ? `+${base}` as PieceType : base;
        board[rankIdx][fileIdx] = { type, side };
        fileIdx++;
      }
      promote = false;
    }
  });
  return board;
}

function canPromote(piece: PieceType, toRank: number, side: Side): boolean {
  if (piece.startsWith('+')) return false;
  const promotable: PieceType[] = ['FU', 'KY', 'KE', 'GI', 'KA', 'HI'];
  if (!promotable.includes(piece)) return false;
  return side === 'SENTE' ? toRank <= 3 : toRank >= 7;
}

// ── テスト ────────────────────────────────────────────────────────────────────

const INITIAL_SFEN = 'lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL';

describe('parseSFEN', () => {
  it('初期盤面: 先手の王が9段目5筋にある', () => {
    const board = parseSFEN(INITIAL_SFEN);
    expect(board[8][4]).toEqual({ type: 'OU', side: 'SENTE' });
  });

  it('初期盤面: 後手の王が1段目5筋にある', () => {
    const board = parseSFEN(INITIAL_SFEN);
    expect(board[0][4]).toEqual({ type: 'OU', side: 'GOTE' });
  });

  it('初期盤面: 先手の歩が7段目に9枚並んでいる', () => {
    const board = parseSFEN(INITIAL_SFEN);
    for (let f = 0; f < 9; f++) {
      expect(board[6][f]).toEqual({ type: 'FU', side: 'SENTE' });
    }
  });

  it('初期盤面: 後手の歩が3段目に9枚並んでいる', () => {
    const board = parseSFEN(INITIAL_SFEN);
    for (let f = 0; f < 9; f++) {
      expect(board[2][f]).toEqual({ type: 'FU', side: 'GOTE' });
    }
  });

  it('成り駒: +R（龍）を正しくパースする', () => {
    const board = parseSFEN('4k4/9/9/4+R4/9/9/9/9/4K4');
    expect(board[3][4]).toEqual({ type: '+HI', side: 'SENTE' });
  });

  it('空きマスは null', () => {
    const board = parseSFEN(INITIAL_SFEN);
    expect(board[4][4]).toBeNull();
  });

  it('後手の駒は小文字で表される', () => {
    const board = parseSFEN(INITIAL_SFEN);
    // 後手の飛車は2段目2筋（file=1, rank=1）
    expect(board[1][1]).toEqual({ type: 'HI', side: 'GOTE' });
  });
});

describe('canPromote', () => {
  it('先手の歩: 1〜3段目（敵陣）で成れる', () => {
    expect(canPromote('FU', 1, 'SENTE')).toBe(true);
    expect(canPromote('FU', 3, 'SENTE')).toBe(true);
  });

  it('先手の歩: 4段目以降では成れない', () => {
    expect(canPromote('FU', 4, 'SENTE')).toBe(false);
  });

  it('後手の歩: 7〜9段目（敵陣）で成れる', () => {
    expect(canPromote('FU', 7, 'GOTE')).toBe(true);
    expect(canPromote('FU', 9, 'GOTE')).toBe(true);
  });

  it('後手の歩: 6段目以前では成れない', () => {
    expect(canPromote('FU', 6, 'GOTE')).toBe(false);
  });

  it('金は成れない', () => {
    expect(canPromote('KI', 1, 'SENTE')).toBe(false);
  });

  it('王は成れない', () => {
    expect(canPromote('OU', 1, 'SENTE')).toBe(false);
  });

  it('すでに成り駒は成れない', () => {
    expect(canPromote('+HI', 1, 'SENTE')).toBe(false);
    expect(canPromote('+FU', 1, 'SENTE')).toBe(false);
  });

  it('角・飛は成れる', () => {
    expect(canPromote('KA', 2, 'SENTE')).toBe(true);
    expect(canPromote('HI', 2, 'SENTE')).toBe(true);
  });
});
