import { useState, useEffect, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { api, ApiError } from '../api/client';
import PathPicker from '../components/PathPicker';

// --- Types ---

interface ShareLink {
  id: number;
  code: string;
  path: string;
  selected_items?: string[] | null;
  has_password: boolean;
  expires_at: string | null;
  enabled: boolean;
  download_count: number;
  visit_count: number;
  max_visit_count: number | null;
  created_at: string;
}

interface CollectionLink {
  id: number;
  code: string;
  target_path: string;
  deadline: string;
  form_fields?: CollectionFormField[];
  max_file_size: number;
  allow_folder: boolean;
  enabled: boolean;
  submission_count: number;
  created_at: string;
}

interface CollectionFormField {
  key: string;
  label: string;
  required: boolean;
}

interface Submission {
  id: number;
  submitter_name: string;
  submitter_id: string;
  form_data?: Record<string, string>;
  file_name: string;
  file_size: number;
  submitted_at: string;
}

interface MeResponse {
  logged_in: boolean;
  username?: string;
}

// --- Helpers ---

function formatDate(d: string | null): string {
  if (!d) return '-';
  try {
    const date = new Date(d);
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    const hour = String(date.getHours()).padStart(2, '0');
    const min = String(date.getMinutes()).padStart(2, '0');
    return `${year}-${month}-${day} ${hour}:${min}`;
  } catch {
    return d;
  }
}

function formatSize(bytes: number): string {
  if (!bytes) return '-';
  const units = ['B', 'KB', 'MB', 'GB'];
  let i = 0;
  let size = bytes;
  while (size >= 1024 && i < units.length - 1) {
    size /= 1024;
    i++;
  }
  return `${size.toFixed(i > 0 ? 1 : 0)} ${units[i]}`;
}

const BASE_URL = window.location.origin;

function toRFC3339(datetimeLocal: string): string {
  return new Date(datetimeLocal).toISOString();
}

function makeFieldKey(label: string, index: number): string {
  const key = label
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '_')
    .replace(/^_+|_+$/g, '');
  return key || `field_${index + 1}`;
}

async function copyToClipboard(text: string): Promise<boolean> {
  if (navigator.clipboard) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {}
  }
  const textarea = document.createElement('textarea');
  textarea.value = text;
  textarea.style.position = 'fixed';
  textarea.style.opacity = '0';
  document.body.appendChild(textarea);
  textarea.select();
  const ok = document.execCommand('copy');
  document.body.removeChild(textarea);
  return ok;
}

// --- Modal ---

function Modal({ title, onClose, children }: { title: string; onClose: () => void; children: React.ReactNode }) {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 animate-fade-in">
      <div className="fixed inset-0 bg-black/50 backdrop-blur-sm" onClick={onClose} />
      <div className="relative bg-white rounded-lg shadow-modal max-w-lg w-full max-h-[90vh] overflow-y-auto p-6 animate-slide-up">
        <div className="flex items-center justify-between mb-5">
          <h2 className="text-base font-semibold text-neutral-900">{title}</h2>
          <button onClick={onClose} className="w-8 h-8 rounded-md flex items-center justify-center text-neutral-400 hover:text-neutral-900 hover:bg-neutral-100 transition-colors">
            <i className="fa-solid fa-xmark" />
          </button>
        </div>
        {children}
      </div>
    </div>
  );
}

// --- PLACEHOLDER_CREATE_SHARE ---

