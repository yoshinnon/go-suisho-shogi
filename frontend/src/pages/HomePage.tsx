import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { motion } from 'framer-motion';
import { useAuthStore } from '../stores/authStore';
import { api } from '../lib/api';

// ── ホーム画面 ────────────────────────────────────────────────────────────────

const MENU_ITEMS = [
  { id: 'cpu',     icon: '🤖', label: 'CPU対戦',        desc: 'レベル1〜10で強さを選べます' },
  { id: 'enter',   icon: '🚪', label: '待機部屋に入室',  desc: '対戦相手を待ちます（10分TTL）' },
  { id: 'list',    icon: '👥', label: '対戦ユーザー一覧', desc: '待機中の対戦相手を探します' },
  { id: 'tsume',   icon: '🧩', label: '詰将棋',          desc: '3・5・7・9手詰に挑戦' },
  { id: 'history', icon: '📖', label: '成績管理',        desc: '過去の対戦成績・棋譜を確認' },
] as const;

type MenuId = typeof MENU_ITEMS[number]['id'];

export const HomePage: React.FC = () => {
  const navigate = useNavigate();
  const { user, logOut } = useAuthStore();
  const [showCPUModal, setShowCPUModal] = useState(false);
  const [cpuLevel, setCpuLevel] = useState(5);
  const [cpuTime, setCpuTime] = useState(1800);
  const [creating, setCreating] = useState(false);

  const handleMenu = (id: MenuId) => {
    switch (id) {
      case 'cpu':     setShowCPUModal(true); break;
      case 'enter':   navigate('/lobby?action=enter'); break;
      case 'list':    navigate('/lobby'); break;
      case 'tsume':   navigate('/tsume'); break;
      case 'history': navigate('/mypage'); break;
    }
  };

  const handleStartCPU = async () => {
    setCreating(true);
    try {
      const { game } = await api.games.createAI(cpuLevel, cpuTime);
      navigate(`/game/${game.id}?side=SENTE`);
    } finally {
      setCreating(false);
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-b from-amber-900 to-amber-800 flex flex-col">
      {/* ヘッダー */}
      <header className="px-6 py-4 flex items-center justify-between">
        <h1 className="text-2xl font-bold text-amber-100"
            style={{ fontFamily: '"Noto Serif JP", serif' }}>
          ♟ Go-Suisho-Shogi
        </h1>
        {user && (
          <div className="flex items-center gap-3">
            <span className="text-amber-200 text-sm">{user.displayName}</span>
            <span className="text-amber-300 text-sm">R {user.rating}</span>
            <button
              onClick={logOut}
              className="text-xs text-amber-400 hover:text-amber-200 transition-colors"
            >
              ログアウト
            </button>
          </div>
        )}
      </header>

      {/* メニュー */}
      <main className="flex-1 flex items-center justify-center px-4 py-8">
        <div className="w-full max-w-md space-y-3">
          {MENU_ITEMS.map((item, i) => (
            <motion.button
              key={item.id}
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: i * 0.07 }}
              onClick={() => handleMenu(item.id)}
              className="w-full flex items-center gap-4 bg-white/10 hover:bg-white/20
                         backdrop-blur-sm border border-white/20 rounded-xl px-5 py-4
                         text-left transition-all hover:scale-[1.02] active:scale-[0.98]"
            >
              <span className="text-3xl">{item.icon}</span>
              <div>
                <p className="font-bold text-white text-lg">{item.label}</p>
                <p className="text-amber-300 text-sm">{item.desc}</p>
              </div>
              <span className="ml-auto text-white/40 text-xl">›</span>
            </motion.button>
          ))}
        </div>
      </main>

      {/* CPU対戦モーダル */}
      {showCPUModal && (
        <div className="fixed inset-0 bg-black/60 flex items-center justify-center z-50 px-4">
          <motion.div
            initial={{ scale: 0.9, opacity: 0 }}
            animate={{ scale: 1, opacity: 1 }}
            className="bg-white rounded-2xl p-6 w-full max-w-sm shadow-2xl"
          >
            <h2 className="text-xl font-bold mb-4 text-gray-800">CPU対戦設定</h2>

            <label className="block mb-4">
              <span className="text-sm font-medium text-gray-600 block mb-1">
                AIレベル: {cpuLevel}
              </span>
              <input
                type="range" min={1} max={10} value={cpuLevel}
                onChange={(e) => setCpuLevel(Number(e.target.value))}
                className="w-full accent-amber-700"
              />
              <div className="flex justify-between text-xs text-gray-400 mt-1">
                <span>入門</span><span>中級</span><span>最強</span>
              </div>
            </label>

            <label className="block mb-6">
              <span className="text-sm font-medium text-gray-600 block mb-2">持ち時間</span>
              <div className="flex gap-2">
                {[1800, 3600, 5400].map((t) => (
                  <button
                    key={t}
                    onClick={() => setCpuTime(t)}
                    className={[
                      'flex-1 py-2 rounded-lg text-sm border transition-colors',
                      cpuTime === t
                        ? 'bg-amber-700 text-white border-amber-700'
                        : 'border-gray-300 hover:bg-gray-50',
                    ].join(' ')}
                  >
                    {t / 60}分
                  </button>
                ))}
              </div>
            </label>

            <div className="flex gap-3">
              <button
                onClick={() => setShowCPUModal(false)}
                className="flex-1 py-2 border border-gray-300 rounded-lg hover:bg-gray-50"
              >
                キャンセル
              </button>
              <button
                onClick={handleStartCPU}
                disabled={creating}
                className="flex-1 py-2 bg-amber-700 text-white rounded-lg font-bold
                           hover:bg-amber-800 disabled:opacity-60 transition-colors"
              >
                {creating ? '準備中...' : '開始'}
              </button>
            </div>
          </motion.div>
        </div>
      )}
    </div>
  );
};

