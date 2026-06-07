import { useState } from 'react';
import { api, ApiError } from '../api/client';

interface PasswordGateProps {
  shareCode: string;
  onVerified: (token: string) => void;
}

export default function PasswordGate({ shareCode, onVerified }: PasswordGateProps) {
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      const result = await api.post<{ token: string }>(`/api/share/${shareCode}/verify`, {
        password,
      });
      onVerified(result.token);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('验证失败，请重试');
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-white px-4">
      <div className="w-full max-w-sm animate-fade-in">
        <div className="text-center mb-8">
          <div className="w-14 h-14 mx-auto rounded-full bg-neutral-100 flex items-center justify-center mb-4">
            <i className="fa-solid fa-lock text-lg text-neutral-600" />
          </div>
          <h2 className="text-lg font-semibold text-neutral-900">需要访问密码</h2>
          <p className="mt-1.5 text-sm text-neutral-500">请输入密码以查看文件</p>
        </div>

        <form onSubmit={handleSubmit} className="card p-6 space-y-4">
          <div>
            <label htmlFor="share-password" className="block text-sm font-medium text-neutral-700 mb-1.5">密码</label>
            <input
              id="share-password"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="输入访问密码"
              autoFocus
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
            disabled={loading || !password.trim()}
            className="btn-primary w-full"
          >
            {loading ? (
              <><i className="fa-solid fa-spinner fa-spin mr-2" />验证中</>
            ) : '确认'}
          </button>
        </form>
      </div>
    </div>
  );
}