function CreateShareDialog({ onClose, onCreated }: { onClose: () => void; onCreated?: () => void }) {
  const [step, setStep] = useState<'path' | 'options'>('path');
  const [selectedPath, setSelectedPath] = useState('/');
  const [selectedItems, setSelectedItems] = useState<string[]>([]);
  const [password, setPassword] = useState('');
  const [expiresAt, setExpiresAt] = useState('');
  const [maxVisitCount, setMaxVisitCount] = useState('');
  const [creating, setCreating] = useState(false);
  const [createdUrl, setCreatedUrl] = useState('');
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState('');

  const handleSelectPath = (path: string, items: string[]) => {
    setSelectedPath(path);
    setSelectedItems(items);
    setStep('options');
  };

  const handleCreate = async () => {
    setError('');
    setCreating(true);
    try {
      const body: Record<string, unknown> = { path: selectedPath };
      if (selectedItems.length > 0) body.selected_items = selectedItems;
      if (password.trim()) body.password = password.trim();
      if (expiresAt) body.expires_at = toRFC3339(expiresAt);
      if (maxVisitCount) body.max_visit_count = parseInt(maxVisitCount, 10);

      const result = await api.post<{ code: string }>('/api/admin/shares', body);
      setCreatedUrl(`${BASE_URL}/s/${result.code}`);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : '创建失败');
    } finally {
      setCreating(false);
    }
  };

  const handleCreatedClose = () => {
    onClose();
    onCreated?.();
  };

  if (createdUrl) {
    return (
      <Modal title="创建成功" onClose={handleCreatedClose}>
        <div className="text-center py-4">
          <div className="w-12 h-12 mx-auto rounded-full bg-neutral-900 flex items-center justify-center mb-4">
            <i className="fa-solid fa-check text-white" />
          </div>
          <label className="block text-sm font-medium text-neutral-700 mb-2">分享链接</label>
          <div className="flex items-center gap-2">
            <input
              readOnly
              value={createdUrl}
              className="flex-1 !bg-neutral-50 !border-border text-sm"
              onClick={(e) => (e.target as HTMLInputElement).select()}
            />
            <button
              onClick={async () => { setCopied(await copyToClipboard(createdUrl)); setTimeout(() => setCopied(false), 1500); }}
              className="btn-primary"
            >
              <i className={`fa-solid ${copied ? 'fa-check' : 'fa-copy'} mr-1.5`} />{copied ? '已复制' : '复制'}
            </button>
          </div>
          <button onClick={handleCreatedClose} className="mt-4 text-sm text-neutral-500 hover:text-neutral-700 transition-colors">
            关闭
          </button>
        </div>
      </Modal>
    );
  }

  if (step === 'path') {
    return (
      <Modal title="选择分享内容" onClose={onClose}>
        <PathPicker onSelect={handleSelectPath} selectedPath={selectedPath} />
      </Modal>
    );
  }

  return (
    <Modal title="分享设置" onClose={onClose}>
      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">
            {selectedItems.length > 0 ? '分享内容' : '目录路径'}
          </label>
          <div className="text-sm text-neutral-900 bg-neutral-50 rounded-md px-3 py-2 border border-border">
            <div className="font-mono">{selectedPath}</div>
            {selectedItems.length > 0 && (
              <div className="mt-1.5 text-xs text-neutral-500 border-t border-border pt-1.5">
                <span className="font-medium">{selectedItems.length}</span> 项:
                <span className="ml-1">{selectedItems.slice(0, 5).join(', ')}{selectedItems.length > 5 ? `...` : ''}</span>
              </div>
            )}
          </div>
        </div>

        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">
            密码 <span className="text-neutral-400 font-normal">(可选)</span>
          </label>
          <input
            type="text"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="留空则无需密码"
          />
        </div>

          <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">
            过期时间 <span className="text-neutral-400 font-normal">(可选)</span>
          </label>
          <input
            type="datetime-local"
            value={expiresAt}
            onChange={(e) => setExpiresAt(e.target.value)}
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">
            访问次数限制 <span className="text-neutral-400 font-normal">(可选)</span>
          </label>
          <input
            type="number"
            min="1"
            value={maxVisitCount}
            onChange={(e) => setMaxVisitCount(e.target.value)}
            placeholder="留空则不限制"
          />
        </div>

        {error && (
          <div className="flex items-center gap-2 text-sm text-red-600 bg-red-50 border border-red-100 rounded-md px-3 py-2">
            <i className="fa-solid fa-circle-exclamation text-xs" />
            <span>{error}</span>
          </div>
        )}

        <div className="flex justify-end gap-3 pt-2">
          <button onClick={() => setStep('path')} className="btn-ghost">
            <i className="fa-solid fa-arrow-left mr-1.5" />返回
          </button>
          <button onClick={handleCreate} disabled={creating} className="btn-primary">
            {creating ? <><i className="fa-solid fa-spinner fa-spin mr-2" />创建中</> : '创建'}
          </button>
        </div>
      </div>
    </Modal>
  );
}

// --- Edit Share ---

