import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import PathPicker from './PathPicker';
import { api, ApiError } from '../api/client';

vi.mock('../api/client', () => {
  class MockApiError extends Error {
    constructor(message: string, public status: number) {
      super(message);
      this.name = 'ApiError';
    }
  }
  return {
    ApiError: MockApiError,
    api: {
      get: vi.fn(),
    },
  };
});

describe('PathPicker', () => {
  beforeEach(() => {
    vi.mocked(api.get).mockReset();
  });

  it('loads items, selects multiple entries, and confirms sorted names', async () => {
    vi.mocked(api.get).mockResolvedValue({
      content: [
        { name: 'z.txt', size: 10, is_dir: false, modified: '' },
        { name: 'docs', size: 0, is_dir: true, modified: '' },
      ],
    });
    const onSelect = vi.fn();
    const user = userEvent.setup();

    render(<PathPicker onSelect={onSelect} selectedPath="/root" />);

    expect(await screen.findByText('docs')).toBeInTheDocument();
    expect(screen.getByText('z.txt')).toBeInTheDocument();

    await user.click(screen.getByText('docs'));
    await user.click(screen.getByText('z.txt'));
    await user.click(screen.getByRole('button', { name: /选择 2 项/ }));

    expect(onSelect).toHaveBeenCalledWith('/root', ['docs', 'z.txt']);
  });

  it('navigates into directories and reports loading errors', async () => {
    vi.mocked(api.get)
      .mockResolvedValueOnce({ content: [{ name: 'docs', size: 0, is_dir: true, modified: '' }] })
      .mockRejectedValueOnce(new ApiError('failed to list files', 502));
    const user = userEvent.setup();

    render(<PathPicker onSelect={vi.fn()} selectedPath="/" />);

    await user.click(await screen.findByTitle('进入子目录'));

    await waitFor(() => {
      expect(api.get).toHaveBeenLastCalledWith('/api/admin/files?path=%2Fdocs');
    });
    expect(await screen.findByText('failed to list files')).toBeInTheDocument();
  });
});
