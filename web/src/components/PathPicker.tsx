import { useState, useEffect, useCallback, useRef } from 'react';
import { api, ApiError } from '../api/client';

interface FileItem {
  name: string;
  size: number;
  is_dir: boolean;
  modified: string;
}

interface PathPickerProps {
  onSelect: (path: string, selectedItems: string[]) => void;
  selectedPath?: string;
  initialSelectedItems?: string[];
  allowFileSelection?: boolean;
  multiple?: boolean;
}

function formatSize(bytes: number): string {
  if (bytes === 0) return '-';
  const units = ['B', 'KB', 'MB', 'GB'];
  let i = 0;
  let size = bytes;
  while (size >= 1024 && i < units.length - 1) {
    size /= 1024;
    i++;
  }
  return `${size.toFixed(i > 0 ? 1 : 0)} ${units[i]}`;
}

function getFileIcon(name: string): string {
  const ext = name.split('.').pop()?.toLowerCase() || '';
  const map: Record<string, string> = {
    pdf: 'fa-file-pdf',
    doc: 'fa-file-word', docx: 'fa-file-word',
    xls: 'fa-file-excel', xlsx: 'fa-file-excel',
    ppt: 'fa-file-powerpoint', pptx: 'fa-file-powerpoint',
    zip: 'fa-file-zipper', rar: 'fa-file-zipper', '7z': 'fa-file-zipper', tar: 'fa-file-zipper', gz: 'fa-file-zipper',
    jpg: 'fa-file-image', jpeg: 'fa-file-image', png: 'fa-file-image', gif: 'fa-file-image', svg: 'fa-file-image', webp: 'fa-file-image',
    mp4: 'fa-file-video', mov: 'fa-file-video', avi: 'fa-file-video', mkv: 'fa-file-video',
    mp3: 'fa-file-audio', wav: 'fa-file-audio', flac: 'fa-file-audio',
    js: 'fa-file-code', ts: 'fa-file-code', py: 'fa-file-code', go: 'fa-file-code', rs: 'fa-file-code', java: 'fa-file-code', html: 'fa-file-code', css: 'fa-file-code',
    txt: 'fa-file-lines', md: 'fa-file-lines', log: 'fa-file-lines',
  };
  return map[ext] || 'fa-file';
}

