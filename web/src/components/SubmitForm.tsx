import { useState, useRef, useCallback } from 'react';
import { ApiError } from '../api/client';

interface SubmitFormProps {
  collectCode: string;
  fields: CollectionFormField[];
  maxFileSize: number;
  allowFolder: boolean;
  onSuccess: (fileName: string) => void;
}

interface CollectionFormField {
  key: string;
  label: string;
  required: boolean;
}

interface SelectedUpload {
  file: File;
  relativePath: string;
}

const normalizeRelativePath = (path: string) => path.split('/').filter(Boolean).join('/');

const fileToUpload = (file: File): SelectedUpload => ({
  file,
  relativePath: normalizeRelativePath(file.webkitRelativePath || file.name),
});

const readFileEntry = (entry: FileSystemFileEntry): Promise<SelectedUpload> =>
  new Promise((resolve, reject) => {
    entry.file(
      (file) => resolve({
        file,
        relativePath: normalizeRelativePath(entry.fullPath || file.name),
      }),
      reject,
    );
  });

const readDirectoryEntries = (entry: FileSystemDirectoryEntry): Promise<FileSystemEntry[]> =>
  new Promise((resolve, reject) => {
    const reader = entry.createReader();
    const entries: FileSystemEntry[] = [];

    const readBatch = () => {
      reader.readEntries((batch) => {
        if (batch.length === 0) {
          resolve(entries);
          return;
        }

        entries.push(...batch);
        readBatch();
      }, reject);
    };

    readBatch();
  });

const traverseEntry = async (entry: FileSystemEntry): Promise<SelectedUpload[]> => {
  if (entry.isFile) {
    return [await readFileEntry(entry as FileSystemFileEntry)];
  }

  if (entry.isDirectory) {
    const children = await readDirectoryEntries(entry as FileSystemDirectoryEntry);
    const nested = await Promise.all(children.map(traverseEntry));
    return nested.flat();
  }

  return [];
};

const uploadsFromDrop = async (dataTransfer: DataTransfer): Promise<SelectedUpload[]> => {
  const entries = Array.from(dataTransfer.items)
    .map((item) => item.webkitGetAsEntry())
    .filter((entry): entry is FileSystemEntry => Boolean(entry));

  if (entries.length === 0) {
    return Array.from(dataTransfer.files).map(fileToUpload);
  }

  const uploads = await Promise.all(entries.map(traverseEntry));
  return uploads.flat();
};

