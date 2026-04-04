import React, { useEffect, useState } from 'react';
import type { Hand, PieceType, Side } from '../../types';

// ── 持ち駒 ────────────────────────────────────────────────────────────────────

const HAND_PIECE_LABEL: Record<PieceType, string> = {
  FU: '歩', KY: '香', KE: '桂', GI: '銀', KI: '金', KA: '角', HI: '飛', OU: '王',
  '+FU': 'と', '+KY': '杏', '+KE': '圭', '+GI': '全', '+KA': '馬', '+HI': '龍',
};

const HAND_ORDER: PieceType[] = ['HI', 'KA', 'KI', 'GI', 'KE', 'KY', 'FU'];

interface HandPiecesProps {
  hand: Hand;
  side: Side;
  isMyHand: boolean;
  onDropSelect?: (piece: PieceType) => void;
}

export const HandPieces: React.FC<HandPiecesProps> = ({
  hand, side: _side, isMyHand, onDropSelect,
}) => {
  const pieces = HAND_ORDER.filter((pt) => (hand[pt] ?? 0) > 0);

  return (
    <div className="flex flex-wrap gap-1 min-h-8 items-center">
      {pieces.length === 0 ? (
        <span className="text-xs text-gray-400">なし</span>
      ) : (
        pieces.map((pt) => (
          <button
            key={pt}
            onClick={() => isMyHand && onDropSelect?.(pt)}
            disabled={!isMyHand}
            className={[
              'flex items-center gap-0.5 px-2 py-1 rounded text-sm font-bold',
              'border border-amber-800 bg-amber-50',
              isMyHand
                ? 'hover:bg-yellow-200 cursor-pointer transition-colors'
                : 'cursor-default opacity-80',
            ].join(' ')}
            style={{ fontFamily: '"Noto Serif JP", serif' }}
          >
            <span>{HAND_PIECE_LABEL[pt]}</span>
            {(hand[pt] ?? 0) > 1 && (
              <span className="text-xs text-gray-600">×{hand[pt]}</span>
            )}
          </button>
        ))
      )}
    </div>
  );
};

// ── 対局時計 ──────────────────────────────────────────────────────────────────

interface ClockProps {
  timeLeftMs: number;
  isActive: boolean;
  label: string;
}

export const Clock: React.FC<ClockProps> = ({ timeLeftMs, isActive, label }) => {
  const [current, setCurrent] = useState(timeLeftMs);

  useEffect(() => {
    setCurrent(timeLeftMs);
    if (!isActive) return;
    const interval = setInterval(() => {
      setCurrent((prev) => Math.max(0, prev - 1000));
    }, 1000);
    return () => clearInterval(interval);
  }, [timeLeftMs, isActive]);

  const totalSec = Math.floor(current / 1000);
  const min = Math.floor(totalSec / 60).toString().padStart(2, '0');
  const sec = (totalSec % 60).toString().padStart(2, '0');
  const isLow = totalSec < 60;

  return (
    <div
      className={[
        'flex items-center gap-2 px-3 py-1.5 rounded-lg transition-colors',
        isActive
          ? isLow
            ? 'bg-red-100 border-2 border-red-500'
            : 'bg-green-100 border-2 border-green-500'
          : 'bg-gray-100 border border-gray-300',
      ].join(' ')}
    >
      <span className="text-sm text-gray-600">{label}</span>
      <span
        className={[
          'font-mono font-bold text-xl tabular-nums',
          isActive && isLow ? 'text-red-600 animate-pulse' : 'text-gray-800',
        ].join(' ')}
      >
        {min}:{sec}
      </span>
    </div>
  );
};

// ── プレイヤー情報 ────────────────────────────────────────────────────────────

interface PlayerInfoProps {
  nickname: string;
  rating: number;
  avatarUrl?: string;
  side: Side;
  isActive: boolean;
}

export const PlayerInfo: React.FC<PlayerInfoProps> = ({
  nickname, rating, avatarUrl, side, isActive,
}) => (
  <div className={[
    'flex items-center gap-2 p-2 rounded-lg transition-all',
    isActive ? 'bg-yellow-50 ring-2 ring-yellow-400' : 'bg-white',
  ].join(' ')}>
    <div className="w-8 h-8 rounded-full bg-amber-200 flex items-center justify-center overflow-hidden text-sm">
      {avatarUrl ? (
        <img src={avatarUrl} alt={nickname} className="w-full h-full object-cover" />
      ) : (
        nickname.charAt(0)
      )}
    </div>
    <div>
      <p className="font-semibold text-sm text-gray-800 leading-tight">{nickname}</p>
      <p className="text-xs text-gray-500">R {rating} · {side === 'SENTE' ? '先手 ▲' : '後手 △'}</p>
    </div>
    {isActive && (
      <span className="ml-auto text-xs bg-yellow-400 text-yellow-900 px-2 py-0.5 rounded-full font-medium">
        思考中
      </span>
    )}
  </div>
);
