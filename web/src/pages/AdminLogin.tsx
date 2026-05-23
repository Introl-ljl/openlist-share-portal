import { useState } from 'react';
import { useNavigate, Navigate } from 'react-router-dom';
import { api, ApiError } from '../api/client';

interface MeResponse {
  logged_in: boolean;
}

export default function AdminLogin() {
  const navigate = useNavigate();
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [checking, setChecking] = useState(true);
  const [alreadyLoggedIn, setAlreadyLoggedIn] = useState(false);

  useState(() => {
    api.get<MeResponse>('/api/admin/me')
      .then((res) => {
        if (res.logged_in) {
          setAlreadyLoggedIn(true);
        }
      })
      .catch(() => {})
      .finally(() => setChecking(false));
  });

  if (checking) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <i className="fa-solid fa-spinner fa-spin text-xl text-neutral-400" />
      </div>
    );
  }

  if (alreadyLoggedIn) {
    return <Navigate to="/admin" replace />;
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      await api.post('/api/admin/login', { username, password });
      navigate('/admin', { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 429) {
          setError('登录尝试过于频繁，请稍后再试');
        } else {
          setError(err.message);
        }
      } else {
        setError('登录失败，请检查网络连接');
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-white px-4">
      <div className="w-full max-w-sm animate-fade-in">
        <div className="text-center mb-8">
          <div className="w-14 h-14 mx-auto rounded-full bg-neutral-900 flex items-center justify-center mb-4">
            <i className="fa-solid fa-terminal text-white text-lg" />
          </div>
          <h1 className="text-xl font-semibold text-neutral-900">OpenList</h1>
          <p className="mt-1 text-sm text-neutral-500">管理员登录</p>
        </div>

        <form onSubmit={handleSubmit} className="card p-6 space-y-4">
          <div>
            <label className="block text-sm font-medium text-neutral-700 mb-1.5">用户名</label>
            <input
              type="text"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="请输入用户名"
              autoFocus
              disabled={loading}
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-neutral-700 mb-1.5">密码</label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="请输入密码"
              disabled={loading}
            />
          </div>

          {error && (
            <div className="flex items-center gap-2 text-sm text-red-600 bg-red-50 border border-red-100 rounded-md px-3 py-2">
              <i className="fa-solid fa-circle-exclamation text-xs" />
              <span>{error}</span>
            </div>
          )}

          <button
            type="submit"
            disabled={loading || !username.trim() || !password.trim()}
            className="btn-primary w-full"
          >
            {loading ? (
              <><i className="fa-solid fa-spinner fa-spin mr-2" />登录中</>
            ) : '登录'}
          </button>
        </form>
      </div>
    </div>
  );
}
