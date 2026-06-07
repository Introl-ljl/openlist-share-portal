import { api } from './client';

describe('api client', () => {
  const fetchMock = vi.fn();

  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('unwraps JSON response data and includes credentials', async () => {
    fetchMock.mockResolvedValue(new Response(JSON.stringify({
      code: 200,
      message: 'success',
      data: { ok: true },
    }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    }));

    await expect(api.get<{ ok: boolean }>('/api/me')).resolves.toEqual({ ok: true });
    expect(fetchMock).toHaveBeenCalledWith('/api/me', expect.objectContaining({
      credentials: 'include',
      headers: expect.objectContaining({
        Accept: 'application/json',
        'Content-Type': 'application/json',
      }),
    }));
  });

  it('serializes JSON request bodies', async () => {
    fetchMock.mockResolvedValue(new Response(JSON.stringify({ code: 200, data: { id: 1 } }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    }));

    await api.post('/api/items', { name: 'docs' });

    expect(fetchMock).toHaveBeenCalledWith('/api/items', expect.objectContaining({
      method: 'POST',
      body: JSON.stringify({ name: 'docs' }),
    }));
  });

  it('does not force JSON content type for FormData', async () => {
    fetchMock.mockResolvedValue(new Response(JSON.stringify({ code: 200, data: { ok: true } }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    }));
    const formData = new FormData();
    formData.append('file', new File(['x'], 'a.txt'));

    await api.post('/api/upload', formData);

    const options = fetchMock.mock.calls[0][1] as RequestInit;
    expect(options.body).toBe(formData);
    expect(options.headers).not.toHaveProperty('Content-Type');
  });

  it('throws ApiError with server message for non-OK JSON responses', async () => {
    fetchMock.mockResolvedValue(new Response(JSON.stringify({ code: 403, message: 'denied' }), {
      status: 403,
      headers: { 'Content-Type': 'application/json' },
    }));

    await expect(api.get('/api/private')).rejects.toMatchObject({
      name: 'ApiError',
      message: 'denied',
      status: 403,
    });
  });

  it('maps rate limit responses to a user-facing error', async () => {
    fetchMock.mockResolvedValue(new Response('', { status: 429 }));

    await expect(api.get('/api/admin/login')).rejects.toMatchObject({
      message: '请稍后再试',
      status: 429,
    });
  });
});
