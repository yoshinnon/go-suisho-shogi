import React, { useCallback } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import type { Board, Position, Side, Piece } from '../../types';

// 駒の表示名（漢字）
const PIECE_LABEL: Record<string, string> = {
  FU: '歩', KY: '香', KE: '桂', GI: '銀', KI: '金',
  KA: '角', HI: '飛', OU: '王',
  '+FU': 'と', '+KY': '杏', '+KE': '圭', '+GI': '全',
  '+KA': '馬', '+HI': '龍',
};

interface ShogiCellProps {
  piece: Piece | null;
  pos: Position;
  isSelected: boolean;
  isLegal: boolean;
  isCheck: boolean;
  mySide: Side;
  onClick: (pos: Position) => void;
}

const ShogiCell: React.FC<ShogiCellProps> = ({
  piece, pos, isSelected, isLegal, isCheck, mySide: _mySide, onClick,
}) => {
  const isGote = piece?.side === 'GOTE';
  const isPromoted = piece?.type.startsWith('+');

  return (
    <div
      className={[
        'relative flex items-center justify-center cursor-pointer select-none',
        'border border-amber-800/60 aspect-square',
        'hover:bg-yellow-100/40 transition-colors duration-100',
        isSelected ? 'bg-yellow-300/70 ring-2 ring-yellow-500' : '',
        isCheck && piece?.type === 'OU' ? 'bg-red-300/60' : '',
      ].join(' ')}
      onClick={() => onClick(pos)}
    >
      {/* 移動可能ガイド（半透明の丸） */}
      {isLegal && (
        <motion.div
          initial={{ scale: 0, opacity: 0 }}
          animate={{ scale: 1, opacity: 1 }}
          exit={{ scale: 0, opacity: 0 }}
          className="absolute inset-0 flex items-center justify-center pointer-events-none z-10"
        >
          {piece ? (
            // 駒取りの場合は外枠リング
            <div className="w-full h-full rounded-sm border-4 border-blue-500/60" />
          ) : (
            // 空きマスは半透明の丸
            <div className="w-1/2 h-1/2 rounded-full bg-blue-400/50" />
          )}
        </motion.div>
      )}

      {/* 駒 */}
      <AnimatePresence>
        {piece && (
          <motion.div
            key={`${pos.file}-${pos.rank}-${piece.type}-${piece.side}`}
            initial={{ scale: 0.7, opacity: 0 }}
            animate={{ scale: 1, opacity: 1 }}
            exit={{ scale: 0.7, opacity: 0 }}
            transition={{ duration: 0.15 }}
            className={[
              'flex items-center justify-center w-full h-full',
              'font-bold text-xs sm:text-sm md:text-base leading-none',
              isGote ? 'rotate-180' : '',
              isPromoted ? 'text-red-700' : 'text-gray-900',
            ].join(' ')}
            style={{ fontFamily: '"Noto Serif JP", serif' }}
          >
            {PIECE_LABEL[piece.type] ?? piece.type}
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
};

interface ShogiBoardProps {
  board: Board;
  selectedCell: Position | null;
  legalMoves: Position[];
  checkKingPos?: Position;
  mySide: Side;
  onCellClick: (pos: Position) => void;
}

const ShogiBoard: React.FC<ShogiBoardProps> = ({
  board, selectedCell, legalMoves, checkKingPos, mySide, onCellClick,
}) => {
  const isSelected = useCallback(
    (pos: Position) =>
      selectedCell?.file === pos.file && selectedCell?.rank === pos.rank,
    [selectedCell]
  );

  const isLegal = useCallback(
    (pos: Position) =>
      legalMoves.some((m) => m.file === pos.file && m.rank === pos.rank),
    [legalMoves]
  );

  const isCheck = useCallback(
    (pos: Position) =>
      checkKingPos?.file === pos.file && checkKingPos?.rank === pos.rank,
    [checkKingPos]
  );

  // 後手目線の場合は盤面を反転
  const ranks = mySide === 'GOTE' ? [9,8,7,6,5,4,3,2,1] : [1,2,3,4,5,6,7,8,9];
  const files = mySide === 'GOTE' ? [1,2,3,4,5,6,7,8,9] : [9,8,7,6,5,4,3,2,1];

  return (
    <div className="select-none">
      {/* 筋ラベル（上部） */}
      <div className="flex mb-0.5">
        <div className="w-6" />
        {files.map((f) => (
          <div key={f} className="flex-1 text-center text-xs text-amber-900 font-medium">
            {f}
          </div>
        ))}
      </div>

      <div className="flex">
        {/* 段ラベル（左側） */}
        <div className="flex flex-col justify-around w-6">
          {ranks.map((r) => {
            const labels = ['一','二','三','四','五','六','七','八','九'];
            return (
              <div key={r} className="flex-1 flex items-center text-xs text-amber-900 font-medium">
                {labels[r - 1]}
              </div>
            );
          })}
        </div>

        {/* 盤面グリッド */}
        <div
          className="grid border-2 border-amber-900 bg-amber-50 shadow-lg"
          style={{
            gridTemplateColumns: 'repeat(9, 1fr)',
            gridTemplateRows: 'repeat(9, 1fr)',
            aspectRatio: '9/10',
            width: 'min(90vw, 450px)',
          }}
        >
          {ranks.map((rank) =>
            files.map((file) => {
              const pos: Position = { file, rank };
              const piece = board[rank - 1][file - 1];
              return (
                <ShogiCell
                  key={`${file}-${rank}`}
                  piece={piece}
                  pos={pos}
                  isSelected={isSelected(pos)}
                  isLegal={isLegal(pos)}
                  isCheck={isCheck(pos)}
                  mySide={mySide}
                  onClick={onCellClick}
                />
              );
            })
          )}
        </div>
      </div>
    </div>
  );
};

export default ShogiBoard;