function EditShareDialog({ share, onClose, onSaved }: { share: ShareLink; onClose: () => void; onSaved?: () => void }) {
  const [step, setStep] = useState<'options' | 'picker'>('options');
  const [selectedItems, setSelectedItems] = useState<string[]>(share.selected_items || []);
  const [password, setPassword] = useState('');
  const [expiresAt, setExpiresAt] = useState(share.expires_at ? share.expires_at.slice(0, 16) : '');
  const [maxVisitCount, setMaxVisitCount] = useState(share.max_visit_count ? String(share.max_visit_count) : '');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const handlePickItems = (_path: string, items: string[]) => {
    setSelectedItems(items);
    setStep('options');
  };

  const handleSave = async () => {
    setError('');
    setSaving(true);
    try {
      const body: Record<string, unknown> = { selected_items: selectedItems };
      if (password.trim()) body.password = password.trim();
      if (expiresAt) {
        body.expires_at = toRFC3339(expiresAt);
      } else if (share.expires_at) {
        body.expires_at = null;
      }
      if (maxVisitCount) {
        body.max_visit_count = parseInt(maxVisitCount, 10);
      } else {
        body.max_visit_count = null;
      }
      await api.put(`/api/admin/shares/${share.id}`, body);
      onSaved?.();
      onClose();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : '保存失败');
    } finally {
      setSaving(false);
    }
  };

  if (step === 'picker') {
    return (
      <Modal title="重新选择分享内容" onClose={onClose}>
        <PathPicker
          onSelect={handlePickItems}
          selectedPath={share.path}
          initialSelectedItems={share.selected_items || []}
        />
      </Modal>
    );
  }

  return (
    <Modal title="编辑分享" onClose={onClose}>
      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">目录路径</label>
          <div className="text-sm text-neutral-900 bg-neutral-50 rounded-md px-3 py-2 border border-border font-mono">{share.path}</div>
        </div>

        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">开放范围</label>
          <div className="flex items-center justify-between text-sm bg-neutral-50 rounded-md px-3 py-2 border border-border">
            <div>
              {selectedItems.length > 0 ? (
                <>
                  <span className="text-neutral-900 font-medium">已选 {selectedItems.length} 项</span>
                  <p className="text-xs text-neutral-500 mt-0.5">
                    {selectedItems.slice(0, 5).join(', ')}{selectedItems.length > 5 ? ' ...' : ''}
                  </p>
                </>
              ) : (
                <span className="text-neutral-900 font-medium">全目录</span>
              )}
            </div>
            <button onClick={() => setStep('picker')} className="btn-ghost text-xs h-7 px-2">
              <i className="fa-solid fa-pen mr-1" />修改
            </button>
          </div>
        </div>

        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">
            密码 <span className="text-neutral-400 font-normal">(留空不修改)</span>
          </label>
          <input
            type="text"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="留空则不修改密码"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">
            过期时间 <span className="text-neutral-400 font-normal">(可选)</span>
          </label>
          <input
            type="datetime-local"
            value={expiresAt}
            onChange={(e) => setExpiresAt(e.target.value)}
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">
            访问次数限制 <span className="text-neutral-400 font-normal">(可选)</span>
          </label>
          <input
            type="number"
            min="1"
            value={maxVisitCount}
            onChange={(e) => setMaxVisitCount(e.target.value)}
            placeholder="留空则不限制"
          />
          <p className="text-xs text-neutral-400 mt-1">
            已访问 <span className="font-mono font-medium text-neutral-600">{share.visit_count}</span> 次
            {share.max_visit_count != null && (
              <span> / 上限 <span className="font-mono font-medium text-neutral-600">{share.max_visit_count}</span></span>
            )}
            {!share.enabled && share.max_visit_count != null && share.visit_count >= share.max_visit_count && (
              <span className="text-amber-600 ml-2">已达上限，请修改限制后重新启用</span>
            )}
          </p>
        </div>

        {error && (
          <div className="flex items-center gap-2 text-sm text-red-600 bg-red-50 border border-red-100 rounded-md px-3 py-2">
            <i className="fa-solid fa-circle-exclamation text-xs" />
            <span>{error}</span>
          </div>
        )}

        <div className="flex justify-end gap-3 pt-2">
          <button onClick={onClose} className="btn-ghost">取消</button>
          <button onClick={handleSave} disabled={saving} className="btn-primary">
            {saving ? <><i className="fa-solid fa-spinner fa-spin mr-2" />保存中</> : '保存'}
          </button>
        </div>
      </div>
    </Modal>
  );
}

// --- Edit Collection ---

function EditCollectionDialog({ collection, onClose, onSaved }: { collection: CollectionLink; onClose: () => void; onSaved?: () => void }) {
  const [deadline, setDeadline] = useState(collection.deadline ? collection.deadline.slice(0, 16) : '');
  const [formFields, setFormFields] = useState<CollectionFormField[]>(collection.form_fields || []);
  const [maxFileSize, setMaxFileSize] = useState(collection.max_file_size > 0 ? Math.round(collection.max_file_size / (1024 * 1024)) : 0);
  const [allowFolder, setAllowFolder] = useState(collection.allow_folder);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const updateFormField = (index: number, patch: Partial<CollectionFormField>) => {
    setFormFields(prev => prev.map((field, i) => i === index ? { ...field, ...patch } : field));
  };

  const addFormField = () => {
    setFormFields(prev => [...prev, { key: `field_${prev.length + 1}`, label: '', required: true }]);
  };

  const removeFormField = (index: number) => {
    setFormFields(prev => prev.filter((_, i) => i !== index));
  };

  const handleSave = async () => {
    const normalizedFields = formFields
      .map((field, index) => ({
        key: makeFieldKey(field.key || field.label, index),
        label: field.label.trim(),
        required: field.required,
      }))
      .filter(field => field.label);
    setError('');
    setSaving(true);
    try {
      const body: Record<string, unknown> = {};
      if (deadline) {
        body.deadline = toRFC3339(deadline);
      } else if (collection.deadline) {
        body.deadline = null;
      }
      body.form_fields = normalizedFields;
      body.max_file_size = maxFileSize > 0 ? maxFileSize * 1024 * 1024 : 0;
      body.allow_folder = allowFolder;

      await api.put(`/api/admin/collections/${collection.id}`, body);
      onSaved?.();
      onClose();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : '保存失败');
    } finally {
      setSaving(false);
    }
  };

  return (
    <Modal title="编辑收集" onClose={onClose}>
      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">目标目录</label>
          <div className="text-sm text-neutral-900 bg-neutral-50 rounded-md px-3 py-2 border border-border font-mono">{collection.target_path}</div>
        </div>

        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">截止时间</label>
          <input
            type="datetime-local"
            value={deadline}
            onChange={(e) => setDeadline(e.target.value)}
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">
            最大文件大小 <span className="text-neutral-400 font-normal">(MB，0 使用全局默认值)</span>
          </label>
          <input
            type="number"
            min="0"
            value={maxFileSize || ''}
            onChange={(e) => setMaxFileSize(Number(e.target.value) || 0)}
            placeholder="使用全局默认值"
          />
        </div>

        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={allowFolder}
            onChange={(e) => setAllowFolder(e.target.checked)}
            className="w-4 h-4 rounded border-neutral-300 text-neutral-900 focus:ring-neutral-900/20"
          />
          <span className="text-sm text-neutral-700">允许上传文件夹</span>
        </label>

        <div>
          <div className="flex items-center justify-between mb-2">
            <label className="block text-sm font-medium text-neutral-700">填写信息</label>
            <button type="button" onClick={addFormField} className="btn-ghost text-xs h-7 px-2">
              <i className="fa-solid fa-plus mr-1" />添加字段
            </button>
          </div>
          <div className="space-y-2">
            {formFields.length === 0 && (
              <p className="text-sm text-neutral-400 bg-neutral-50 rounded-md px-3 py-2 border border-border">不需要填写额外信息</p>
            )}
            {formFields.map((field, index) => (
              <div key={index} className="flex items-center gap-2">
                <input
                  type="text"
                  value={field.label}
                  onChange={(e) => updateFormField(index, { label: e.target.value, key: makeFieldKey(e.target.value, index) })}
                  placeholder="字段名称"
                  className="flex-1"
                />
                <label className="flex items-center gap-1.5 text-sm text-neutral-600 whitespace-nowrap cursor-pointer">
                  <input
                    type="checkbox"
                    checked={field.required}
                    onChange={(e) => updateFormField(index, { required: e.target.checked })}
                    className="w-4 h-4 rounded border-neutral-300 text-neutral-900 focus:ring-neutral-900/20"
                  />
                  必填
                </label>
                <button type="button" onClick={() => removeFormField(index)} className="btn-danger h-8 px-2">
                  <i className="fa-solid fa-trash-can" />
                </button>
              </div>
            ))}
          </div>
        </div>

        {error && (
          <div className="flex items-center gap-2 text-sm text-red-600 bg-red-50 border border-red-100 rounded-md px-3 py-2">
            <i className="fa-solid fa-circle-exclamation text-xs" />
            <span>{error}</span>
          </div>
        )}

        <div className="flex justify-end gap-3 pt-2">
          <button onClick={onClose} className="btn-ghost">取消</button>
          <button onClick={handleSave} disabled={saving} className="btn-primary">
            {saving ? <><i className="fa-solid fa-spinner fa-spin mr-2" />保存中</> : '保存'}
          </button>
        </div>
      </div>
    </Modal>
  );
}

