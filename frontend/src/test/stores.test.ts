/**
 * Zustand ストアのユニットテスト
 * Firebase・APIはsetup.tsでモック化済み
 */

import { describe, it, expect, beforeEach } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import { useLobbyStore } from '../stores/lobbyStore';
import { useGameStore } from '../stores/gameStore';

// ── LobbyStore ────────────────────────────────────────────────────────────────

describe('lobbyStore', () => {
  beforeEach(() => {
    useLobbyStore.setState({
      waitingUsers: [],
      myStatus: 'IDLE',
      incomingRequest: null,
      outgoingRequestId: null,
      error: null,
      _unsubWaiting: null,
      _unsubRequest: null,
    });
  });

  it('初期状態: myStatus は IDLE', () => {
    const { result } = renderHook(() => useLobbyStore());
    expect(result.current.myStatus).toBe('IDLE');
  });

  it('初期状態: waitingUsers は空配列', () => {
    const { result } = renderHook(() => useLobbyStore());
    expect(result.current.waitingUsers).toHaveLength(0);
  });

  it('clearError: error を null にする', () => {
    useLobbyStore.setState({ error: 'テストエラー' });
    const { result } = renderHook(() => useLobbyStore());
    act(() => { result.current.clearError(); });
    expect(result.current.error).toBeNull();
  });

  it('waitingUsers にユーザーをセットできる', () => {
    const mockUser = {
      userId: 'user-1',
      nickname: 'テストユーザー',
      rating: 1500,
      avatarUrl: '',
      timeLimitSec: 1800,
      status: 'WAITING' as const,
      createdAt: new Date(),
      expiresAt: new Date(Date.now() + 600_000),
    };
    useLobbyStore.setState({ waitingUsers: [mockUser] });
    const { result } = renderHook(() => useLobbyStore());
    expect(result.current.waitingUsers).toHaveLength(1);
    expect(result.current.waitingUsers[0].nickname).toBe('テストユーザー');
  });

  it('enterWaitingRoom: myStatus が WAITING になる', async () => {
    const { result } = renderHook(() => useLobbyStore());
    await act(async () => { await result.current.enterWaitingRoom(1800); });
    expect(result.current.myStatus).toBe('WAITING');
  });

  it('leaveWaitingRoom: myStatus が IDLE に戻る', async () => {
    useLobbyStore.setState({ myStatus: 'WAITING' });
    const { result } = renderHook(() => useLobbyStore());
    await act(async () => { await result.current.leaveWaitingRoom(); });
    expect(result.current.myStatus).toBe('IDLE');
  });
});

// ── GameStore ─────────────────────────────────────────────────────────────────

describe('gameStore', () => {
  beforeEach(() => {
    useGameStore.getState().reset();
  });

  it('初期状態: status は WAITING', () => {
    const { result } = renderHook(() => useGameStore());
    expect(result.current.status).toBe('WAITING');
  });

  it('初期状態: currentTurn は SENTE', () => {
    const { result } = renderHook(() => useGameStore());
    expect(result.current.currentTurn).toBe('SENTE');
  });

  it('初期状態: board は 9x9 の配列', () => {
    const { result } = renderHook(() => useGameStore());
    expect(result.current.board).toHaveLength(9);
    expect(result.current.board[0]).toHaveLength(9);
  });

  it('初期状態: 先手の持ち駒は空', () => {
    const { result } = renderHook(() => useGameStore());
    expect(result.current.hands.sente).toEqual({});
  });

  it('handleWSMessage GAME_END: status・winner・endReason が更新される', () => {
    const { result } = renderHook(() => useGameStore());

    act(() => {
      useGameStore.setState({ status: 'PLAYING', mySide: 'SENTE' });
      result.current.handleWSMessage({
        type: 'GAME_END',
        payload: { winner: 'SENTE', reason: 'CHECKMATE', sfen: 'test' },
      });
    });

    expect(result.current.status).toBe('FINISHED');
    expect(result.current.winner).toBe('SENTE');
    expect(result.current.endReason).toBe('CHECKMATE');
    expect(result.current.isMyTurn).toBe(false);
  });

  it('handleWSMessage GAME_END: 敗北時も正しく更新される', () => {
    const { result } = renderHook(() => useGameStore());

    act(() => {
      useGameStore.setState({ status: 'PLAYING', mySide: 'SENTE' });
      result.current.handleWSMessage({
        type: 'GAME_END',
        payload: { winner: 'GOTE', reason: 'RESIGN', sfen: 'test' },
      });
    });

    expect(result.current.winner).toBe('GOTE');
    expect(result.current.endReason).toBe('RESIGN');
  });

  it('handleWSMessage MOVE_ACK: currentTurn と timeLeft が更新される', () => {
    const { result } = renderHook(() => useGameStore());

    act(() => {
      useGameStore.setState({ status: 'PLAYING', mySide: 'SENTE', currentTurn: 'SENTE' });
      result.current.handleWSMessage({
        type: 'MOVE_ACK',
        payload: {
          move: '7g7f',
          sfen: 'lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPP/1B5R1/LNSGKGSNL w - 2',
          nextTurn: 'GOTE',
          senteTimeLeft: 1790000,
          goteTimeLeft:  1800000,
        },
      });
    });

    expect(result.current.currentTurn).toBe('GOTE');
    expect(result.current.timeLeft.sente).toBe(1790000);
    expect(result.current.isMyTurn).toBe(false);
  });

  it('handleWSMessage MOVE_ACK: SENTE の手番に戻ると isMyTurn=true', () => {
    const { result } = renderHook(() => useGameStore());

    act(() => {
      useGameStore.setState({ mySide: 'SENTE' });
      result.current.handleWSMessage({
        type: 'MOVE_ACK',
        payload: {
          move: '3c3d',
          sfen: 'test',
          nextTurn: 'SENTE',
          senteTimeLeft: 1800000,
          goteTimeLeft:  1790000,
        },
      });
    });

    expect(result.current.isMyTurn).toBe(true);
  });

  it('reset: 全状態が初期値に戻る', () => {
    useGameStore.setState({ gameId: 'test-123', status: 'PLAYING', winner: 'SENTE' });
    const { result } = renderHook(() => useGameStore());
    act(() => { result.current.reset(); });
    expect(result.current.gameId).toBeNull();
    expect(result.current.status).toBe('WAITING');
    expect(result.current.winner).toBeNull();
  });

  it('sendResign: WebSocketが未接続の場合は何もしない', () => {
    useGameStore.setState({ ws: null });
    const { result } = renderHook(() => useGameStore());
    // エラーなく実行できることを確認
    expect(() => act(() => { result.current.sendResign(); })).not.toThrow();
  });
});
