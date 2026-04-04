import '@testing-library/jest-dom';
import { vi } from 'vitest';

// ── Firebase をモック化（テスト環境では実際のFirebaseに接続しない） ──────────
vi.mock('../lib/firebase', () => ({
  app:  {},
  auth: {
    currentUser: null,
    onAuthStateChanged: vi.fn(() => () => {}),
  },
  db: {},
}));

// ── firebase/auth をモック化 ─────────────────────────────────────────────────
vi.mock('firebase/auth', () => ({
  getAuth:                      vi.fn(() => ({ currentUser: null })),
  signInWithEmailAndPassword:   vi.fn(),
  createUserWithEmailAndPassword: vi.fn(),
  signOut:                      vi.fn(),
  onAuthStateChanged:           vi.fn(() => () => {}),
  FirebaseError:                class FirebaseError extends Error {
                                  code: string;
                                  constructor(code: string, message: string) {
                                    super(message);
                                    this.code = code;
                                    this.name = 'FirebaseError';
                                  }
                                },
}));

// ── firebase/firestore をモック化 ────────────────────────────────────────────
vi.mock('firebase/firestore', () => ({
  getFirestore:  vi.fn(() => ({})),
  collection:    vi.fn(),
  doc:           vi.fn(),
  onSnapshot:    vi.fn(() => () => {}),
  query:         vi.fn(),
  where:         vi.fn(),
  orderBy:       vi.fn(),
  limit:         vi.fn(),
  Timestamp:     { now: vi.fn(() => ({ toDate: () => new Date() })) },
}));

// ── API クライアントをモック化 ───────────────────────────────────────────────
vi.mock('../lib/api', () => ({
  api: {
    auth:  { verify: vi.fn() },
    users: {
      me:      vi.fn(),
      updateMe: vi.fn(),
      myGames: vi.fn(() => Promise.resolve({ games: [] })),
    },
    games: {
      get:      vi.fn(),
      createAI: vi.fn(),
      start:    vi.fn(() => Promise.resolve({
        game_id: 'test-game-id',
        game_token: 'test-token',
        ws_url: '/ws/game/test-game-id?token=test-token',
        sente_id: 'user-1',
        gote_id:  'user-2',
      })),
    },
    lobby: {
      enter:       vi.fn(() => Promise.resolve({ status: 'waiting' })),
      leave:       vi.fn(() => Promise.resolve({ status: 'left' })),
      sendRequest: vi.fn(() => Promise.resolve({ request_id: 'req-1' })),
    },
    tsume: {
      list:         vi.fn(() => Promise.resolve({ problems: [] })),
      get:          vi.fn(),
      submitResult: vi.fn(),
    },
  },
}));