// --- PLACEHOLDER_CREATE_COLLECTION ---

function CreateCollectionDialog({ onClose, onCreated }: { onClose: () => void; onCreated?: () => void }) {
  const [step, setStep] = useState<'path' | 'options'>('path');
  const [selectedPath, setSelectedPath] = useState('/');
  const [deadline, setDeadline] = useState('');
  const [formFields, setFormFields] = useState<CollectionFormField[]>([]);
  const [maxFileSize, setMaxFileSize] = useState(0);
  const [allowFolder, setAllowFolder] = useState(false);
  const [creating, setCreating] = useState(false);
  const [createdUrl, setCreatedUrl] = useState('');
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState('');

  const handleSelectPath = (path: string, _items?: string[]) => {
    setSelectedPath(path);
    setStep('options');
  };

  const handleCreate = async () => {
    if (!deadline) return;
    const normalizedFields = formFields
      .map((field, index) => ({
        key: makeFieldKey(field.key || field.label, index),
        label: field.label.trim(),
        required: field.required,
      }))
      .filter(field => field.label);
    setError('');
    setCreating(true);
    try {
      const result = await api.post<{ code: string }>('/api/admin/collections', {
        target_path: selectedPath,
        deadline: toRFC3339(deadline),
        form_fields: normalizedFields,
        max_file_size: maxFileSize > 0 ? maxFileSize * 1024 * 1024 : 0,
        allow_folder: allowFolder,
      });
      setCreatedUrl(`${BASE_URL}/c/${result.code}`);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : '创建失败');
    } finally {
      setCreating(false);
    }
  };

  const handleCreatedClose = () => {
    onClose();
    onCreated?.();
  };

  const updateFormField = (index: number, patch: Partial<CollectionFormField>) => {
    setFormFields(prev => prev.map((field, i) => i === index ? { ...field, ...patch } : field));
  };

  const addFormField = () => {
    setFormFields(prev => [...prev, { key: `field_${prev.length + 1}`, label: '', required: true }]);
  };

  const removeFormField = (index: number) => {
    setFormFields(prev => prev.filter((_, i) => i !== index));
  };

  if (createdUrl) {
    return (
      <Modal title="创建成功" onClose={handleCreatedClose}>
        <div className="text-center py-4">
          <div className="w-12 h-12 mx-auto rounded-full bg-neutral-900 flex items-center justify-center mb-4">
            <i className="fa-solid fa-check text-white" />
          </div>
          <label className="block text-sm font-medium text-neutral-700 mb-2">收集链接</label>
          <div className="flex items-center gap-2">
            <input
              readOnly
              value={createdUrl}
              className="flex-1 !bg-neutral-50 !border-border text-sm"
              onClick={(e) => (e.target as HTMLInputElement).select()}
            />
            <button
              onClick={async () => { setCopied(await copyToClipboard(createdUrl)); setTimeout(() => setCopied(false), 1500); }}
              className="btn-primary"
            >
              <i className={`fa-solid ${copied ? 'fa-check' : 'fa-copy'} mr-1.5`} />{copied ? '已复制' : '复制'}
            </button>
          </div>
          <button onClick={handleCreatedClose} className="mt-4 text-sm text-neutral-500 hover:text-neutral-700 transition-colors">
            关闭
          </button>
        </div>
      </Modal>
    );
  }

  if (step === 'path') {
    return (
      <Modal title="选择收集目录" onClose={onClose}>
        <PathPicker onSelect={handleSelectPath} selectedPath={selectedPath} allowFileSelection={false} multiple={false} />
      </Modal>
    );
  }

  return (
    <Modal title="收集设置" onClose={onClose}>
      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">目标目录</label>
          <div className="text-sm text-neutral-900 bg-neutral-50 rounded-md px-3 py-2 border border-border font-mono">{selectedPath}</div>
        </div>

        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">截止时间</label>
          <input
            type="datetime-local"
            value={deadline}
            onChange={(e) => setDeadline(e.target.value)}
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">
            最大文件大小 <span className="text-neutral-400 font-normal">(MB，留空使用全局默认值)</span>
          </label>
          <input
            type="number"
            min="0"
            value={maxFileSize || ''}
            onChange={(e) => setMaxFileSize(Number(e.target.value) || 0)}
            placeholder="使用全局默认值"
          />
        </div>

        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={allowFolder}
            onChange={(e) => setAllowFolder(e.target.checked)}
            className="w-4 h-4 rounded border-neutral-300 text-neutral-900 focus:ring-neutral-900/20"
          />
          <span className="text-sm text-neutral-700">允许上传文件夹</span>
        </label>

        <div>
          <div className="flex items-center justify-between mb-2">
            <label className="block text-sm font-medium text-neutral-700">填写信息</label>
            <button type="button" onClick={addFormField} className="btn-ghost text-xs h-7 px-2">
              <i className="fa-solid fa-plus mr-1" />添加字段
            </button>
          </div>
          <div className="space-y-2">
            {formFields.length === 0 && (
              <p className="text-sm text-neutral-400 bg-neutral-50 rounded-md px-3 py-2 border border-border">不需要填写额外信息</p>
            )}
            {formFields.map((field, index) => (
              <div key={index} className="flex items-center gap-2">
                <input
                  type="text"
                  value={field.label}
                  onChange={(e) => updateFormField(index, { label: e.target.value, key: makeFieldKey(e.target.value, index) })}
                  placeholder="字段名称"
                  className="flex-1"
                />
                <label className="flex items-center gap-1.5 text-sm text-neutral-600 whitespace-nowrap cursor-pointer">
                  <input
                    type="checkbox"
                    checked={field.required}
                    onChange={(e) => updateFormField(index, { required: e.target.checked })}
                    className="w-4 h-4 rounded border-neutral-300 text-neutral-900 focus:ring-neutral-900/20"
                  />
                  必填
                </label>
                <button type="button" onClick={() => removeFormField(index)} className="btn-danger h-8 px-2">
                  <i className="fa-solid fa-trash-can" />
                </button>
              </div>
            ))}
          </div>
        </div>

        {error && (
          <div className="flex items-center gap-2 text-sm text-red-600 bg-red-50 border border-red-100 rounded-md px-3 py-2">
            <i className="fa-solid fa-circle-exclamation text-xs" />
            <span>{error}</span>
          </div>
        )}

        <div className="flex justify-end gap-3 pt-2">
          <button onClick={() => setStep('path')} className="btn-ghost">
            <i className="fa-solid fa-arrow-left mr-1.5" />返回
          </button>
          <button onClick={handleCreate} disabled={creating || !deadline} className="btn-primary">
            {creating ? <><i className="fa-solid fa-spinner fa-spin mr-2" />创建中</> : '创建'}
          </button>
        </div>
      </div>
    </Modal>
  );
}

