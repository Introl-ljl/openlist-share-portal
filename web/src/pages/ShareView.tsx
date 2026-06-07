import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { api, ApiError } from '../api/client';
import FileBreadcrumb from '../components/FileBreadcrumb';
import FileList from '../components/FileList';
import PasswordGate from '../components/PasswordGate';

interface ShareInfo {
  path: string;
  selected_items?: string[] | null;
  has_password: boolean;
  enabled: boolean;
  expired: boolean;
  token?: string;
  visit_count: number;
  max_visit_count: number | null;
}

interface FileEntry {
  name: string;
  size: number;
  is_dir: boolean;
  modified: string;
}

type PageState =
  | { type: 'loading' }
  | { type: 'error'; message: string }
  | { type: 'password_gate' }
  | { type: 'expired' }
  | { type: 'disabled' }
  | { type: 'browser'; files: FileEntry[]; name: string };

export default function ShareView() {
  const { code } = useParams<{ code: string }>();
  const [pageState, setPageState] = useState<PageState>({ type: 'loading' });
  const [token, setToken] = useState<string | null>(null);
  const [currentPath, setCurrentPath] = useState('/');
  const [shareRoot, setShareRoot] = useState('/');
  const [files, setFiles] = useState<FileEntry[]>([]);
  const [shareName, setShareName] = useState('');
  const [loadingFiles, setLoadingFiles] = useState(false);
  const [selectedItems, setSelectedItems] = useState<Set<string>>(new Set());

  const normalizePath = useCallback((path: string) => {
    if (!path) return '/';
    return '/' + path.split('/').filter(Boolean).join('/');
  }, []);

  const isInShareScope = useCallback((path: string) => {
    const root = normalizePath(shareRoot);
    const target = normalizePath(path);
    return root === '/' || target === root || target.startsWith(`${root}/`);
  }, [normalizePath, shareRoot]);

  useEffect(() => {
    if (!code) return;
    setPageState({ type: 'loading' });
    setToken(null);

    api.get<ShareInfo>(`/api/share/${code}`)
      .then((info) => {
        const rootPath = normalizePath(info.path);
        setShareRoot(rootPath);
        setCurrentPath(rootPath);
        setShareName(info.path);

        if (info.expired) {
          setPageState({ type: 'expired' });
        } else if (!info.enabled) {
          if (info.token) {
            setToken(info.token);
            setPageState({ type: 'browser', files: [], name: info.path });
          } else {
            setPageState({ type: 'disabled' });
          }
        } else if (info.has_password) {
          setPageState({ type: 'password_gate' });
        } else {
          setToken(info.token!);
          setPageState({ type: 'browser', files: [], name: info.path });
        }
      })
      .catch((err) => {
        const msg = err instanceof ApiError ? err.message : '加载失败';
        setPageState({ type: 'error', message: msg });
      });
  }, [code, normalizePath]);

  const loadFiles = useCallback(async (path: string, tok: string | null) => {
    if (!code) return;
    setLoadingFiles(true);
    try {
      const params = new URLSearchParams({ path });
      if (tok) params.set('token', tok);
      const result = await api.get<{ content: FileEntry[] }>(
        `/api/share/${code}/files?${params.toString()}`,
      );
      setFiles(result.content || []);
    } catch (err) {
      const msg = err instanceof ApiError ? err.message : '加载文件列表失败';
      setPageState({ type: 'error', message: msg });
    } finally {
      setLoadingFiles(false);
    }
  }, [code]);

  const handleVerified = (tok: string) => {
    setToken(tok);
    setPageState({ type: 'browser', files: [], name: shareName });
  };

  useEffect(() => {
    if (pageState.type === 'browser' && token) {
      loadFiles(currentPath, token);
      setSelectedItems(new Set());
    }
  }, [pageState.type, token, currentPath, loadFiles]);

  const handleNavigate = (path: string) => {
    const nextPath = normalizePath(path);
    if (!isInShareScope(nextPath)) return;
    setCurrentPath(nextPath);
  };

  const handleDownload = (filePath: string) => {
    if (!code || !token) return;
    const params = new URLSearchParams({ share: code, path: filePath });
    params.set('token', token);
    window.location.href = `/api/proxy/download?${params.toString()}`;
  };

  const handleBatchDownload = () => {
    if (!code || !token || selectedItems.size === 0) return;
    const params = new URLSearchParams();
    params.set('share', code);
    params.set('token', token);
    for (const name of selectedItems) {
      const fullPath = currentPath === '/' ? '/' + name : currentPath + '/' + name;
      params.append('paths', fullPath);
    }
    window.location.href = `/api/proxy/download/batch?${params.toString()}`;
  };

  const handleSelectionChange = (next: Set<string>) => {
    setSelectedItems(next);
  };

  if (pageState.type === 'loading') {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <i className="fa-solid fa-spinner fa-spin text-xl text-neutral-400" />
      </div>
    );
  }

  if (pageState.type === 'error') {
    return (
      <div className="min-h-screen flex items-center justify-center px-4">
        <div className="text-center animate-fade-in">
          <div className="w-14 h-14 mx-auto rounded-full bg-neutral-100 flex items-center justify-center mb-4">
            <i className="fa-solid fa-triangle-exclamation text-lg text-neutral-600" />
          </div>
          <h2 className="text-lg font-semibold text-neutral-900">出错了</h2>
          <p className="mt-1.5 text-sm text-neutral-500">{pageState.message}</p>
        </div>
      </div>
    );
  }

  if (pageState.type === 'expired') {
    return (
      <div className="min-h-screen flex items-center justify-center px-4">
        <div className="text-center animate-fade-in">
          <div className="w-14 h-14 mx-auto rounded-full bg-neutral-100 flex items-center justify-center mb-4">
            <i className="fa-solid fa-clock text-lg text-neutral-600" />
          </div>
          <h2 className="text-lg font-semibold text-neutral-900">已过期</h2>
          <p className="mt-1.5 text-sm text-neutral-500">此分享链接已过期，无法访问</p>
        </div>
      </div>
    );
  }

  if (pageState.type === 'disabled') {
    return (
      <div className="min-h-screen flex items-center justify-center px-4">
        <div className="text-center animate-fade-in">
          <div className="w-14 h-14 mx-auto rounded-full bg-neutral-100 flex items-center justify-center mb-4">
            <i className="fa-solid fa-ban text-lg text-neutral-600" />
          </div>
          <h2 className="text-lg font-semibold text-neutral-900">已禁用</h2>
          <p className="mt-1.5 text-sm text-neutral-500">此分享链接已被禁用，无法访问</p>
        </div>
      </div>
    );
  }

  if (pageState.type === 'password_gate') {
    return <PasswordGate shareCode={code!} onVerified={handleVerified} />;
  }

  return (
    <div className="min-h-screen bg-white">
      <div className="max-w-5xl mx-auto px-4 py-8 animate-fade-in">
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center gap-3">
            <div className="w-9 h-9 rounded-lg bg-neutral-900 flex items-center justify-center">
              <i className="fa-solid fa-share-nodes text-white text-sm" />
            </div>
            <h1 className="text-lg font-semibold text-neutral-900">{shareName || '文件分享'}</h1>
          </div>
        </div>

        <div className="card mb-3 px-4 py-3">
          <FileBreadcrumb path={currentPath} rootPath={shareRoot} onNavigate={handleNavigate} />
        </div>

        <div className="card overflow-hidden">
          {loadingFiles ? (
            <div className="flex items-center justify-center py-20">
              <i className="fa-solid fa-spinner fa-spin text-neutral-400" />
            </div>
          ) : (
            <FileList
              files={files}
              onNavigate={handleNavigate}
              onDownload={handleDownload}
              currentPath={currentPath}
              selectedItems={selectedItems}
              onSelectionChange={handleSelectionChange}
            />
          )}
        </div>
      </div>

      {selectedItems.size > 0 && (
        <div className="fixed bottom-0 left-0 right-0 bg-white border-t border-border shadow-lg animate-fade-in z-50">
          <div className="max-w-5xl mx-auto px-4 py-3 flex items-center justify-between">
            <span className="text-sm text-neutral-600">已选择 {selectedItems.size} 项</span>
            <div className="flex items-center gap-3">
              <button
                onClick={() => setSelectedItems(new Set())}
                className="text-sm px-4 py-2 rounded-lg border border-border text-neutral-600 hover:bg-neutral-50 transition-colors"
              >
                取消选择
              </button>
              <button
                onClick={handleBatchDownload}
                className="text-sm px-4 py-2 rounded-lg bg-neutral-900 text-white hover:bg-neutral-800 transition-colors flex items-center gap-2"
              >
                <i className="fa-solid fa-download text-xs" />
                打包下载
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
