import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { motion, AnimatePresence } from 'framer-motion';
import { useLobbyStore } from '../stores/lobbyStore';
import { useAuthStore } from '../stores/authStore';
import type { WaitingUser } from '../types';

const TIME_OPTIONS = [
  { label: '30分', value: 1800 },
  { label: '60分', value: 3600 },
  { label: '90分', value: 5400 },
];

const LobbyPage: React.FC = () => {
  const navigate = useNavigate();
  const { user } = useAuthStore();
  const {
    waitingUsers, myStatus, incomingRequest,
    enterWaitingRoom, leaveWaitingRoom,
    sendMatchRequest, acceptRequest, declineRequest,
  } = useLobbyStore();

  const subscribeWaiting   = useLobbyStore((s) => s.subscribeWaiting);
  const subscribeMyRequest = useLobbyStore((s) => s.subscribeMyRequest);
  const unsubscribeAll     = useLobbyStore((s) => s.unsubscribeAll);

  const [selectedTime, setSelectedTime] = useState(1800);
  const [requesting, setRequesting] = useState<string | null>(null); // userId

  useEffect(() => {
    subscribeWaiting();
    if (user) subscribeMyRequest(user.firebaseUid);
    return () => unsubscribeAll();
  }, [user, subscribeWaiting, subscribeMyRequest, unsubscribeAll]);

  const handleEnter = async () => {
    await enterWaitingRoom(selectedTime);
  };

  const handleLeave = async () => {
    await leaveWaitingRoom();
  };

  const handleRequest = async (target: WaitingUser) => {
    setRequesting(target.userId);
    try {
      await sendMatchRequest(target.userId, selectedTime);
    } finally {
      setRequesting(null);
    }
  };

  const handleAccept = async () => {
    if (!incomingRequest) return;
    const { gameId, gameToken } = await acceptRequest(incomingRequest.requestId);
    navigate(`/game/${gameId}?token=${gameToken}&side=GOTE`);
  };

  const handleDecline = async () => {
    if (!incomingRequest) return;
    await declineRequest(incomingRequest.requestId);
  };

  // 自分を除いた待機ユーザー一覧
  const otherUsers = waitingUsers.filter((u) => u.userId !== user?.firebaseUid);

  return (
    <div className="min-h-screen bg-gradient-to-b from-amber-50 to-amber-100">
      <div className="max-w-2xl mx-auto px-4 py-8">
        <h1 className="text-3xl font-bold text-amber-900 mb-8 text-center"
            style={{ fontFamily: '"Noto Serif JP", serif' }}>
          ♟ 対戦ロビー
        </h1>

        {/* ── 持ち時間選択 ──────────────────────────────────────────────── */}
        <div className="bg-white rounded-xl p-4 shadow mb-4">
          <p className="text-sm font-medium text-gray-600 mb-2">持ち時間</p>
          <div className="flex gap-2">
            {TIME_OPTIONS.map((opt) => (
              <button
                key={opt.value}
                onClick={() => setSelectedTime(opt.value)}
                className={[
                  'flex-1 py-2 rounded-lg text-sm font-medium border transition-colors',
                  selectedTime === opt.value
                    ? 'bg-amber-700 text-white border-amber-700'
                    : 'bg-white text-gray-700 border-gray-300 hover:bg-amber-50',
                ].join(' ')}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>

        {/* ── 待機ステータス ─────────────────────────────────────────────── */}
        <div className="bg-white rounded-xl p-4 shadow mb-6">
          {myStatus === 'IDLE' ? (
            <div className="flex items-center justify-between">
              <p className="text-gray-600">待機部屋に入室して対戦相手を待ちましょう</p>
              <button
                onClick={handleEnter}
                className="px-4 py-2 bg-amber-700 text-white rounded-lg font-medium
                           hover:bg-amber-800 transition-colors"
              >
                入室する
              </button>
            </div>
          ) : (
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <span className="w-2 h-2 bg-green-500 rounded-full animate-pulse" />
                <p className="text-green-700 font-medium">待機中... 対戦申し込みをお待ちください</p>
              </div>
              <button
                onClick={handleLeave}
                className="px-4 py-2 bg-gray-200 text-gray-700 rounded-lg text-sm
                           hover:bg-gray-300 transition-colors"
              >
                退出
              </button>
            </div>
          )}
        </div>

        {/* ── 対戦申し込みダイアログ（受信）────────────────────────────── */}
        <AnimatePresence>
          {incomingRequest && (
            <motion.div
              initial={{ opacity: 0, y: -20 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, y: -20 }}
              className="bg-yellow-50 border-2 border-yellow-400 rounded-xl p-5 shadow-lg mb-6"
            >
              <h3 className="font-bold text-lg text-gray-800 mb-1">対戦申し込み</h3>
              <p className="text-gray-600 mb-4">
                <span className="font-semibold text-amber-800">
                  {incomingRequest.fromNickname}
                </span>{' '}
                さんから対戦の申し込みがあります
                （{incomingRequest.timeLimitSec / 60}分）
              </p>
              <div className="flex gap-3">
                <button
                  onClick={handleAccept}
                  className="flex-1 py-2 bg-green-600 text-white rounded-lg font-bold
                             hover:bg-green-700 transition-colors"
                >
                  受ける ✓
                </button>
                <button
                  onClick={handleDecline}
                  className="flex-1 py-2 bg-gray-200 text-gray-700 rounded-lg font-bold
                             hover:bg-gray-300 transition-colors"
                >
                  断る ✗
                </button>
              </div>
            </motion.div>
          )}
        </AnimatePresence>

        {/* ── 待機ユーザー一覧 ───────────────────────────────────────────── */}
        <div className="bg-white rounded-xl shadow overflow-hidden">
          <div className="px-4 py-3 border-b border-gray-100 flex items-center justify-between">
            <h2 className="font-semibold text-gray-700">
              対戦待ちユーザー ({otherUsers.length}人)
            </h2>
            <span className="text-xs text-gray-400">
              {waitingUsers.length === 0 ? 'リアルタイム更新中' : `${waitingUsers.length}人待機中`}
            </span>
          </div>

          {otherUsers.length === 0 ? (
            <div className="py-12 text-center text-gray-400">
              <p className="text-4xl mb-3">♟</p>
              <p>現在待機中のユーザーはいません</p>
              <p className="text-sm mt-1">あなたが入室して待ってみましょう！</p>
            </div>
          ) : (
            <ul className="divide-y divide-gray-100">
              {otherUsers.map((u) => (
                <motion.li
                  key={u.userId}
                  initial={{ opacity: 0, x: -10 }}
                  animate={{ opacity: 1, x: 0 }}
                  exit={{ opacity: 0, x: -10 }}
                  className="flex items-center gap-3 px-4 py-3 hover:bg-amber-50 transition-colors"
                >
                  {/* アバター */}
                  <div className="w-10 h-10 rounded-full bg-amber-200 flex items-center justify-center
                                  text-amber-800 font-bold text-sm overflow-hidden flex-shrink-0">
                    {u.avatarUrl ? (
                      <img src={u.avatarUrl} alt={u.nickname} className="w-full h-full object-cover" />
                    ) : (
                      u.nickname.charAt(0)
                    )}
                  </div>

                  {/* ユーザー情報 */}
                  <div className="flex-1 min-w-0">
                    <p className="font-semibold text-gray-800 truncate">{u.nickname}</p>
                    <p className="text-xs text-gray-500">
                      R {u.rating} · {u.timeLimitSec / 60}分
                      · {formatWaitTime(u.createdAt)}
                    </p>
                  </div>

                  {/* 申し込みボタン */}
                  <button
                    onClick={() => handleRequest(u)}
                    disabled={myStatus !== 'IDLE' || requesting === u.userId}
                    className={[
                      'px-3 py-1.5 rounded-lg text-sm font-medium transition-colors flex-shrink-0',
                      myStatus === 'IDLE'
                        ? 'bg-amber-700 text-white hover:bg-amber-800'
                        : 'bg-gray-100 text-gray-400 cursor-not-allowed',
                    ].join(' ')}
                  >
                    {requesting === u.userId ? '送信中...' : '対戦申し込み'}
                  </button>
                </motion.li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </div>
  );
};

function formatWaitTime(date: Date): string {
  const sec = Math.floor((Date.now() - date.getTime()) / 1000);
  if (sec < 60) return `${sec}秒待機`;
  return `${Math.floor(sec / 60)}分待機`;
}

export default LobbyPage;