// --- PLACEHOLDER_SUBMISSIONS_DRAWER ---

function SubmissionsDrawer({ collection, onClose }: { collection: CollectionLink; onClose: () => void }) {
  const [submissions, setSubmissions] = useState<Submission[]>([]);
  const [loading, setLoading] = useState(true);
  const fields = collection.form_fields || [];

  useEffect(() => {
    setLoading(true);
    api.get<{ content: Submission[] }>(`/api/admin/collections/${collection.id}/submissions`)
      .then((result) => setSubmissions(result.content || []))
      .catch(() => setSubmissions([]))
      .finally(() => setLoading(false));
  }, [collection.id]);

  return (
    <div className="fixed inset-0 z-50 flex justify-end animate-fade-in">
      <div className="fixed inset-0 bg-black/50 backdrop-blur-sm" onClick={onClose} />
      <div className="relative bg-white shadow-modal w-full max-w-lg overflow-y-auto animate-slide-right">
        <div className="sticky top-0 bg-white border-b border-border px-6 py-4 flex items-center justify-between z-10">
          <h2 className="text-base font-semibold text-neutral-900">提交记录</h2>
          <button onClick={onClose} className="w-8 h-8 rounded-md flex items-center justify-center text-neutral-400 hover:text-neutral-900 hover:bg-neutral-100 transition-colors">
            <i className="fa-solid fa-xmark" />
          </button>
        </div>

        <div className="p-6">
          {loading ? (
            <div className="flex justify-center py-12">
              <i className="fa-solid fa-spinner fa-spin text-neutral-400" />
            </div>
          ) : submissions.length === 0 ? (
            <div className="text-center py-12">
              <i className="fa-regular fa-inbox text-3xl text-neutral-300 mb-3" />
              <p className="text-sm text-neutral-400">暂无提交</p>
            </div>
          ) : (
            <div className="space-y-3">
              {submissions.map((s) => (
                <div key={s.id} className="border border-border rounded-lg p-4 hover:shadow-card transition-shadow">
                  <div className="flex items-center gap-2 mb-2">
                    <i className="fa-solid fa-file text-xs text-neutral-400" />
                    <p className="font-medium text-sm text-neutral-900 truncate">{s.file_name}</p>
                  </div>
                  <div className="text-xs text-neutral-500 space-y-1">
                    {fields.map((field) => (
                      <p key={field.key}>
                        <span className="text-neutral-400">{field.label}:</span>{' '}
                        {s.form_data?.[field.key] || (field.key === 'submitter_name' ? s.submitter_name : field.key === 'submitter_id' ? s.submitter_id : '-')}
                      </p>
                    ))}
                    <p><span className="text-neutral-400">大小:</span> {formatSize(s.file_size)}</p>
                    <p><span className="text-neutral-400">时间:</span> {formatDate(s.submitted_at)}</p>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

// --- PLACEHOLDER_TABLES ---

function ShareTable({ links, onRefresh, onEdit }: { links: ShareLink[]; onRefresh: () => void; onEdit: (link: ShareLink) => void }) {
  const [toggling, setToggling] = useState<number | null>(null);
  const [toggleError, setToggleError] = useState<string | null>(null);

  const handleToggle = async (id: number) => {
    setToggling(id);
    setToggleError(null);
    try {
      await api.post(`/api/admin/shares/${id}/toggle`);
      onRefresh();
    } catch (err) {
      const msg = err instanceof ApiError ? err.message : '操作失败';
      setToggleError(msg);
    } finally {
      setToggling(null);
    }
  };

  const handleDelete = async (id: number) => {
    if (!confirm('确定删除此分享链接？')) return;
    try {
      await api.delete(`/api/admin/shares/${id}`);
      onRefresh();
    } catch {
      // ignore
    }
  };

  if (links.length === 0) {
    return (
      <div className="text-center py-16">
        <i className="fa-regular fa-share-from-square text-3xl text-neutral-300 mb-3" />
        <p className="text-sm text-neutral-400">暂无分享链接</p>
      </div>
    );
  }

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-border text-left">
            <th className="pb-3 pr-4 font-medium text-neutral-500 text-xs uppercase tracking-wider">路径</th>
            <th className="pb-3 pr-4 font-medium text-neutral-500 text-xs uppercase tracking-wider">密码</th>
            <th className="pb-3 pr-4 font-medium text-neutral-500 text-xs uppercase tracking-wider">过期</th>
            <th className="pb-3 pr-4 font-medium text-neutral-500 text-xs uppercase tracking-wider">状态</th>
            <th className="pb-3 pr-4 font-medium text-neutral-500 text-xs uppercase tracking-wider">下载</th>
            <th className="pb-3 pr-4 font-medium text-neutral-500 text-xs uppercase tracking-wider">访问</th>
            <th className="pb-3 font-medium text-neutral-500 text-xs uppercase tracking-wider">操作</th>
          </tr>
        </thead>
        <tbody>
          {toggleError && (
            <tr>
              <td colSpan={7} className="py-2">
                <div className="flex items-center gap-2 text-sm text-red-600 bg-red-50 border border-red-100 rounded-md px-3 py-2">
                  <i className="fa-solid fa-circle-exclamation text-xs" />
                  <span>{toggleError}</span>
                  <button onClick={() => setToggleError(null)} className="ml-auto text-red-400 hover:text-red-600">
                    <i className="fa-solid fa-xmark" />
                  </button>
                </div>
              </td>
            </tr>
          )}
          {links.map((link) => (
            <tr key={link.id} className="border-b border-border/50 hover:bg-neutral-50 transition-colors">
              <td className="py-3 pr-4 max-w-[200px]">
                <p className="truncate font-medium text-neutral-900 font-mono text-xs" title={link.path}>{link.path}</p>
                <div className="flex items-center gap-1.5 mt-0.5">
                  <span className="text-xs text-neutral-400 font-mono">{link.code}</span>
                  <span className={`text-[10px] px-1.5 py-0.5 rounded-full font-medium ${
                    link.selected_items && link.selected_items.length > 0
                      ? 'bg-blue-50 text-blue-600'
                      : 'bg-neutral-100 text-neutral-500'
                  }`}>
                    {link.selected_items && link.selected_items.length > 0
                      ? `已选 ${link.selected_items.length} 项`
                      : '全目录'}
                  </span>
                </div>
                {link.selected_items && link.selected_items.length > 0 && (
                  <p className="text-[10px] text-neutral-400 mt-0.5 truncate" title={link.selected_items.join(', ')}>
                    {link.selected_items.slice(0, 3).join(', ')}{link.selected_items.length > 3 ? ` ...` : ''}
                  </p>
                )}
              </td>
              <td className="py-3 pr-4">
                {link.has_password ? (
                  <span className="text-neutral-600"><i className="fa-solid fa-lock text-xs mr-1" />有</span>
                ) : (
                  <span className="text-neutral-400">-</span>
                )}
              </td>
              <td className="py-3 pr-4 text-neutral-500 tabular-nums">{formatDate(link.expires_at)}</td>
              <td className="py-3 pr-4">
                <button
                  onClick={() => handleToggle(link.id)}
                  disabled={toggling === link.id}
                  className={link.enabled ? 'badge-active' : 'badge-inactive'}
                >
                  {toggling === link.id ? <i className="fa-solid fa-spinner fa-spin" /> : link.enabled ? '启用' : '禁用'}
                </button>
              </td>
              <td className="py-3 pr-4 text-neutral-500 tabular-nums">{link.download_count}</td>
              <td className="py-3 pr-4 text-neutral-500 tabular-nums">
                {link.max_visit_count != null
                  ? `${link.visit_count} / ${link.max_visit_count}`
                  : link.visit_count > 0
                    ? link.visit_count
                    : '-'}
              </td>
              <td className="py-3">
                <button
                  onClick={() => copyToClipboard(`${BASE_URL}/s/${link.code}`)}
                  className="btn-ghost mr-1"
                  title="复制链接"
                >
                  <i className="fa-solid fa-copy mr-1" />复制
                </button>
                <button
                  onClick={() => onEdit(link)}
                  className="btn-ghost mr-1"
                  title="编辑"
                >
                  <i className="fa-solid fa-pen mr-1" />编辑
                </button>
                <button onClick={() => handleDelete(link.id)} className="btn-danger">
                  <i className="fa-solid fa-trash-can mr-1" />删除
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

// --- PLACEHOLDER_COLLECTION_TABLE ---

function CollectionTable({ links, onRefresh, onEdit }: { links: CollectionLink[]; onRefresh: () => void; onEdit: (link: CollectionLink) => void }) {
  const [toggling, setToggling] = useState<number | null>(null);
  const [selectedCollection, setSelectedCollection] = useState<CollectionLink | null>(null);

  const handleToggle = async (id: number) => {
    setToggling(id);
    try {
      await api.post(`/api/admin/collections/${id}/toggle`);
      onRefresh();
    } catch {
      // ignore
    } finally {
      setToggling(null);
    }
  };

  const handleDelete = async (id: number) => {
    if (!confirm('确定删除此收集链接？')) return;
    try {
      await api.delete(`/api/admin/collections/${id}`);
      onRefresh();
    } catch {
      // ignore
    }
  };

  if (links.length === 0) {
    return (
      <div className="text-center py-16">
        <i className="fa-regular fa-inbox text-3xl text-neutral-300 mb-3" />
        <p className="text-sm text-neutral-400">暂无收集链接</p>
      </div>
    );
  }

  return (
    <>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-border text-left">
              <th className="pb-3 pr-4 font-medium text-neutral-500 text-xs uppercase tracking-wider">目标目录</th>
              <th className="pb-3 pr-4 font-medium text-neutral-500 text-xs uppercase tracking-wider">截止时间</th>
              <th className="pb-3 pr-4 font-medium text-neutral-500 text-xs uppercase tracking-wider">状态</th>
              <th className="pb-3 pr-4 font-medium text-neutral-500 text-xs uppercase tracking-wider">提交数</th>
              <th className="pb-3 font-medium text-neutral-500 text-xs uppercase tracking-wider">操作</th>
            </tr>
          </thead>
          <tbody>
            {links.map((link) => (
              <tr
                key={link.id}
                className="border-b border-border/50 hover:bg-neutral-50 transition-colors cursor-pointer"
                onClick={() => setSelectedCollection(link)}
              >
                <td className="py-3 pr-4 max-w-[200px]">
                  <p className="truncate font-medium text-neutral-900 font-mono text-xs" title={link.target_path}>{link.target_path}</p>
                  <p className="text-xs text-neutral-400 mt-0.5 font-mono">{link.code}</p>
                </td>
                <td className="py-3 pr-4 text-neutral-500 tabular-nums">{formatDate(link.deadline)}</td>
                <td className="py-3 pr-4">
                  <button
                    onClick={(e) => { e.stopPropagation(); handleToggle(link.id); }}
                    disabled={toggling === link.id}
                    className={link.enabled ? 'badge-active' : 'badge-inactive'}
                  >
                    {toggling === link.id ? <i className="fa-solid fa-spinner fa-spin" /> : link.enabled ? '启用' : '禁用'}
                  </button>
                </td>
                <td className="py-3 pr-4 text-neutral-500 tabular-nums">{link.submission_count}</td>
                <td className="py-3">
                  <button
                    onClick={(e) => { e.stopPropagation(); copyToClipboard(`${BASE_URL}/c/${link.code}`); }}
                    className="btn-ghost mr-1"
                    title="复制链接"
                  >
                    <i className="fa-solid fa-copy mr-1" />复制
                  </button>
                  <button
                    onClick={(e) => { e.stopPropagation(); onEdit(link); }}
                    className="btn-ghost mr-1"
                    title="编辑"
                  >
                    <i className="fa-solid fa-pen mr-1" />编辑
                  </button>
                  <button
                    onClick={(e) => { e.stopPropagation(); handleDelete(link.id); }}
                    className="btn-danger"
                  >
                    <i className="fa-solid fa-trash-can mr-1" />删除
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {selectedCollection && (
        <SubmissionsDrawer
          collection={selectedCollection}
          onClose={() => setSelectedCollection(null)}
        />
      )}
    </>
  );
}

// --- PLACEHOLDER_DASHBOARD ---

type Tab = 'shares' | 'collections';

export default function AdminDashboard() {
  const navigate = useNavigate();
  const [authChecking, setAuthChecking] = useState(true);
  const [username, setUsername] = useState('');
  const [tab, setTab] = useState<Tab>('shares');
  const [shareLinks, setShareLinks] = useState<ShareLink[]>([]);
  const [collectionLinks, setCollectionLinks] = useState<CollectionLink[]>([]);
  const [showCreateShare, setShowCreateShare] = useState(false);
  const [showCreateCollection, setShowCreateCollection] = useState(false);
  const [editingShare, setEditingShare] = useState<ShareLink | null>(null);
  const [editingCollection, setEditingCollection] = useState<CollectionLink | null>(null);

  useEffect(() => {
    api.get<MeResponse>('/api/admin/me')
      .then((res) => {
        if (!res.logged_in) {
          navigate('/admin/login', { replace: true });
        } else {
          if (res.username) setUsername(res.username);
          setAuthChecking(false);
        }
      })
      .catch(() => {
        navigate('/admin/login', { replace: true });
      });
  }, [navigate]);

  const loadShares = useCallback(() => {
    api.get<ShareLink[]>('/api/admin/shares')
      .then((result) => setShareLinks(result || []))
      .catch(() => setShareLinks([]));
  }, []);

  const loadCollections = useCallback(() => {
    api.get<CollectionLink[]>('/api/admin/collections')
      .then((result) => setCollectionLinks(result || []))
      .catch(() => setCollectionLinks([]));
  }, []);

  useEffect(() => {
    if (!authChecking) {
      loadShares();
      loadCollections();
    }
  }, [authChecking, loadShares, loadCollections]);

  const handleLogout = async () => {
    try {
      await api.post('/api/admin/logout');
    } catch {
      // ignore
    }
    navigate('/admin/login', { replace: true });
  };

  if (authChecking) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <i className="fa-solid fa-spinner fa-spin text-xl text-neutral-400" />
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-surface">
      <header className="bg-white border-b border-border sticky top-0 z-30">
        <div className="max-w-6xl mx-auto px-4 h-14 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="w-7 h-7 rounded-md bg-neutral-900 flex items-center justify-center">
              <i className="fa-solid fa-terminal text-white text-xs" />
            </div>
            <h1 className="text-sm font-semibold text-neutral-900">OpenList</h1>
          </div>
          <div className="flex items-center gap-4">
            {username && (
              <span className="text-sm text-neutral-500">
                <i className="fa-regular fa-user mr-1.5" />{username}
              </span>
            )}
            <button onClick={handleLogout} className="btn-ghost text-xs h-8">
              <i className="fa-solid fa-arrow-right-from-bracket mr-1.5" />退出
            </button>
          </div>
        </div>
      </header>

      <div className="max-w-6xl mx-auto px-4 py-6 animate-fade-in">
        <div className="flex items-center gap-1 mb-6 border-b border-border">
          <button
            onClick={() => setTab('shares')}
            className={`px-4 py-2.5 text-sm font-medium border-b-2 transition-colors -mb-px ${
              tab === 'shares'
                ? 'border-neutral-900 text-neutral-900'
                : 'border-transparent text-neutral-500 hover:text-neutral-700'
            }`}
          >
            <i className="fa-solid fa-share-nodes mr-2" />分享链接
          </button>
          <button
            onClick={() => setTab('collections')}
            className={`px-4 py-2.5 text-sm font-medium border-b-2 transition-colors -mb-px ${
              tab === 'collections'
                ? 'border-neutral-900 text-neutral-900'
                : 'border-transparent text-neutral-500 hover:text-neutral-700'
            }`}
          >
            <i className="fa-solid fa-inbox mr-2" />收集链接
          </button>
        </div>

        <div className="card p-6">
          {tab === 'shares' ? (
            <>
              <div className="flex items-center justify-between mb-5">
                <h2 className="text-sm font-semibold text-neutral-900">分享链接</h2>
                <button onClick={() => setShowCreateShare(true)} className="btn-primary h-9 text-xs">
                  <i className="fa-solid fa-plus mr-1.5" />创建
                </button>
              </div>
              <ShareTable links={shareLinks} onRefresh={loadShares} onEdit={setEditingShare} />
            </>
          ) : (
            <>
              <div className="flex items-center justify-between mb-5">
                <h2 className="text-sm font-semibold text-neutral-900">收集链接</h2>
                <button onClick={() => setShowCreateCollection(true)} className="btn-primary h-9 text-xs">
                  <i className="fa-solid fa-plus mr-1.5" />创建
                </button>
              </div>
              <CollectionTable links={collectionLinks} onRefresh={loadCollections} onEdit={setEditingCollection} />
            </>
          )}
        </div>
      </div>

      {showCreateShare && (
        <CreateShareDialog
          onClose={() => setShowCreateShare(false)}
          onCreated={loadShares}
        />
      )}
      {editingShare && (
        <EditShareDialog
          share={editingShare}
          onClose={() => setEditingShare(null)}
          onSaved={loadShares}
        />
      )}
      {showCreateCollection && (
        <CreateCollectionDialog
          onClose={() => setShowCreateCollection(false)}
          onCreated={loadCollections}
        />
      )}
      {editingCollection && (
        <EditCollectionDialog
          collection={editingCollection}
          onClose={() => setEditingCollection(null)}
          onSaved={loadCollections}
        />
      )}
    </div>
  );
}
