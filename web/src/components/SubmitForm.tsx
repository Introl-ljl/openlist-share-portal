import { useState, useRef, useCallback } from 'react';
import { ApiError } from '../api/client';

interface SubmitFormProps {
  collectCode: string;
  fields: CollectionFormField[];
  onSuccess: (fileName: string) => void;
}

interface CollectionFormField {
  key: string;
  label: string;
  required: boolean;
}

export default function SubmitForm({ collectCode, fields, onSuccess }: SubmitFormProps) {
  const [fieldValues, setFieldValues] = useState<Record<string, string>>({});
  const [file, setFile] = useState<File | null>(null);
  const [dragOver, setDragOver] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [progress, setProgress] = useState(0);
  const [error, setError] = useState('');
  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleFileSelect = useCallback((selectedFile: File | null) => {
    setError('');
    if (selectedFile) {
      setFile(selectedFile);
    }
  }, []);

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
    const droppedFile = e.dataTransfer.files[0];
    if (droppedFile) {
      handleFileSelect(droppedFile);
    }
  }, [handleFileSelect]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!file || fields.some(field => field.required && !fieldValues[field.key]?.trim())) return;

    setError('');
    setUploading(true);
    setProgress(0);

    const formData = new FormData();
    formData.append('file', file);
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

      onSuccess(file.name);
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

  const canSubmit = fields.every(field => !field.required || fieldValues[field.key]?.trim()) && file && !uploading;

  return (
    <form onSubmit={handleSubmit} className="space-y-5">
      {fields.map((field) => (
        <div key={field.key}>
          <label className="block text-sm font-medium text-neutral-700 mb-1.5">
            {field.label}
            {!field.required && <span className="text-neutral-400 font-normal ml-1">(可选)</span>}
          </label>
          <input
            type="text"
            value={fieldValues[field.key] || ''}
            onChange={(e) => setFieldValues(prev => ({ ...prev, [field.key]: e.target.value }))}
            placeholder={`请输入${field.label}`}
            disabled={uploading}
          />
        </div>
      ))}

      <div>
        <label className="block text-sm font-medium text-neutral-700 mb-1.5">文件</label>
        <div
          onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
          onDragLeave={() => setDragOver(false)}
          onDrop={handleDrop}
          onClick={() => fileInputRef.current?.click()}
          className={`border-2 border-dashed rounded-lg p-8 text-center cursor-pointer transition-all duration-150 ${
            dragOver
              ? 'border-neutral-900 bg-neutral-50'
              : file
                ? 'border-neutral-300 bg-neutral-50'
                : 'border-neutral-200 hover:border-neutral-400 bg-white'
          }`}
        >
          <input
            ref={fileInputRef}
            type="file"
            className="hidden"
            onChange={(e) => handleFileSelect(e.target.files?.[0] ?? null)}
            disabled={uploading}
          />

          {file ? (
            <div className="animate-fade-in">
              <i className="fa-solid fa-file text-2xl text-neutral-600" />
              <p className="mt-2 text-sm font-medium text-neutral-900">{file.name}</p>
              <p className="text-xs text-neutral-500 mt-0.5">
                {(file.size / 1024 / 1024).toFixed(1)} MB
              </p>
              <p className="text-xs text-neutral-500 mt-2 underline">点击更换文件</p>
            </div>
          ) : (
            <div>
              <i className="fa-solid fa-cloud-arrow-up text-2xl text-neutral-300" />
              <p className="mt-3 text-sm text-neutral-600">
                <span className="font-medium text-neutral-900 underline">点击选择</span> 或将文件拖拽到此处
              </p>
              <p className="text-xs text-neutral-400 mt-1">单个文件，最大 500MB</p>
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
