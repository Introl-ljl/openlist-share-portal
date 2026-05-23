interface FileItem {
  name: string;
  size: number;
  is_dir: boolean;
  modified: string;
}

interface FileListProps {
  files: FileItem[];
  onNavigate: (path: string) => void;
  onDownload: (path: string) => void;
  currentPath: string;
  selectedItems: Set<string>;
  onSelectionChange: (selected: Set<string>) => void;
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

function formatDate(dateStr: string): string {
  if (!dateStr) return '-';
  try {
    const d = new Date(dateStr);
    const year = d.getFullYear();
    const month = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    const hour = String(d.getHours()).padStart(2, '0');
    const min = String(d.getMinutes()).padStart(2, '0');
    return `${year}-${month}-${day} ${hour}:${min}`;
  } catch {
    return dateStr;
  }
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

export default function FileList({ files, onNavigate, onDownload, currentPath, selectedItems, onSelectionChange }: FileListProps) {
  const allNames = files.map((f) => f.name);
  const allSelected = files.length > 0 && allNames.every((n) => selectedItems.has(n));
  const someSelected = files.some((f) => selectedItems.has(f.name));

  const toggleItem = (name: string) => {
    const next = new Set(selectedItems);
    if (next.has(name)) {
      next.delete(name);
    } else {
      next.add(name);
    }
    onSelectionChange(next);
  };

  const toggleSelectAll = () => {
    if (allSelected) {
      const next = new Set(selectedItems);
      for (const n of allNames) next.delete(n);
      onSelectionChange(next);
    } else {
      const next = new Set(selectedItems);
      for (const n of allNames) next.add(n);
      onSelectionChange(next);
    }
  };

  if (files.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center py-20 text-neutral-400">
        <i className="fa-regular fa-folder-open text-4xl mb-3" />
        <p className="text-sm">此目录为空</p>
      </div>
    );
  }

  return (
    <div>
      <div className="flex items-center gap-2 px-4 py-2 border-b border-border bg-neutral-50">
        <label className="flex items-center gap-2 cursor-pointer select-none">
          <input
            type="checkbox"
            checked={allSelected}
            ref={(el) => {
              if (el) el.indeterminate = someSelected && !allSelected;
            }}
            onChange={toggleSelectAll}
            className="w-4 h-4 rounded border-neutral-300 text-neutral-900 focus:ring-neutral-900/20"
          />
          <span className="text-xs text-neutral-500">
            {someSelected ? `已选 ${selectedItems.size} 项` : '全选'}
          </span>
        </label>
      </div>

      <div className="divide-y divide-border">
        {files.map((file) => {
          const fullPath = currentPath === '/'
            ? '/' + file.name
            : currentPath + '/' + file.name;
          const checked = selectedItems.has(file.name);

          if (file.is_dir) {
            return (
              <div
                key={fullPath}
                className="flex items-center gap-3 px-4 py-3 hover:bg-neutral-50 transition-colors group"
              >
                <input
                  type="checkbox"
                  checked={checked}
                  onChange={() => toggleItem(file.name)}
                  className="w-4 h-4 rounded border-neutral-300 text-neutral-900 focus:ring-neutral-900/20 shrink-0"
                />
                <i className="fa-solid fa-folder text-neutral-400 group-hover:text-neutral-900 transition-colors w-5 text-center" />
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-medium text-neutral-900 truncate">{file.name}</p>
                </div>
                <span className="text-xs text-neutral-400">{formatDate(file.modified)}</span>
                <button
                  onClick={() => onNavigate(fullPath)}
                  className="shrink-0 w-7 h-7 flex items-center justify-center rounded-md text-neutral-300 hover:text-neutral-900 hover:bg-neutral-100 transition-colors"
                  title="进入目录"
                >
                  <i className="fa-solid fa-chevron-right text-[10px]" />
                </button>
              </div>
            );
          }

          return (
            <div
              key={fullPath}
              className="flex items-center gap-3 px-4 py-3 hover:bg-neutral-50 transition-colors group"
            >
              <input
                type="checkbox"
                checked={checked}
                onChange={() => toggleItem(file.name)}
                className="w-4 h-4 rounded border-neutral-300 text-neutral-900 focus:ring-neutral-900/20 shrink-0"
              />
              <i className={`fa-solid ${getFileIcon(file.name)} text-neutral-400 w-5 text-center`} />
              <div className="min-w-0 flex-1">
                <p className="text-sm font-medium text-neutral-900 truncate">{file.name}</p>
              </div>
              <span className="text-xs text-neutral-400 tabular-nums">{formatSize(file.size)}</span>
              <span className="text-xs text-neutral-300 hidden sm:inline">{formatDate(file.modified)}</span>
              <button
                onClick={() => onDownload(fullPath)}
                className="shrink-0 w-7 h-7 flex items-center justify-center rounded-md text-neutral-300 hover:text-neutral-900 hover:bg-neutral-100 transition-colors"
                title="下载"
              >
                <i className="fa-solid fa-download text-xs" />
              </button>
            </div>
          );
        })}
      </div>
    </div>
  );
}
