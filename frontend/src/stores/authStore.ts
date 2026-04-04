import { create } from 'zustand';
import {
  signInWithEmailAndPassword,
  createUserWithEmailAndPassword,
  signOut,
  onAuthStateChanged,
  User as FirebaseUser,
} from 'firebase/auth';
import { auth } from '../lib/firebase';
import { api } from '../lib/api';
import type { User } from '../types';

/** エラーオブジェクトからメッセージ文字列を安全に取り出す */
function getErrorMessage(e: unknown, fallback: string): string {
  if (e instanceof Error) return e.message;
  return fallback;
}

interface AuthState {
  firebaseUser: FirebaseUser | null;
  user: User | null;
  loading: boolean;
  error: string | null;

  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  logOut: () => Promise<void>;
  refreshUser: () => Promise<void>;
  clearError: () => void;
  initAuthListener: () => () => void;
}

export const useAuthStore = create<AuthState>((set, get) => ({
  firebaseUser: null,
  user: null,
  loading: true,
  error: null,

  signIn: async (email, password) => {
    set({ error: null });
    try {
      await signInWithEmailAndPassword(auth, email, password);
    } catch (e) {
      set({ error: getErrorMessage(e, 'ログインに失敗しました') });
      throw e;
    }
  },

  signUp: async (email, password) => {
    set({ error: null });
    try {
      await createUserWithEmailAndPassword(auth, email, password);
    } catch (e) {
      set({ error: getErrorMessage(e, '登録に失敗しました') });
      throw e;
    }
  },

  logOut: async () => {
    await signOut(auth);
    set({ firebaseUser: null, user: null });
  },

  refreshUser: async () => {
    try {
      const user = await api.users.me();
      set({ user });
    } catch {
      /* ignore */
    }
  },

  clearError: () => set({ error: null }),

  initAuthListener: () => {
    const unsubscribe = onAuthStateChanged(auth, async (firebaseUser) => {
      set({ firebaseUser, loading: false });
      if (firebaseUser) {
        try {
          // バックエンドにユーザーを登録・取得
          await api.auth.verify();
          await get().refreshUser();
        } catch {
          /* ignore */
        }
      } else {
        set({ user: null });
      }
    });
    return unsubscribe;
  },
}));
