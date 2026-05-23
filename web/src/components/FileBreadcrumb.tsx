interface FileBreadcrumbProps {
  path: string;
  rootPath?: string;
  onNavigate: (path: string) => void;
}

function normalizePath(path: string): string {
  if (!path) return '/';
  const normalized = '/' + path.split('/').filter(Boolean).join('/');
  return normalized === '//' ? '/' : normalized;
}

function relativeSegments(path: string, rootPath: string): string[] {
  const normalizedPath = normalizePath(path);
  const normalizedRoot = normalizePath(rootPath);

  if (normalizedRoot === '/') {
    return normalizedPath.split('/').filter(Boolean);
  }

  if (normalizedPath === normalizedRoot) {
    return [];
  }

  if (normalizedPath.startsWith(`${normalizedRoot}/`)) {
    return normalizedPath.slice(normalizedRoot.length + 1).split('/').filter(Boolean);
  }

  return [];
}

export default function FileBreadcrumb({ path, rootPath = '/', onNavigate }: FileBreadcrumbProps) {
  const normalizedRoot = normalizePath(rootPath);
  const segments = relativeSegments(path, normalizedRoot);

  return (
    <nav className="flex items-center gap-1 text-sm overflow-x-auto pb-1">
      <button
        onClick={() => onNavigate(normalizedRoot)}
        className="flex items-center gap-1.5 px-2 py-1 rounded-md text-neutral-600 hover:text-neutral-900 hover:bg-neutral-100 transition-colors whitespace-nowrap"
      >
        <i className="fa-solid fa-house text-xs" />
        <span>Root</span>
      </button>
      {segments.map((seg, i) => {
        const relativePath = segments.slice(0, i + 1).join('/');
        const fullPath = normalizedRoot === '/' ? `/${relativePath}` : `${normalizedRoot}/${relativePath}`;
        const isLast = i === segments.length - 1;
        return (
          <span key={fullPath} className="flex items-center whitespace-nowrap">
            <i className="fa-solid fa-chevron-right text-[10px] text-neutral-300 mx-0.5" />
            {isLast ? (
              <span className="px-2 py-1 text-neutral-900 font-medium">{seg}</span>
            ) : (
              <button
                onClick={() => onNavigate(fullPath)}
                className="px-2 py-1 rounded-md text-neutral-600 hover:text-neutral-900 hover:bg-neutral-100 transition-colors"
              >
                {seg}
              </button>
            )}
          </span>
        );
      })}
    </nav>
  );
}
