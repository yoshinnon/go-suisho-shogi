import { create } from 'zustand';
import type {
  Board, Hand, Side, GameStatus, Winner, EndReason,
  Position, PieceType, WSMessage, MoveAckPayload,
  GameEndPayload, PromoteRequestPayload,
} from '../types';

interface PromoteDialog {
  open: boolean;
  piece: PieceType;
  to: string;
  pendingMove: string; // 成り前のUSI手
}

interface GameState {
  gameId: string | null;
  mySide: Side | null;
  board: Board;
  hands: { sente: Hand; gote: Hand };
  currentTurn: Side;
  selectedCell: Position | null;
  legalMoves: Position[];
  timeLeft: { sente: number; gote: number };
  status: GameStatus;
  winner: Winner | null;
  endReason: EndReason | null;
  promoteDialog: PromoteDialog | null;
  ws: WebSocket | null;
  isMyTurn: boolean;

  // アクション
  initGame: (gameId: string, mySide: Side, wsUrl: string) => void;
  selectCell: (pos: Position) => void;
  sendMove: (moveUSI: string) => void;
  sendResign: () => void;
  selectPromote: (promote: boolean) => void;
  handleWSMessage: (msg: WSMessage) => void;
  reset: () => void;
}

const INITIAL_BOARD: Board = parseSFEN(
  'lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL'
);

export const useGameStore = create<GameState>((set, get) => ({
  gameId: null,
  mySide: null,
  board: INITIAL_BOARD,
  hands: { sente: {}, gote: {} },
  currentTurn: 'SENTE',
  selectedCell: null,
  legalMoves: [],
  timeLeft: { sente: 1800000, gote: 1800000 },
  status: 'WAITING',
  winner: null,
  endReason: null,
  promoteDialog: null,
  ws: null,
  isMyTurn: false,

  initGame: (gameId, mySide, wsUrl) => {
    const ws = new WebSocket(wsUrl);

    ws.onmessage = (e) => {
      try {
        const msg: WSMessage = JSON.parse(e.data);
        get().handleWSMessage(msg);
      } catch { /* ignore */ }
    };

    ws.onclose = () => {
      set((s) => ({ ...s, ws: null }));
    };

    set({
      gameId,
      mySide,
      ws,
      status: 'PLAYING',
      isMyTurn: mySide === 'SENTE',
    });
  },

  selectCell: (pos) => {
    const { selectedCell, board, mySide, isMyTurn } = get();
    if (!isMyTurn) return;

    if (selectedCell) {
      // 移動先として確定
      const piece = board[selectedCell.rank - 1][selectedCell.file - 1];
      if (!piece) { set({ selectedCell: null, legalMoves: [] }); return; }

      const moveUSI = posToUSI(selectedCell) + posToUSI(pos);

      // 成り確認が必要か判定
      if (canPromote(piece.type, pos, mySide!)) {
        set({
          promoteDialog: {
            open: true,
            piece: piece.type,
            to: posToUSI(pos),
            pendingMove: moveUSI,
          },
          selectedCell: null,
          legalMoves: [],
        });
        return;
      }

      get().sendMove(moveUSI);
      set({ selectedCell: null, legalMoves: [] });
    } else {
      // 駒を選択
      const piece = board[pos.rank - 1][pos.file - 1];
      if (!piece || piece.side !== mySide) {
        set({ selectedCell: null, legalMoves: [] });
        return;
      }
      set({ selectedCell: pos, legalMoves: [] /* TODO: 合法手計算 */ });
    }
  },

  sendMove: (moveUSI) => {
    const { ws } = get();
    if (!ws || ws.readyState !== WebSocket.OPEN) return;
    ws.send(JSON.stringify({ type: 'MOVE', move: moveUSI, elapsed_ms: 0 }));
  },

  sendResign: () => {
    const { ws } = get();
    if (!ws || ws.readyState !== WebSocket.OPEN) return;
    ws.send(JSON.stringify({ type: 'RESIGN' }));
  },

  selectPromote: (promote) => {
    const { promoteDialog } = get();
    if (!promoteDialog) return;
    const moveUSI = promote
      ? promoteDialog.pendingMove + '+'
      : promoteDialog.pendingMove;
    get().sendMove(moveUSI);
    set({ promoteDialog: null });
  },

  handleWSMessage: (msg) => {
    switch (msg.type) {
      case 'GAME_START': {
        set({ status: 'PLAYING' });
        break;
      }
      case 'MOVE_ACK': {
        const p = msg.payload as MoveAckPayload;
        const newBoard = parseSFEN(p.sfen.split(' ')[0]);
        set({
          board: newBoard,
          currentTurn: p.nextTurn,
          timeLeft: { sente: p.senteTimeLeft, gote: p.goteTimeLeft },
          isMyTurn: p.nextTurn === get().mySide,
          selectedCell: null,
          legalMoves: [],
        });
        break;
      }
      case 'PROMOTE_REQUEST': {
        const p = msg.payload as PromoteRequestPayload;
        set({
          promoteDialog: {
            open: true,
            piece: p.piece,
            to: p.to,
            pendingMove: '',
          },
        });
        break;
      }
      case 'GAME_END': {
        const p = msg.payload as GameEndPayload;
        set({
          status: 'FINISHED',
          winner: p.winner,
          endReason: p.reason,
          isMyTurn: false,
        });
        break;
      }
    }
  },

  reset: () => {
    get().ws?.close();
    set({
      gameId: null, mySide: null, board: INITIAL_BOARD,
      hands: { sente: {}, gote: {} }, currentTurn: 'SENTE',
      selectedCell: null, legalMoves: [], status: 'WAITING',
      winner: null, endReason: null, promoteDialog: null, ws: null, isMyTurn: false,
    });
  },
}));

// ── ヘルパー ─────────────────────────────────────────────────────────────────

function posToUSI(pos: Position): string {
  const files = ['', '9', '8', '7', '6', '5', '4', '3', '2', '1'];
  const ranks = ['', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'];
  return files[pos.file] + ranks[pos.rank];
}

function canPromote(piece: PieceType, to: Position, side: Side): boolean {
  if (piece.startsWith('+')) return false;
  const promotable: PieceType[] = ['FU', 'KY', 'KE', 'GI', 'KA', 'HI'];
  if (!promotable.includes(piece)) return false;
  if (side === 'SENTE') return to.rank <= 3;
  return to.rank >= 7;
}

// 盤面部分のSFENをパース（簡略版）
function parseSFEN(boardStr: string): Board {
  const board: Board = Array.from({ length: 9 }, () => Array(9).fill(null));
  const sfenMap: Record<string, PieceType> = {
    P: 'FU', L: 'KY', N: 'KE', S: 'GI', G: 'KI', B: 'KA', R: 'HI', K: 'OU',
  };

  boardStr.split('/').forEach((row, rankIdx) => {
    let fileIdx = 0;
    let promote = false;
    for (let i = 0; i < row.length; i++) {
      const ch = row[i];
      if (ch === '+') { promote = true; continue; }
      if (ch >= '1' && ch <= '9') { fileIdx += parseInt(ch); promote = false; continue; }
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
