import React, { useEffect } from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { useAuthStore } from './stores/authStore';
import { HomePage, LoginPage } from './pages/HomePage';
import LobbyPage from './pages/LobbyPage';
import GamePage from './pages/GamePage';

// 認証済みユーザーのみアクセス可能なルートの保護
const PrivateRoute: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const { firebaseUser, loading } = useAuthStore();

  if (loading) {
    return (
      <div className="min-h-screen bg-amber-900 flex items-center justify-center">
        <div className="text-amber-200 animate-pulse text-lg">読み込み中...</div>
      </div>
    );
  }
  if (!firebaseUser) return <Navigate to="/login" replace />;
  return <>{children}</>;
};

const App: React.FC = () => {
  const initAuthListener = useAuthStore((s) => s.initAuthListener);

  useEffect(() => {
    const unsubscribe = initAuthListener();
    return unsubscribe;
  }, [initAuthListener]);

  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />

        <Route path="/" element={
          <PrivateRoute><HomePage /></PrivateRoute>
        } />
        <Route path="/lobby" element={
          <PrivateRoute><LobbyPage /></PrivateRoute>
        } />
        <Route path="/game/:id" element={
          <PrivateRoute><GamePage /></PrivateRoute>
        } />

        {/* 未定義パスはホームへ */}
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
};

export default App;
