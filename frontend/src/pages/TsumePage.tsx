import React, { useState, useEffect, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { motion, AnimatePresence } from 'framer-motion';
import ShogiBoard from '../components/board/ShogiBoard';
import { api } from '../lib/api';
import type { Position, Board } from '../types';

// ── 問題一覧画面 ──────────────────────────────────────────────────────────────

interface Problem {
  id: string;
  title: string;
  difficulty: 3 | 5 | 7 | 9;
  sfen?: string;
  answer_moves?: string[];
}

const DIFFICULTIES = [3, 5, 7, 9] as const;
const DIFF_LABEL: Record<number, string> = {
  3: '3手詰', 5: '5手詰', 7: '7手詰', 9: '9手詰',
};

export const TsumeListPage: React.FC = () => {
  const navigate = useNavigate();
  const [selectedDiff, setSelectedDiff] = useState<number | null>(null);
  const [problems, setProblems] = useState<Problem[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchProblems = useCallback(async (diff: number | null) => {
    setLoading(true);
    try {
      const res = await api.tsume.list(diff ?? undefined) as { problems: Problem[] };
      setProblems(res.problems);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { fetchProblems(selectedDiff); }, [selectedDiff, fetchProblems]);

  return (
    <div className="min-h-screen bg-amber-50">
      <div className="max-w-lg mx-auto px-4 py-8">

        {/* ヘッダー */}
        <div className="flex items-center gap-3 mb-6">
          <button onClick={() => navigate('/')}
                  className="text-amber-700 hover:text-amber-900 text-sm">← 戻る</button>
          <h1 className="text-2xl font-bold text-amber-900"
              style={{ fontFamily: '"Noto Serif JP", serif' }}>🧩 詰将棋</h1>
        </div>

        {/* 難易度フィルター */}
        <div className="flex gap-2 mb-6 flex-wrap">
          <button
            onClick={() => setSelectedDiff(null)}
            className={[
              'px-3 py-1.5 rounded-full text-sm font-medium border transition-colors',
              selectedDiff === null
                ? 'bg-amber-700 text-white border-amber-700'
                : 'border-gray-300 hover:bg-amber-50',
            ].join(' ')}
          >
            すべて
          </button>
          {DIFFICULTIES.map((d) => (
            <button
              key={d}
              onClick={() => setSelectedDiff(d)}
              className={[
                'px-3 py-1.5 rounded-full text-sm font-medium border transition-colors',
                selectedDiff === d
                  ? 'bg-amber-700 text-white border-amber-700'
                  : 'border-gray-300 hover:bg-amber-50',
              ].join(' ')}
            >
              {DIFF_LABEL[d]}
            </button>
          ))}
        </div>

        {/* 問題リスト */}
        {loading ? (
          <div className="text-center py-12 text-gray-400 animate-pulse">読み込み中...</div>
        ) : (
          <ul className="space-y-2">
            {problems.map((p, i) => (
              <motion.li
                key={p.id}
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: i * 0.04 }}
              >
                <button
                  onClick={() => navigate(`/tsume/${p.id}`)}
                  className="w-full flex items-center gap-3 bg-white rounded-xl px-4 py-3
                             border border-amber-100 hover:border-amber-400
                             hover:bg-amber-50 transition-all text-left shadow-sm"
                >
                  <span className={[
                    'px-2 py-0.5 rounded text-xs font-bold flex-shrink-0',
                    p.difficulty === 3 ? 'bg-green-100 text-green-700' :
                    p.difficulty === 5 ? 'bg-yellow-100 text-yellow-700' :
                    p.difficulty === 7 ? 'bg-orange-100 text-orange-700' :
                                         'bg-red-100 text-red-700',
                  ].join(' ')}>
                    {DIFF_LABEL[p.difficulty]}
                  </span>
                  <span className="font-medium text-gray-800">{p.title}</span>
                  <span className="ml-auto text-gray-400">›</span>
                </button>
              </motion.li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
};

// ── 詰将棋対局画面 ────────────────────────────────────────────────────────────

export const TsumePlayPage: React.FC<{ problemId: string }> = ({ problemId }) => {
  const navigate = useNavigate();
  const [problem, setProblem] = useState<Problem | null>(null);
  const [moveLog, setMoveLog]   = useState<string[]>([]);
  const [selected, setSelected] = useState<Position | null>(null);
  const [elapsed, setElapsed]   = useState(0);      // 経過秒
  const [status, setStatus]     = useState<'playing' | 'correct' | 'wrong'>('playing');
  const [showAnswer, setShowAnswer] = useState(false);

  // 問題取得
  useEffect(() => {
    api.tsume.get(problemId).then((p) => setProblem(p as Problem));
  }, [problemId]);

  // タイマー
  useEffect(() => {
    if (status !== 'playing') return;
    const t = setInterval(() => setElapsed((e) => e + 1), 1000);
    return () => clearInterval(t);
  }, [status]);

  const handleCellClick = (pos: Position) => {
    if (status !== 'playing' || !problem) return;

    if (selected) {
      // 指し手を確定（簡略: 選択→移動先のUSI形式）
      const moveUSI = posToUSISimple(selected) + posToUSISimple(pos);
      const newLog = [...moveLog, moveUSI];
      setMoveLog(newLog);
      setSelected(null);

      // 先手の手のみ検証（偶数番目: 0,2,4...）
      const answerMoves = problem.answer_moves ?? [];
      const idx = moveLog.length; // この手のインデックス（先手番）
      if (idx < answerMoves.length && answerMoves[idx] === moveUSI) {
        if (newLog.length >= answerMoves.length) {
          // 正解
          setStatus('correct');
          api.tsume.submitResult(problemId, true, elapsed);
        }
        // 次は後手の応手を自動適用（サーバー側では完全なUSIで検証）
      } else {
        setStatus('wrong');
        api.tsume.submitResult(problemId, false, elapsed);
      }
    } else {
      setSelected(pos);
    }
  };

  const handleRetry = () => {
    setMoveLog([]);
    setSelected(null);
    setElapsed(0);
    setStatus('playing');
    setShowAnswer(false);
  };

  if (!problem) {
    return <div className="flex items-center justify-center h-screen">
      <div className="text-gray-400 animate-pulse">問題を読み込み中...</div>
    </div>;
  }

  const min = Math.floor(elapsed / 60).toString().padStart(2, '0');
  const sec = (elapsed % 60).toString().padStart(2, '0');

  return (
    <div className="min-h-screen bg-amber-50 flex flex-col items-center py-6 px-4">
      {/* ヘッダー */}
      <div className="w-full max-w-lg mb-4 flex items-center justify-between">
        <button onClick={() => navigate('/tsume')}
                className="text-amber-700 text-sm hover:text-amber-900">← 一覧</button>
        <div className="text-center">
          <h2 className="font-bold text-gray-800">{problem.title}</h2>
          <span className="text-xs text-gray-500">先手番・{DIFF_LABEL[problem.difficulty]}</span>
        </div>
        <div className="font-mono text-lg font-bold text-gray-700">{min}:{sec}</div>
      </div>

      {/* 盤面 */}
      <ShogiBoard
        board={parseSFENBoard(problem.sfen ?? '')}
        selectedCell={selected}
        legalMoves={[]}
        mySide="SENTE"
        onCellClick={handleCellClick}
      />

      {/* 操作 */}
      <div className="flex gap-3 mt-4">
        <button onClick={handleRetry}
                className="px-4 py-2 border border-gray-300 rounded-lg text-sm hover:bg-gray-50">
          やり直し
        </button>
        <button
          onClick={() => setShowAnswer(true)}
          className="px-4 py-2 border border-amber-300 text-amber-700 rounded-lg text-sm hover:bg-amber-50"
        >
          答えを見る
        </button>
      </div>

      {/* 答え表示 */}
      <AnimatePresence>
        {showAnswer && (
          <motion.div
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            className="mt-4 bg-white rounded-xl p-4 border border-amber-200 w-full max-w-lg"
          >
            <p className="text-sm font-medium text-gray-600 mb-2">解答手順:</p>
            <div className="flex flex-wrap gap-1">
              {(problem.answer_moves ?? []).map((m, i) => (
                <span key={i}
                      className={`px-2 py-1 rounded text-sm font-mono
                        ${i % 2 === 0 ? 'bg-amber-100 text-amber-800' : 'bg-gray-100 text-gray-600'}`}>
                  {i + 1}. {m}
                </span>
              ))}
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* 結果オーバーレイ */}
      <AnimatePresence>
        {status !== 'playing' && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="fixed inset-0 bg-black/50 flex items-center justify-center z-50"
          >
            <motion.div
              initial={{ scale: 0.85 }}
              animate={{ scale: 1 }}
              className="bg-white rounded-2xl p-8 text-center shadow-2xl mx-4"
            >
              <div className="text-5xl mb-3">
                {status === 'correct' ? '🎉' : '❌'}
              </div>
              <h3 className="text-xl font-bold mb-1">
                {status === 'correct' ? '正解！' : '不正解...'}
              </h3>
              <p className="text-gray-500 text-sm mb-6">
                {status === 'correct'
                  ? `${min}:${sec} で解きました`
                  : '手順が違います'}
              </p>
              <div className="flex gap-3 justify-center">
                <button onClick={handleRetry}
                        className="px-5 py-2 border border-gray-300 rounded-lg hover:bg-gray-50">
                  もう一度
                </button>
                <button onClick={() => navigate('/tsume')}
                        className="px-5 py-2 bg-amber-700 text-white rounded-lg hover:bg-amber-800">
                  問題一覧
                </button>
              </div>
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
};

// ── ヘルパー ─────────────────────────────────────────────────────────────────

function posToUSISimple(pos: Position): string {
  const files = ['', '9', '8', '7', '6', '5', '4', '3', '2', '1'];
  const ranks = ['', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'];
  return files[pos.file] + ranks[pos.rank];
}

function parseSFENBoard(sfen: string): Board {
  // gameStore の parseSFEN と同じロジック（再利用）
  // Cell は実行時に Piece と同じ形状を持つため Board にキャスト
  type Cell = { type: string; side: string } | null;
  const boardPart = sfen.split(' ')[0] ?? sfen;
  const board: Cell[][] = Array.from({ length: 9 }, () => Array(9).fill(null));
  const sfenMap: Record<string, string> = {
    P: 'FU', L: 'KY', N: 'KE', S: 'GI', G: 'KI', B: 'KA', R: 'HI', K: 'OU',
  };
  boardPart.split('/').forEach((row, rankIdx) => {
    let fileIdx = 0;
    let promote = false;
    for (const ch of row) {
      if (ch === '+') { promote = true; continue; }
      if (ch >= '1' && ch <= '9') { fileIdx += parseInt(ch); promote = false; continue; }
      const upper = ch.toUpperCase();
      const side = ch === upper ? 'SENTE' : 'GOTE';
      const base = sfenMap[upper];
      if (base) {
        board[rankIdx][fileIdx] = { type: promote ? `+${base}` : base, side };
        fileIdx++;
      }
      promote = false;
    }
  });
  return board as Board;
}