export default function PathPicker({ onSelect, selectedPath = '/', initialSelectedItems, allowFileSelection = true, multiple = true }: PathPickerProps) {
  const [currentPath, setCurrentPath] = useState(selectedPath);
  const [items, setItems] = useState<FileItem[]>([]);
  const [selectedNames, setSelectedNames] = useState<Set<string>>(new Set());
  const [anySelected, setAnySelected] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [blockingHint, setBlockingHint] = useState('');
  const initialApplied = useRef(false);

  useEffect(() => {
    setAnySelected(selectedNames.size > 0);
    setBlockingHint('');
  }, [selectedNames]);

  const loadItems = useCallback(async (path: string, preselect?: string[]) => {
    setLoading(true);
    setError('');
    setSelectedNames(new Set());
    try {
      const result = await api.get<{ content: FileItem[] }>(`/api/admin/files?path=${encodeURIComponent(path)}`);
      setItems(result.content || []);
      if (preselect && preselect.length > 0) {
        setSelectedNames(new Set(preselect));
      }
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('加载目录失败');
      }
      setItems([]);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!initialApplied.current && initialSelectedItems && initialSelectedItems.length > 0) {
      initialApplied.current = true;
      loadItems(currentPath, initialSelectedItems);
    } else {
      if (!initialApplied.current) initialApplied.current = true;
      loadItems(currentPath);
    }
  }, [currentPath, loadItems]);

  const pathSegments = currentPath.split('/').filter(Boolean);

  const navigateTo = (path: string) => {
    setCurrentPath(path);
  };

  const toggleItem = (name: string) => {
    setSelectedNames(prev => {
      const next = new Set(prev);
      if (next.has(name)) {
        next.delete(name);
      } else {
        next.add(name);
      }
      return next;
    });
  };

  const selectAll = () => {
    if (allowFileSelection) {
      setSelectedNames(new Set(items.map(i => i.name)));
    } else {
      setSelectedNames(new Set(items.filter(i => i.is_dir).map(i => i.name)));
    }
  };

  const deselectAll = () => {
    setSelectedNames(new Set());
  };

  const handleConfirm = () => {
    onSelect(currentPath, anySelected ? Array.from(selectedNames).sort() : []);
  };

  const sortedItems = [...items].sort((a, b) => {
    if (a.is_dir !== b.is_dir) return a.is_dir ? -1 : 1;
    return a.name.localeCompare(b.name);
  });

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

      {items.length > 0 && multiple && (
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={selectAll}
            className="text-xs px-2.5 py-1 rounded-md border border-border text-neutral-600 hover:bg-neutral-50 transition-colors"
          >
            全选
          </button>
          <button
            type="button"
            onClick={deselectAll}
            className="text-xs px-2.5 py-1 rounded-md border border-border text-neutral-600 hover:bg-neutral-50 transition-colors"
          >
            取消全选
          </button>
          {anySelected && (
            <span className="text-xs text-neutral-500 ml-auto">已选 {selectedNames.size} 项</span>
          )}
        </div>
      )}

      {blockingHint && (
        <div className="flex items-center gap-2 text-sm text-amber-600 bg-amber-50 border border-amber-200 rounded-md px-3 py-2 animate-fade-in">
          <i className="fa-solid fa-circle-exclamation text-xs shrink-0" />
          <span className="flex-1">{blockingHint}</span>
          <button
            onClick={() => setBlockingHint('')}
            className="shrink-0 text-amber-400 hover:text-amber-600 transition-colors"
          >
            <i className="fa-solid fa-xmark text-xs" />
          </button>
        </div>
      )}

      <div className="border border-border rounded-lg max-h-48 overflow-y-auto bg-white">
        {loading ? (
          <div className="flex items-center justify-center py-8">
            <i className="fa-solid fa-spinner fa-spin text-neutral-400" />
          </div>
        ) : error ? (
          <p className="text-red-500 text-sm p-4">{error}</p>
        ) : sortedItems.length === 0 ? (
          <p className="text-neutral-400 text-sm p-4 text-center">此目录为空</p>
        ) : (
          <ul className="divide-y divide-border">
            {sortedItems.map((item) => {
              const checked = selectedNames.has(item.name);
              const isFileDisabled = !allowFileSelection && !item.is_dir;
              return (
                <li key={item.name}>
                  <div
                    className={`flex items-center gap-2 px-4 py-2.5 hover:bg-neutral-50 transition-colors ${isFileDisabled ? 'opacity-50 cursor-not-allowed' : ''}`}
                    onClick={isFileDisabled ? () => setBlockingHint('收集链接仅支持选择目录，不支持选择单个文件') : undefined}
                    title={isFileDisabled ? '收集链接仅支持选择目录，不支持选择单个文件' : undefined}
                  >
                    <label className={`flex items-center gap-2 min-w-0 flex-1 ${isFileDisabled ? 'cursor-not-allowed' : 'cursor-pointer'}`}>
                      {isFileDisabled ? (
                        <i className="fa-solid fa-ban text-neutral-400 text-xs shrink-0" />
                      ) : multiple ? (
                        <input
                          type="checkbox"
                          checked={checked}
                          onChange={() => toggleItem(item.name)}
                          className="w-4 h-4 rounded border-neutral-300 text-neutral-900 focus:ring-neutral-900/20 shrink-0"
                        />
                      ) : null}
                      {item.is_dir ? (
                        <i className="fa-solid fa-folder text-neutral-400 text-xs shrink-0" />
                      ) : (
                        <i className={`fa-solid ${getFileIcon(item.name)} text-neutral-400 text-xs shrink-0`} />
                      )}
                      <span className="text-sm text-neutral-900 truncate">{item.name}</span>
                    </label>
                    {item.is_dir ? (
                      <button
                        type="button"
                        onClick={() => navigateTo(currentPath === '/' ? '/' + item.name : currentPath + '/' + item.name)}
                        className="shrink-0 w-7 h-7 flex items-center justify-center rounded-md text-neutral-400 hover:text-neutral-900 hover:bg-neutral-100 transition-colors"
                        title="进入子目录"
                      >
                        <i className="fa-solid fa-chevron-right text-[10px]" />
                      </button>
                    ) : (
                      <span className="text-xs text-neutral-400 tabular-nums shrink-0 w-16 text-right">{formatSize(item.size)}</span>
                    )}
                  </div>
                </li>
              );
            })}
          </ul>
        )}
      </div>

      <div className="flex justify-end">
        <button
          type="button"
          onClick={handleConfirm}
          className="btn-primary"
        >
          <i className="fa-solid fa-check mr-2" />
          {multiple && anySelected ? `选择 ${selectedNames.size} 项` : '选择此目录'}
        </button>
      </div>
    </div>
  );
}
