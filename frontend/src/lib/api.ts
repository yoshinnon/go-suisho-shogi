import { auth } from './firebase';

const BASE_URL = import.meta.env.VITE_API_BASE_URL ?? '';

async function getIdToken(): Promise<string> {
  const user = auth.currentUser;
  if (!user) throw new Error('Not authenticated');
  return user.getIdToken();
}

async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = await getIdToken();
  const res = await fetch(`${BASE_URL}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
      ...options.headers,
    },
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(err.error ?? 'API error');
  }
  return res.json();
}

// ── 認証 ─────────────────────────────────────────────────────────────────────

export const api = {
  auth: {
    verify: () => request<{ id: string; nickname: string; rating: number }>
      ('/api/v1/auth/verify', { method: 'POST' }),
  },

  // ── ユーザー ────────────────────────────────────────────────────────────────
  users: {
    me: () => request<import('../types').User>('/api/v1/users/me'),
    updateMe: (body: { nickname: string; avatar_url?: string }) =>
      request<import('../types').User>('/api/v1/users/me', {
        method: 'PUT',
        body: JSON.stringify(body),
      }),
    myGames: (params?: { limit?: number; offset?: number }) => {
      const q = new URLSearchParams();
      if (params?.limit)  q.set('limit',  String(params.limit));
      if (params?.offset) q.set('offset', String(params.offset));
      return request<{ games: import('../types').Game[] }>(
        `/api/v1/users/me/games?${q}`
      );
    },
  },

  // ── 対局 ────────────────────────────────────────────────────────────────────
  games: {
    get: (id: string) =>
      request<{ game: import('../types').Game; moves: import('../types').GameMove[] }>(
        `/api/v1/games/${id}`
      ),
    createAI: (aiLevel: number, timeLimitSec: number) =>
      request<{ game: import('../types').Game }>('/api/v1/games/ai', {
        method: 'POST',
        body: JSON.stringify({ ai_level: aiLevel, time_limit_sec: timeLimitSec }),
      }),
    start: (matchRequestId: string) =>
      request<{ game_id: string; game_token: string; ws_url: string; sente_id: string; gote_id: string }>(
        '/api/v1/games/start',
        { method: 'POST', body: JSON.stringify({ match_request_id: matchRequestId }) }
      ),
  },

  // ── ロビー ──────────────────────────────────────────────────────────────────
  lobby: {
    enter: (timeLimitSec: number) =>
      request<{ status: string }>('/api/v1/lobby/enter', {
        method: 'POST',
        body: JSON.stringify({ time_limit_sec: timeLimitSec }),
      }),
    leave: () =>
      request<{ status: string }>('/api/v1/lobby/leave', { method: 'DELETE' }),
    sendRequest: (toUserId: string, timeLimitSec: number) =>
      request<{ request_id: string }>('/api/v1/lobby/request', {
        method: 'POST',
        body: JSON.stringify({ to_user_id: toUserId, time_limit_sec: timeLimitSec }),
      }),
  },

  // ── 詰将棋 ──────────────────────────────────────────────────────────────────
  tsume: {
    list: (difficulty?: number) => {
      const q = difficulty ? `?difficulty=${difficulty}` : '';
      return request<{ problems: unknown[] }>(`/api/v1/tsumeshogi${q}`);
    },
    get: (id: string) => request<unknown>(`/api/v1/tsumeshogi/${id}`),
    submitResult: (id: string, solved: boolean, elapsedSec: number) =>
      request<unknown>(`/api/v1/tsumeshogi/${id}/result`, {
        method: 'POST',
        body: JSON.stringify({ solved, elapsed_sec: elapsedSec }),
      }),
  },
};
