import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import SubmitForm from './SubmitForm';

class MockXMLHttpRequest {
  static instances: MockXMLHttpRequest[] = [];

  uploadListeners: Record<string, EventListener> = {};
  listeners: Record<string, EventListener> = {};
  upload = {
    addEventListener: vi.fn((event: string, listener: EventListener) => {
      this.uploadListeners[event] = listener;
    }),
  };
  status = 200;
  responseText = '{"code":200}';
  withCredentials = false;
  method = '';
  url = '';
  body: XMLHttpRequestBodyInit | null = null;

  open = vi.fn((method: string, url: string) => {
    this.method = method;
    this.url = url;
  });

  send = vi.fn((body?: XMLHttpRequestBodyInit | null) => {
    this.body = body ?? null;
    MockXMLHttpRequest.instances.push(this);
    queueMicrotask(() => {
      this.listeners.load?.(new Event('load'));
    });
  });

  addEventListener = vi.fn((event: string, listener: EventListener) => {
    this.listeners[event] = listener;
  });
}

describe('SubmitForm', () => {
  beforeEach(() => {
    MockXMLHttpRequest.instances = [];
    vi.stubGlobal('XMLHttpRequest', MockXMLHttpRequest);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('requires configured fields and uploads a selected file', async () => {
    const onSuccess = vi.fn();
    const user = userEvent.setup();

    const { container } = render(
      <SubmitForm
        collectCode="collect123"
        fields={[{ key: 'name', label: '姓名', required: true }]}
        maxFileSize={1024}
        allowFolder={false}
        onSuccess={onSuccess}
      />,
    );

    expect(screen.getByRole('button', { name: /提交/ })).toBeDisabled();

    await user.type(screen.getByLabelText('姓名'), 'Alice');
    const fileInput = container.querySelector('input[type="file"]') as HTMLInputElement;
    fireEvent.change(fileInput, {
      target: {
        files: [new File(['hello'], 'report.txt', { type: 'text/plain' })],
      },
    });

    await user.click(screen.getByRole('button', { name: /提交/ }));

    await waitFor(() => expect(onSuccess).toHaveBeenCalledWith('report.txt'));
    const xhr = MockXMLHttpRequest.instances[0];
    expect(xhr.method).toBe('POST');
    expect(xhr.url).toBe('/api/collect/collect123/submit');
    expect(xhr.withCredentials).toBe(true);
    expect(xhr.body).toBeInstanceOf(FormData);
    expect((xhr.body as FormData).get('field_name')).toBe('Alice');
  });

  it('shows server upload errors', async () => {
    class FailingXMLHttpRequest extends MockXMLHttpRequest {
      status = 400;
      responseText = '{"message":"file too large"}';
    }
    vi.stubGlobal('XMLHttpRequest', FailingXMLHttpRequest);
    const user = userEvent.setup();

    const { container } = render(
      <SubmitForm
        collectCode="collect123"
        fields={[]}
        maxFileSize={1024}
        allowFolder={false}
        onSuccess={vi.fn()}
      />,
    );

    const fileInput = container.querySelector('input[type="file"]') as HTMLInputElement;
    fireEvent.change(fileInput, {
      target: {
        files: [new File(['hello'], 'report.txt', { type: 'text/plain' })],
      },
    });
    await user.click(screen.getByRole('button', { name: /提交/ }));

    expect(await screen.findByText('file too large')).toBeInTheDocument();
  });

  it('uploads folders with relative paths', async () => {
    const onSuccess = vi.fn();
    const user = userEvent.setup();

    const { container } = render(
      <SubmitForm
        collectCode="collect123"
        fields={[]}
        maxFileSize={10 * 1024 * 1024}
        allowFolder={true}
        onSuccess={onSuccess}
      />,
    );

    const first = new File(['a'], 'a.txt');
    Object.defineProperty(first, 'webkitRelativePath', { value: 'folder/a.txt' });
    const second = new File(['b'], 'b.txt');
    Object.defineProperty(second, 'webkitRelativePath', { value: 'folder/nested/b.txt' });

    const fileInput = container.querySelector('input[type="file"]') as HTMLInputElement;
    fireEvent.change(fileInput, {
      target: {
        files: [first, second],
      },
    });

    await user.click(screen.getByRole('button', { name: /提交/ }));

    await waitFor(() => expect(onSuccess).toHaveBeenCalledWith('2 个文件'));
    const formData = MockXMLHttpRequest.instances[0].body as FormData;
    expect(formData.getAll('paths')).toEqual(['folder/a.txt', 'folder/nested/b.txt']);
    expect(formData.getAll('files')).toHaveLength(2);
  });
});
