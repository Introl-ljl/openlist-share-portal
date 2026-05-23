import { useState, useEffect, useCallback } from 'react';
import { api, ApiError } from '../api/client';

interface DirItem {
  name: string;
  path: string;
}

type DirsResponse = { name: string }[] | { content?: { name: string }[] };

interface PathPickerProps {
  onSelect: (path: string) => void;
  selectedPath?: string;
}

export default function PathPicker({ onSelect, selectedPath = '/' }: PathPickerProps) {
  const [currentPath, setCurrentPath] = useState(selectedPath);
  const [dirs, setDirs] = useState<DirItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const loadDirs = useCallback(async (path: string) => {
    setLoading(true);
    setError('');
    try {
      const result = await api.get<DirsResponse>(`/api/admin/dirs?path=${encodeURIComponent(path)}`);
      const items = Array.isArray(result) ? result : result.content || [];
      setDirs(items.map(d => ({
        name: d.name,
        path: path === '/' ? '/' + d.name : path + '/' + d.name,
      })));
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('加载目录失败');
      }
      setDirs([]);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadDirs(currentPath);
  }, [currentPath, loadDirs]);

  const pathSegments = currentPath.split('/').filter(Boolean);

  const navigateTo = (path: string) => {
    setCurrentPath(path);
  };

  const handleSelect = () => {
    onSelect(currentPath);
  };

  return (
    <div className="space-y-3">
      <nav className="flex items-center gap-1 text-sm overflow-x-auto pb-1">
        <button
          onClick={() => navigateTo('/')}
          className="flex items-center gap-1.5 px-2 py-1 rounded-md text-neutral-600 hover:text-neutral-900 hover:bg-neutral-100 transition-colors whitespace-nowrap"
        >
          <i className="fa-solid fa-house text-xs" />
          <span>Root</span>
        </button>
        {pathSegments.map((seg, i) => {
          const fullPath = '/' + pathSegments.slice(0, i + 1).join('/');
          const isLast = i === pathSegments.length - 1;
          return (
            <span key={fullPath} className="flex items-center whitespace-nowrap">
              <i className="fa-solid fa-chevron-right text-[10px] text-neutral-300 mx-0.5" />
              {isLast ? (
                <span className="px-2 py-1 text-neutral-900 font-medium">{seg}</span>
              ) : (
                <button
                  onClick={() => navigateTo(fullPath)}
                  className="px-2 py-1 rounded-md text-neutral-600 hover:text-neutral-900 hover:bg-neutral-100 transition-colors"
                >
                  {seg}
                </button>
              )}
            </span>
          );
        })}
      </nav>

      <div className="text-xs text-neutral-400">
        当前路径: <code className="text-neutral-600 bg-neutral-100 px-1.5 py-0.5 rounded">{currentPath}</code>
      </div>

      <div className="border border-border rounded-lg max-h-48 overflow-y-auto bg-white">
        {loading ? (
          <div className="flex items-center justify-center py-8">
            <i className="fa-solid fa-spinner fa-spin text-neutral-400" />
          </div>
        ) : error ? (
          <p className="text-red-500 text-sm p-4">{error}</p>
        ) : dirs.length === 0 ? (
          <p className="text-neutral-400 text-sm p-4 text-center">没有子目录</p>
        ) : (
          <ul className="divide-y divide-border">
            {dirs.map((dir) => (
              <li key={dir.path}>
                <button
                  onClick={() => navigateTo(dir.path === '/' ? '/' : dir.path)}
                  className="w-full flex items-center gap-2.5 px-4 py-2.5 text-sm hover:bg-neutral-50 transition-colors text-left"
                >
                  <i className="fa-solid fa-folder text-neutral-400 text-xs" />
                  <span className="truncate">{dir.name}</span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>

      <div className="flex justify-end">
        <button
          type="button"
          onClick={handleSelect}
          className="btn-primary"
        >
          <i className="fa-solid fa-check mr-2" />
          选择此目录
        </button>
      </div>
    </div>
  );
}
