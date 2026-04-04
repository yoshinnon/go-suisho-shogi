import React, { useEffect } from 'react';
import { useParams, useNavigate, useSearchParams } from 'react-router-dom';
import { motion, AnimatePresence } from 'framer-motion';
import ShogiBoard from '../components/board/ShogiBoard';
import { HandPieces, Clock, PlayerInfo } from '../components/board/GameInfo';
import { useGameStore } from '../stores/gameStore';
import { useAuthStore } from '../stores/authStore';

const GamePage: React.FC = () => {
  const { id: gameId } = useParams<{ id: string }>();
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();

  const { user } = useAuthStore();
  const {
    board, hands, currentTurn, selectedCell, legalMoves,
    timeLeft, status, winner, endReason, promoteDialog,
    mySide, isMyTurn,
    selectCell, sendResign, selectPromote,
  } = useGameStore();

  const initGame = useGameStore((s) => s.initGame);
  const reset    = useGameStore((s) => s.reset);

  useEffect(() => {
    if (!gameId || !user) return;

    const token  = searchParams.get('token') ?? '';
    const side   = (searchParams.get('side') ?? 'SENTE') as 'SENTE' | 'GOTE';
    const wsUrl  = `${import.meta.env.VITE_WS_BASE_URL ?? ''}/ws/game/${gameId}?token=${token}`;

    initGame(gameId, side, wsUrl);
    return () => reset();
  }, [gameId, user, searchParams, initGame, reset]);

  if (!user || !mySide) {
    return (
      <div className="flex items-center justify-center h-screen">
        <div className="text-gray-500 animate-pulse">接続中...</div>
      </div>
    );
  }

  const opponent = mySide === 'SENTE' ? 'GOTE' : 'SENTE';
  const myHand   = hands[mySide === 'SENTE' ? 'sente' : 'gote'];
  const oppHand  = hands[opponent === 'SENTE' ? 'sente' : 'gote'];

  return (
    <div className="min-h-screen bg-amber-50 flex flex-col items-center py-4 px-2">

      {/* ── 終局オーバーレイ ─────────────────────────────────────────────── */}
      <AnimatePresence>
        {status === 'FINISHED' && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="fixed inset-0 bg-black/60 flex items-center justify-center z-50"
          >
            <motion.div
              initial={{ scale: 0.8, opacity: 0 }}
              animate={{ scale: 1, opacity: 1 }}
              className="bg-white rounded-2xl p-8 shadow-2xl text-center max-w-sm mx-4"
            >
              <div className="text-5xl mb-4">
                {winner === mySide ? '🎉' : '😢'}
              </div>
              <h2 className="text-2xl font-bold mb-2">
                {winner === mySide ? '勝利！' : winner === 'DRAW' ? '引き分け' : '敗北...'}
              </h2>
              <p className="text-gray-600 mb-6">
                {endReason === 'CHECKMATE' ? '詰み' :
                 endReason === 'RESIGN'    ? '投了' :
                 endReason === 'TIMEOUT'   ? '時間切れ' : ''}
              </p>
              <div className="flex gap-3 justify-center">
                <button
                  onClick={() => navigate(`/game/${gameId}/replay`)}
                  className="px-4 py-2 border border-gray-300 rounded-lg hover:bg-gray-50"
                >
                  棋譜再生
                </button>
                <button
                  onClick={() => navigate('/')}
                  className="px-4 py-2 bg-amber-700 text-white rounded-lg hover:bg-amber-800"
                >
                  ロビーへ
                </button>
              </div>
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* ── 成りダイアログ ───────────────────────────────────────────────── */}
      <AnimatePresence>
        {promoteDialog?.open && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="fixed inset-0 bg-black/40 flex items-center justify-center z-40"
          >
            <motion.div
              initial={{ scale: 0.9 }}
              animate={{ scale: 1 }}
              className="bg-white rounded-xl p-6 shadow-xl text-center"
            >
              <h3 className="text-lg font-bold mb-4">成りますか？</h3>
              <div className="flex gap-4 justify-center">
                <button
                  onClick={() => selectPromote(true)}
                  className="px-6 py-3 bg-red-600 text-white rounded-lg font-bold hover:bg-red-700"
                >
                  成る
                </button>
                <button
                  onClick={() => selectPromote(false)}
                  className="px-6 py-3 bg-gray-200 text-gray-800 rounded-lg font-bold hover:bg-gray-300"
                >
                  成らない
                </button>
              </div>
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* ── レイアウト: PC は横並び、スマホは縦積み ────────────────────── */}
      <div className="w-full max-w-4xl flex flex-col md:flex-row gap-4 items-start justify-center">

        {/* 左パネル: 後手情報（PC）/ 上部（スマホ） */}
        <aside className="w-full md:w-56 flex flex-col gap-2 md:order-1">
          <PlayerInfo
            nickname={opponent === 'SENTE' ? '先手' : '後手'}
            rating={1500}
            side={opponent}
            isActive={currentTurn === opponent}
          />
          <div className="bg-white rounded-lg p-2 border border-amber-200">
            <p className="text-xs text-gray-500 mb-1">持ち駒</p>
            <HandPieces hand={oppHand} side={opponent} isMyHand={false} />
          </div>
          <Clock
            timeLeftMs={timeLeft[opponent === 'SENTE' ? 'sente' : 'gote']}
            isActive={currentTurn === opponent}
            label={opponent === 'SENTE' ? '先手' : '後手'}
          />
        </aside>

        {/* 中央: 将棋盤 */}
        <main className="md:order-2 flex-shrink-0">
          <ShogiBoard
            board={board}
            selectedCell={selectedCell}
            legalMoves={legalMoves}
            mySide={mySide}
            onCellClick={selectCell}
          />

          {/* 操作ボタン */}
          <div className="flex justify-center gap-3 mt-3">
            <button
              onClick={() => { if (confirm('投了しますか？')) sendResign(); }}
              disabled={!isMyTurn || status !== 'PLAYING'}
              className="px-4 py-2 bg-red-100 text-red-700 border border-red-300 rounded-lg
                         hover:bg-red-200 disabled:opacity-40 disabled:cursor-not-allowed
                         text-sm font-medium transition-colors"
            >
              投了
            </button>
            {!isMyTurn && status === 'PLAYING' && (
              <span className="flex items-center gap-1 text-sm text-gray-500 animate-pulse">
                <span className="w-2 h-2 bg-gray-400 rounded-full inline-block" />
                相手の手番
              </span>
            )}
          </div>
        </main>

        {/* 右パネル: 先手情報（PC）/ 下部（スマホ） */}
        <aside className="w-full md:w-56 flex flex-col gap-2 md:order-3">
          <PlayerInfo
            nickname={user.displayName}
            rating={user.rating}
            avatarUrl={user.avatarUrl}
            side={mySide}
            isActive={currentTurn === mySide}
          />
          <div className="bg-white rounded-lg p-2 border border-amber-200">
            <p className="text-xs text-gray-500 mb-1">持ち駒</p>
            <HandPieces hand={myHand} side={mySide} isMyHand={isMyTurn} />
          </div>
          <Clock
            timeLeftMs={timeLeft[mySide === 'SENTE' ? 'sente' : 'gote']}
            isActive={currentTurn === mySide}
            label="あなた"
          />
        </aside>
      </div>
    </div>
  );
};

export default GamePage;