export default function SubmitForm({ collectCode, fields, maxFileSize, allowFolder, onSuccess }: SubmitFormProps) {
  const [fieldValues, setFieldValues] = useState<Record<string, string>>({});
  const [files, setFiles] = useState<SelectedUpload[]>([]);
  const [dragOver, setDragOver] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [progress, setProgress] = useState(0);
  const [error, setError] = useState('');
  const fileInputRef = useRef<HTMLInputElement>(null);

  const effectiveMaxSize = maxFileSize > 0 ? maxFileSize : 500 * 1024 * 1024;
  const effectiveMaxSizeMB = (effectiveMaxSize / 1024 / 1024).toFixed(0);

  const handleFileSelect = useCallback((selectedFiles: FileList | File[]) => {
    setError('');
    if (allowFolder) {
      setFiles(Array.from(selectedFiles).map(fileToUpload));
    } else {
      setFiles(selectedFiles.length > 0 ? [fileToUpload(selectedFiles[0])] : []);
    }
  }, [allowFolder]);

  const handleDrop = useCallback(async (e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
    setError('');

    if (allowFolder) {
      try {
        const uploads = await uploadsFromDrop(e.dataTransfer);
        setFiles(uploads);
      } catch {
        setError('读取文件夹失败，请重新选择');
      }
      return;
    }

    if (e.dataTransfer.files[0]) {
      setFiles([fileToUpload(e.dataTransfer.files[0])]);
    }
  }, [allowFolder]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (files.length === 0 || fields.some(field => field.required && !fieldValues[field.key]?.trim())) return;

    setError('');
    setUploading(true);
    setProgress(0);

    const formData = new FormData();
    if (allowFolder) {
      files.forEach(({ file, relativePath }) => {
        formData.append('files', file, file.name);
        formData.append('paths', relativePath);
      });
    } else {
      formData.append('file', files[0].file);
    }
    fields.forEach((field) => {
      formData.append(`field_${field.key}`, fieldValues[field.key]?.trim() || '');
    });

    try {
      const xhr = new XMLHttpRequest();

      await new Promise<void>((resolve, reject) => {
        xhr.upload.addEventListener('progress', (event) => {
          if (event.lengthComputable) {
            setProgress(Math.round((event.loaded / event.total) * 100));
          }
        });

        xhr.addEventListener('load', () => {
          if (xhr.status >= 200 && xhr.status < 300) {
            resolve();
          } else {
            try {
              const json = JSON.parse(xhr.responseText);
              reject(new ApiError(json.message || `上传失败 (${xhr.status})`, xhr.status));
            } catch {
              reject(new ApiError(`上传失败 (${xhr.status})`, xhr.status));
            }
          }
        });

        xhr.addEventListener('error', () => reject(new ApiError('网络错误', 0)));
        xhr.addEventListener('abort', () => reject(new ApiError('上传已取消', 0)));

        xhr.open('POST', `/api/collect/${collectCode}/submit`);
        xhr.withCredentials = true;
        xhr.send(formData);
      });

      onSuccess(allowFolder ? `${files.length} 个文件` : files[0].file.name);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('上传失败，请重试');
      }
    } finally {
      setUploading(false);
    }
  };

  const canSubmit = fields.every(field => !field.required || fieldValues[field.key]?.trim()) && files.length > 0 && !uploading;

  return (
    <form onSubmit={handleSubmit} className="space-y-5">
      {fields.map((field) => (
        <div key={field.key}>
          <label htmlFor={`field_${field.key}`} className="block text-sm font-medium text-neutral-700 mb-1.5">
            {field.label}
            {!field.required && <span className="text-neutral-400 font-normal ml-1">(可选)</span>}
          </label>
          <input
            id={`field_${field.key}`}
            type="text"
            value={fieldValues[field.key] || ''}
            onChange={(e) => setFieldValues(prev => ({ ...prev, [field.key]: e.target.value }))}
            placeholder={`请输入${field.label}`}
            disabled={uploading}
          />
        </div>
      ))}

      <div>
        <label htmlFor="collection-upload" className="block text-sm font-medium text-neutral-700 mb-1.5">{allowFolder ? '文件夹' : '文件'}</label>
        <div
          onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
          onDragLeave={() => setDragOver(false)}
          onDrop={handleDrop}
          onClick={() => fileInputRef.current?.click()}
          className={`border-2 border-dashed rounded-lg p-8 text-center cursor-pointer transition-all duration-150 ${
            dragOver
              ? 'border-neutral-900 bg-neutral-50'
              : files.length > 0
                ? 'border-neutral-300 bg-neutral-50'
                : 'border-neutral-200 hover:border-neutral-400 bg-white'
          }`}
        >
          <input
            id="collection-upload"
            ref={fileInputRef}
            type="file"
            className="hidden"
            onChange={(e) => e.target.files && handleFileSelect(e.target.files)}
            disabled={uploading}
            {...(allowFolder ? { webkitdirectory: '', multiple: true, directory: '' } : {})}
          />

          {files.length > 0 ? (
            <div className="animate-fade-in">
              <i className={`fa-solid ${allowFolder ? 'fa-folder-open' : 'fa-file'} text-2xl text-neutral-600`} />
              {allowFolder ? (
                <>
                  <p className="mt-2 text-sm font-medium text-neutral-900">{files.length} 个文件</p>
                  <p className="text-xs text-neutral-500 mt-0.5">
                    共 {(files.reduce((sum, item) => sum + item.file.size, 0) / 1024 / 1024).toFixed(1)} MB
                  </p>
                </>
              ) : (
                <>
                  <p className="mt-2 text-sm font-medium text-neutral-900">{files[0].file.name}</p>
                  <p className="text-xs text-neutral-500 mt-0.5">
                    {(files[0].file.size / 1024 / 1024).toFixed(1)} MB
                  </p>
                </>
              )}
              <p className="text-xs text-neutral-500 mt-2 underline">点击更换{allowFolder ? '文件夹' : '文件'}</p>
            </div>
          ) : (
            <div>
              <i className="fa-solid fa-cloud-arrow-up text-2xl text-neutral-300" />
              <p className="mt-3 text-sm text-neutral-600">
                <span className="font-medium text-neutral-900 underline">点击选择</span> 或将{allowFolder ? '文件夹' : '文件'}拖拽到此处
              </p>
              <p className="text-xs text-neutral-400 mt-1">
                {allowFolder ? '选择文件夹上传所有文件' : '单个文件'}，最大 {effectiveMaxSizeMB}MB
              </p>
            </div>
          )}
        </div>
      </div>

      {uploading && (
        <div className="space-y-1.5">
          <div className="w-full bg-neutral-100 rounded-full h-1.5 overflow-hidden">
            <div
              className="bg-neutral-900 h-full rounded-full transition-all duration-300 ease-out"
              style={{ width: `${progress}%` }}
            />
          </div>
          <p className="text-xs text-neutral-500 text-center tabular-nums">上传中 {progress}%</p>
        </div>
      )}

      {error && (
        <div className="flex items-center gap-2 text-sm text-red-600 bg-red-50 border border-red-100 rounded-md px-3 py-2">
          <i className="fa-solid fa-circle-exclamation text-xs" />
          <span>{error}</span>
        </div>
      )}

      <button
        type="submit"
        disabled={!canSubmit}
        className="btn-primary w-full"
      >
        {uploading ? (
          <><i className="fa-solid fa-spinner fa-spin mr-2" />上传中</>
        ) : (
          <><i className="fa-solid fa-arrow-up-from-bracket mr-2" />提交</>
        )}
      </button>
    </form>
  );
}
