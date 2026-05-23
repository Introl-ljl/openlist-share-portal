import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { api, ApiError } from '../api/client';
import SubmitForm from '../components/SubmitForm';

interface CollectInfo {
  target_path: string;
  deadline: string;
  form_fields: CollectionFormField[];
  max_file_size: number;
  allow_folder: boolean;
  deadline_passed: boolean;
  open: boolean;
  enabled: boolean;
}

interface CollectionFormField {
  key: string;
  label: string;
  required: boolean;
}

type PageState =
  | { type: 'loading' }
  | { type: 'error'; message: string }
  | { type: 'expired'; name: string; deadline: string }
  | { type: 'form'; name: string; deadline: string; fields: CollectionFormField[]; maxFileSize: number; allowFolder: boolean }
  | { type: 'success'; fileName: string; name: string };

export default function CollectView() {
  const { code } = useParams<{ code: string }>();
  const [pageState, setPageState] = useState<PageState>({ type: 'loading' });

  useEffect(() => {
    if (!code) return;

    api.get<CollectInfo>(`/api/collect/${code}`)
      .then((info) => {
        if (info.deadline_passed) {
          setPageState({ type: 'expired', name: info.target_path, deadline: info.deadline });
        } else {
          setPageState({
            type: 'form',
            name: info.target_path,
            deadline: info.deadline,
            fields: info.form_fields || [],
            maxFileSize: info.max_file_size || 0,
            allowFolder: info.allow_folder || false,
          });
        }
      })
      .catch((err) => {
        const msg = err instanceof ApiError ? err.message : '加载失败';
        setPageState({ type: 'error', message: msg });
      });
  }, [code]);

  const handleSuccess = (fileName: string) => {
    setPageState(prev => {
      if (prev.type === 'form') {
        return { type: 'success', fileName, name: prev.name };
      }
      return prev;
    });
  };

  const formatDeadline = (d: string): string => {
    try {
      const date = new Date(d);
      const year = date.getFullYear();
      const month = String(date.getMonth() + 1).padStart(2, '0');
      const day = String(date.getDate()).padStart(2, '0');
      const hour = String(date.getHours()).padStart(2, '0');
      const min = String(date.getMinutes()).padStart(2, '0');
      return `${year}年${month}月${day}日 ${hour}:${min}`;
    } catch {
      return d;
    }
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
      <div className="min-h-screen flex items-center justify-center bg-white px-4">
        <div className="w-full max-w-md text-center animate-fade-in">
          <div className="w-14 h-14 mx-auto rounded-full bg-neutral-100 flex items-center justify-center mb-4">
            <i className="fa-solid fa-clock text-lg text-neutral-600" />
          </div>
          <h2 className="text-lg font-semibold text-neutral-900">{pageState.name || '文件收集'}</h2>
          <p className="mt-2 text-sm text-neutral-500">
            提交已于 <span className="font-medium text-neutral-700">{formatDeadline(pageState.deadline)}</span> 截止
          </p>
          <div className="mt-6 badge-inactive text-sm px-4 py-2">已截止</div>
        </div>
      </div>
    );
  }

  if (pageState.type === 'success') {
    return (
      <div className="min-h-screen flex items-center justify-center bg-white px-4">
        <div className="w-full max-w-md text-center animate-fade-in">
          <div className="w-14 h-14 mx-auto rounded-full bg-neutral-900 flex items-center justify-center mb-4">
            <i className="fa-solid fa-check text-white text-lg" />
          </div>
          <h2 className="text-lg font-semibold text-neutral-900">提交成功</h2>
          <p className="mt-1.5 text-sm text-neutral-500">
            文件 <span className="font-medium text-neutral-700">{pageState.fileName}</span> 已成功上传
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-white py-8 px-4">
      <div className="max-w-lg mx-auto animate-fade-in">
        <div className="text-center mb-8">
          <h1 className="text-lg font-semibold text-neutral-900">{pageState.name || '文件收集'}</h1>
          <p className="mt-1.5 text-sm text-neutral-500">
            <i className="fa-regular fa-clock mr-1.5" />
            截止时间: {formatDeadline(pageState.deadline)}
          </p>
        </div>

        <div className="card p-6">
          <SubmitForm collectCode={code!} fields={pageState.fields} maxFileSize={pageState.maxFileSize} allowFolder={pageState.allowFolder} onSuccess={handleSuccess} />
        </div>
      </div>
    </div>
  );
}