// ── ログイン画面 ──────────────────────────────────────────────────────────────

export const LoginPage: React.FC = () => {
  const { signIn, signUp, loading, error, clearError } = useAuthStore();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [mode, setMode] = useState<'login' | 'signup'>('login');
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    clearError();
    try {
      if (mode === 'login') {
        await signIn(email, password);
      } else {
        await signUp(email, password);
      }
    } catch { /* error は store に格納済み */ } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-b from-amber-900 to-amber-800
                    flex items-center justify-center px-4">
      <motion.div
        initial={{ opacity: 0, y: 30 }}
        animate={{ opacity: 1, y: 0 }}
        className="bg-white rounded-2xl p-8 w-full max-w-sm shadow-2xl"
      >
        <h1 className="text-2xl font-bold text-center text-amber-900 mb-6"
            style={{ fontFamily: '"Noto Serif JP", serif' }}>
          ♟ Go-Suisho-Shogi
        </h1>

        {error && (
          <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg
                          text-sm text-red-700">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          <input
            type="email" required placeholder="メールアドレス"
            value={email} onChange={(e) => setEmail(e.target.value)}
            className="w-full px-4 py-2.5 border border-gray-300 rounded-lg
                       focus:outline-none focus:ring-2 focus:ring-amber-500"
          />
          <input
            type="password" required placeholder="パスワード" minLength={6}
            value={password} onChange={(e) => setPassword(e.target.value)}
            className="w-full px-4 py-2.5 border border-gray-300 rounded-lg
                       focus:outline-none focus:ring-2 focus:ring-amber-500"
          />
          <button
            type="submit"
            disabled={submitting || loading}
            className="w-full py-3 bg-amber-700 text-white rounded-lg font-bold
                       hover:bg-amber-800 disabled:opacity-60 transition-colors"
          >
            {submitting ? '処理中...' : mode === 'login' ? 'ログイン' : '新規登録'}
          </button>
        </form>

        <button
          onClick={() => { setMode(mode === 'login' ? 'signup' : 'login'); clearError(); }}
          className="w-full mt-4 text-sm text-amber-700 hover:text-amber-900 transition-colors"
        >
          {mode === 'login' ? '新規登録はこちら →' : 'ログインはこちら →'}
        </button>
      </motion.div>
    </div>
  );
};
