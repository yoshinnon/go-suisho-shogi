// ── 将棋の型 ──────────────────────────────────────────────────────────────────

export type PieceType =
  | 'FU' | 'KY' | 'KE' | 'GI' | 'KI' | 'KA' | 'HI' | 'OU'
  | '+FU' | '+KY' | '+KE' | '+GI' | '+KA' | '+HI'; // 成り駒

export type Side = 'SENTE' | 'GOTE';

export interface Piece {
  type: PieceType;
  side: Side;
}

export interface Position {
  file: number; // 1〜9（右が1）
  rank: number; // 1〜9（上が1）
}

export type Board = (Piece | null)[][]; // [rank-1][file-1]

export type Hand = Partial<Record<PieceType, number>>;

export type GameStatus = 'WAITING' | 'PLAYING' | 'FINISHED' | 'ABORTED';
export type Winner = 'SENTE' | 'GOTE' | 'DRAW';
export type EndReason = 'CHECKMATE' | 'RESIGN' | 'TIMEOUT' | 'ABORT';

// ── ユーザー ──────────────────────────────────────────────────────────────────

export interface User {
  id: string;
  firebaseUid: string;
  nickname: string;
  displayName: string; // nickname || firebaseUid
  email: string;
  avatarUrl: string;
  rating: number;
  createdAt: string;
}

// ── 対局 ──────────────────────────────────────────────────────────────────────

export type GameMode = 'ONLINE' | 'AI' | 'TSUME';

export interface Game {
  id: string;
  senteId: string | null;
  goteId: string | null;
  mode: GameMode;
  status: GameStatus;
  winner: Winner | null;
  timeLimitSec: number;
  senteTimeLeft: number;
  goteTimeLeft: number;
  aiLevel: number | null;
  finalSfen: string | null;
  createdAt: string;
  endedAt: string | null;
}

export interface GameMove {
  moveNumber: number;
  sfenBefore: string;
  sfenAfter: string;
  moveUsi: string;
  elapsedMs: number;
}

// ── Firestore ロビー ──────────────────────────────────────────────────────────

export interface WaitingUser {
  userId: string;
  nickname: string;
  rating: number;
  avatarUrl: string;
  timeLimitSec: number;
  status: 'WAITING' | 'MATCHED';
  createdAt: Date;
  expiresAt: Date;
}

export type MatchRequestStatus = 'PENDING' | 'ACCEPTED' | 'DECLINED' | 'EXPIRED' | 'COMPLETED';

export interface MatchRequest {
  requestId: string;
  fromUserId: string;
  toUserId: string;
  fromNickname: string;
  timeLimitSec: number;
  status: MatchRequestStatus;
  createdAt: Date;
  expiresAt: Date;
}

// ── WebSocket メッセージ ───────────────────────────────────────────────────────

export type WSMessageType =
  | 'GAME_START'
  | 'MOVE_ACK'
  | 'PROMOTE_REQUEST'
  | 'CHECK'
  | 'GAME_END'
  | 'ERROR';

export interface WSMessage<T = unknown> {
  type: WSMessageType;
  payload?: T;
}

export interface MoveAckPayload {
  move: string;
  sfen: string;
  nextTurn: Side;
  senteTimeLeft: number;
  goteTimeLeft: number;
}

export interface GameEndPayload {
  winner: Winner;
  reason: EndReason;
  sfen: string;
}

export interface PromoteRequestPayload {
  piece: PieceType;
  to: string; // "5e" 形式
}
