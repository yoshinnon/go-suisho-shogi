import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { motion } from 'framer-motion';
import { useAuthStore } from '../stores/authStore';
import { api } from '../lib/api';
import type { Game } from '../types';

interface Stats {
  total_games: number;
  win_count:   number;
  lose_count:  number;
  draw_count:  number;
  win_rate:    number;
  tsume_solved: number;
  tsume_total:  number;
}

const MyPage: React.FC = () => {
  const navigate = useNavigate();
  const { user } = useAuthStore();
  const [stats, setStats]   = useState<Stats | null>(null);
  const [games, setGames]   = useState<Game[]>([]);
  const [tab, setTab]       = useState<'stats' | 'games'>('stats');
  const [page, setPage]     = useState(0);
  const [loading, setLoading] = useState(false);

  const PER_PAGE = 10;

  useEffect(() => {
    if (!user) return;
    // 成績取得（api.ts 経由で Firebase トークンを自動付与）
    fetch(`${import.meta.env.VITE_API_BASE_URL ?? ''}/api/v1/users/me/stats`, {
      headers: {
        Authorization: `Bearer ${(window as unknown as Record<string, unknown>).__firebaseToken ?? ''}`,
      },
    })
      .then((r) => r.json())
      .then((data: Stats) => setStats(data))
      .catch(() => {});
  }, [user]);

  useEffect(() => {
    if (tab !== 'games') return;
    setLoading(true);
    api.users.myGames({ limit: PER_PAGE, offset: page * PER_PAGE })
      .then((r) => setGames(r.games))
      .finally(() => setLoading(false));
  }, [tab, page]);

  if (!user) return null;

  const winRateColor =
    !stats ? 'text-gray-600' :
    stats.win_rate >= 60 ? 'text-green-600' :
    stats.win_rate >= 40 ? 'text-yellow-600' : 'text-red-600';

  return (
    <div className="min-h-screen bg-amber-50">
      <div className="max-w-2xl mx-auto px-4 py-8">

        {/* ヘッダー */}
        <div className="flex items-center gap-3 mb-6">
          <button onClick={() => navigate('/')} className="text-amber-700 text-sm">← 戻る</button>
          <h1 className="text-2xl font-bold text-amber-900">📖 マイページ</h1>
        </div>

        {/* プロフィール */}
        <div className="bg-white rounded-2xl p-5 shadow mb-6 flex items-center gap-4">
          <div className="w-16 h-16 rounded-full bg-amber-200 flex items-center justify-center
                          text-2xl font-bold text-amber-800 overflow-hidden flex-shrink-0">
            {user.avatarUrl
              ? <img src={user.avatarUrl} alt="" className="w-full h-full object-cover" />
              : user.displayName.charAt(0)}
          </div>
          <div>
            <h2 className="text-xl font-bold text-gray-800">{user.displayName}</h2>
            <p className="text-gray-500 text-sm">{user.email}</p>
          </div>
          <div className="ml-auto text-right">
            <p className="text-3xl font-bold text-amber-700">{user.rating}</p>
            <p className="text-xs text-gray-500">レーティング</p>
          </div>
        </div>

        {/* タブ切り替え */}
        <div className="flex gap-1 mb-5 bg-white rounded-xl p-1 shadow">
          {(['stats', 'games'] as const).map((t) => (
            <button
              key={t}
              onClick={() => setTab(t)}
              className={[
                'flex-1 py-2 rounded-lg text-sm font-medium transition-colors',
                tab === t
                  ? 'bg-amber-700 text-white'
                  : 'text-gray-600 hover:bg-amber-50',
              ].join(' ')}
            >
              {t === 'stats' ? '成績' : '対局履歴'}
            </button>
          ))}
        </div>

        {/* ── 成績タブ ────────────────────────────────────────────────────── */}
        {tab === 'stats' && stats && (
          <motion.div
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            className="space-y-4"
          >
            {/* 勝率サマリー */}
            <div className="bg-white rounded-2xl p-5 shadow">
              <h3 className="font-semibold text-gray-700 mb-4">対局成績</h3>
              <div className="flex items-center justify-center mb-4">
                <div className="relative w-36 h-36">
                  <svg viewBox="0 0 36 36" className="w-full h-full -rotate-90">
                    <circle cx="18" cy="18" r="15.9" fill="none"
                            stroke="#e5e7eb" strokeWidth="3" />
                    <circle cx="18" cy="18" r="15.9" fill="none"
                            stroke="#b45309" strokeWidth="3"
                            strokeDasharray={`${stats.win_rate} ${100 - stats.win_rate}`}
                            strokeLinecap="round" />
                  </svg>
                  <div className="absolute inset-0 flex flex-col items-center justify-center">
                    <span className={`text-2xl font-bold ${winRateColor}`}>
                      {stats.win_rate.toFixed(1)}%
                    </span>
                    <span className="text-xs text-gray-400">勝率</span>
                  </div>
                </div>
              </div>
              <div className="grid grid-cols-3 gap-3 text-center">
                {[
                  { label: '勝', value: stats.win_count,  color: 'text-green-600' },
                  { label: '敗', value: stats.lose_count, color: 'text-red-600' },
                  { label: '分', value: stats.draw_count, color: 'text-gray-500' },
                ].map((item) => (
                  <div key={item.label} className="bg-gray-50 rounded-xl p-3">
                    <p className={`text-2xl font-bold ${item.color}`}>{item.value}</p>
                    <p className="text-xs text-gray-500">{item.label}</p>
                  </div>
                ))}
              </div>
              <p className="text-center text-sm text-gray-400 mt-3">
                総対局数: {stats.total_games}局
              </p>
            </div>

            {/* 詰将棋成績 */}
            <div className="bg-white rounded-2xl p-5 shadow">
              <h3 className="font-semibold text-gray-700 mb-3">詰将棋成績</h3>
              <div className="flex items-center gap-4">
                <div className="flex-1 bg-gray-100 rounded-full h-3 overflow-hidden">
                  <div
                    className="h-full bg-amber-600 rounded-full transition-all"
                    style={{
                      width: stats.tsume_total > 0
                        ? `${(stats.tsume_solved / stats.tsume_total) * 100}%`
                        : '0%',
                    }}
                  />
                </div>
                <span className="text-sm font-semibold text-gray-700 flex-shrink-0">
                  {stats.tsume_solved} / {stats.tsume_total} 問
                </span>
              </div>
            </div>
          </motion.div>
        )}

        {/* ── 対局履歴タブ ────────────────────────────────────────────────── */}
        {tab === 'games' && (
          <motion.div
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
          >
            {loading ? (
              <div className="text-center py-8 text-gray-400 animate-pulse">読み込み中...</div>
            ) : games.length === 0 ? (
              <div className="text-center py-12 text-gray-400">
                <p className="text-4xl mb-3">♟</p>
                <p>対局履歴がありません</p>
              </div>
            ) : (
              <div className="space-y-2">
                {games.map((g) => {
                  const isWin  = (g.senteId === user.id && g.winner === 'SENTE') ||
                                 (g.goteId  === user.id && g.winner === 'GOTE');
                  const isDraw = g.winner === 'DRAW';
                  const result = isDraw ? '分' : isWin ? '勝' : '負';
                  const resultColor = isDraw
                    ? 'bg-gray-100 text-gray-600'
                    : isWin
                      ? 'bg-green-100 text-green-700'
                      : 'bg-red-100 text-red-700';

                  return (
                    <button
                      key={g.id}
                      onClick={() => navigate(`/game/${g.id}/replay`)}
                      className="w-full flex items-center gap-3 bg-white rounded-xl px-4 py-3
                                 border border-gray-100 hover:border-amber-300 hover:bg-amber-50
                                 transition-all text-left shadow-sm"
                    >
                      <span className={`w-8 h-8 rounded-full flex items-center justify-center
                                        font-bold text-sm flex-shrink-0 ${resultColor}`}>
                        {result}
                      </span>
                      <div className="flex-1 min-w-0">
                        <p className="text-sm font-medium text-gray-800">
                          {g.mode === 'AI' ? `CPU対戦 Lv.${g.aiLevel}` : 'オンライン対戦'}
                        </p>
                        <p className="text-xs text-gray-400">
                          {new Date(g.createdAt).toLocaleDateString('ja-JP')}
                          {g.winner && ` · ${g.winner === 'SENTE' ? '先手' : '後手'}勝ち`}
                        </p>
                      </div>
                      <span className="text-gray-400 text-sm flex-shrink-0">棋譜 ›</span>
                    </button>
                  );
                })}
              </div>
            )}

            {/* ページネーション */}
            <div className="flex justify-center gap-3 mt-6">
              <button
                onClick={() => setPage((p) => Math.max(0, p - 1))}
                disabled={page === 0}
                className="px-4 py-2 border rounded-lg text-sm disabled:opacity-40 hover:bg-gray-50"
              >
                ← 前へ
              </button>
              <span className="flex items-center text-sm text-gray-500">
                {page + 1} ページ
              </span>
              <button
                onClick={() => setPage((p) => p + 1)}
                disabled={games.length < PER_PAGE}
                className="px-4 py-2 border rounded-lg text-sm disabled:opacity-40 hover:bg-gray-50"
              >
                次へ →
              </button>
            </div>
          </motion.div>
        )}
      </div>
    </div>
  );
};

export default MyPage;
