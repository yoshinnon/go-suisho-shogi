import { create } from 'zustand';
import {
  collection, onSnapshot, query,
  where, orderBy, limit, Timestamp,
} from 'firebase/firestore';
import { db } from '../lib/firebase';
import { api } from '../lib/api';
import type { WaitingUser, MatchRequest, MatchRequestStatus } from '../types';

interface LobbyState {
  waitingUsers: WaitingUser[];
  myStatus: 'IDLE' | 'WAITING' | 'MATCHED';
  incomingRequest: MatchRequest | null;
  outgoingRequestId: string | null;
  error: string | null;

  // Firestoreリスナーの購読解除関数
  _unsubWaiting: (() => void) | null;
  _unsubRequest: (() => void) | null;

  enterWaitingRoom: (timeLimitSec: number) => Promise<void>;
  leaveWaitingRoom: () => Promise<void>;
  sendMatchRequest: (toUserId: string, timeLimitSec: number) => Promise<string>;
  acceptRequest: (requestId: string) => Promise<{ gameId: string; wsUrl: string; gameToken: string }>;
  declineRequest: (requestId: string) => Promise<void>;
  subscribeWaiting: () => void;
  subscribeMyRequest: (myUserId: string) => void;
  unsubscribeAll: () => void;
  clearError: () => void;
}

export const useLobbyStore = create<LobbyState>((set, get) => ({
  waitingUsers: [],
  myStatus: 'IDLE',
  incomingRequest: null,
  outgoingRequestId: null,
  error: null,
  _unsubWaiting: null,
  _unsubRequest: null,

  // ── 待機部屋入室 ─────────────────────────────────────────────────────────
  enterWaitingRoom: async (timeLimitSec) => {
    try {
      await api.lobby.enter(timeLimitSec);
      set({ myStatus: 'WAITING', error: null });
    } catch (e) {
      set({ error: e instanceof Error ? e.message : '入室に失敗しました' });
      throw e;
    }
  },

  // ── 待機部屋退出 ─────────────────────────────────────────────────────────
  leaveWaitingRoom: async () => {
    try {
      await api.lobby.leave();
      set({ myStatus: 'IDLE', error: null });
    } catch (e) {
      set({ error: e instanceof Error ? e.message : '退出に失敗しました' });
    }
  },

  // ── 対戦申請 ─────────────────────────────────────────────────────────────
  sendMatchRequest: async (toUserId, timeLimitSec) => {
    const res = await api.lobby.sendRequest(toUserId, timeLimitSec);
    set({ outgoingRequestId: res.request_id });
    return res.request_id;
  },

  // ── 対戦承諾 → 対局開始 ──────────────────────────────────────────────────
  acceptRequest: async (requestId) => {
    // Firestoreのステータスを ACCEPTED に更新（バックエンド経由）
    const res = await api.games.start(requestId);
    set({ myStatus: 'MATCHED', incomingRequest: null });
    return {
      gameId:    res.game_id,
      wsUrl:     res.ws_url,
      gameToken: res.game_token,
    };
  },

  // ── 対戦拒否 ─────────────────────────────────────────────────────────────
  declineRequest: async (_requestId) => {
    set({ incomingRequest: null });
    // バックエンドに declined を通知（省略: Firestoreを直接更新）
  },

  // ── Firestore: 待機ユーザーリストをリアルタイム購読 ──────────────────────
  subscribeWaiting: () => {
    const q = query(
      collection(db, 'waiting_users'),
      where('status', '==', 'WAITING'),
      orderBy('created_at', 'asc'),
      limit(50)
    );
    const unsub = onSnapshot(q, (snapshot) => {
      const users: WaitingUser[] = snapshot.docs.map((d) => {
        const data = d.data();
        return {
          userId:       data.user_id,
          nickname:     data.nickname,
          rating:       data.rating,
          avatarUrl:    data.avatar_url ?? '',
          timeLimitSec: data.time_limit_sec,
          status:       data.status,
          createdAt:    (data.created_at as Timestamp).toDate(),
          expiresAt:    (data.expires_at as Timestamp).toDate(),
        };
      });
      set({ waitingUsers: users });
    });
    set({ _unsubWaiting: unsub });
  },

  // ── Firestore: 自分宛てのマッチング申請をリアルタイム購読 ────────────────
  subscribeMyRequest: (myUserId) => {
    const q = query(
      collection(db, 'match_requests'),
      where('to_user_id', '==', myUserId),
      where('status', '==', 'PENDING'),
      limit(1)
    );
    const unsub = onSnapshot(q, (snapshot) => {
      if (snapshot.empty) {
        set({ incomingRequest: null });
        return;
      }
      const data = snapshot.docs[0].data();
      const req: MatchRequest = {
        requestId:    data.request_id,
        fromUserId:   data.from_user_id,
        toUserId:     data.to_user_id,
        fromNickname: data.from_nickname,
        timeLimitSec: data.time_limit_sec,
        status:       data.status as MatchRequestStatus,
        createdAt:    (data.created_at as Timestamp).toDate(),
        expiresAt:    (data.expires_at as Timestamp).toDate(),
      };
      set({ incomingRequest: req });
    });
    set({ _unsubRequest: unsub });
  },

  // ── 全購読解除 ────────────────────────────────────────────────────────────
  unsubscribeAll: () => {
    get()._unsubWaiting?.();
    get()._unsubRequest?.();
    set({ _unsubWaiting: null, _unsubRequest: null });
  },

  clearError: () => set({ error: null }),
}));
