const BASE_URL = '';

interface ApiResponse<T> {
  code?: number;
  message?: string;
  data?: T;
}

class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public data?: unknown,
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

async function request<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const url = `${BASE_URL}${path}`;
  const res = await fetch(url, {
    credentials: 'include',
    headers: {
      'Accept': 'application/json',
      ...(options.body instanceof FormData
        ? {}
        : { 'Content-Type': 'application/json' }),
      ...((options.headers as Record<string, string>) ?? {}),
    },
    ...options,
  });

  if (res.status === 429) {
    throw new ApiError('请稍后再试', 429);
  }

  const contentType = res.headers.get('content-type');
  if (contentType?.includes('application/json')) {
    const json: ApiResponse<T> = await res.json();
    if (!res.ok) {
      throw new ApiError(
        json.message || `请求失败 (${res.status})`,
        res.status,
        json,
      );
    }
    return json.data as T;
  }

  if (!res.ok) {
    throw new ApiError(`请求失败 (${res.status})`, res.status);
  }

  return res.json() as Promise<T>;
}

export const api = {
  get: <T>(path: string) => request<T>(path),
  post: <T>(path: string, body?: unknown) =>
    request<T>(path, {
      method: 'POST',
      body: body instanceof FormData ? body : JSON.stringify(body),
    }),
  put: <T>(path: string, body?: unknown) =>
    request<T>(path, {
      method: 'PUT',
      body: body ? JSON.stringify(body) : undefined,
    }),
  delete: <T>(path: string) =>
    request<T>(path, { method: 'DELETE' }),
};

export { ApiError };
