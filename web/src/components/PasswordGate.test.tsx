import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import PasswordGate from './PasswordGate';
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
      post: vi.fn(),
    },
  };
});

describe('PasswordGate', () => {
  beforeEach(() => {
    vi.mocked(api.post).mockReset();
  });

  it('verifies a password and returns the temporary token', async () => {
    vi.mocked(api.post).mockResolvedValue({ token: 'temp-token' });
    const onVerified = vi.fn();
    const user = userEvent.setup();

    render(<PasswordGate shareCode="abc123" onVerified={onVerified} />);

    const submit = screen.getByRole('button', { name: '确认' });
    expect(submit).toBeDisabled();

    await user.type(screen.getByLabelText('密码'), 'secret');
    await user.click(submit);

    await waitFor(() => expect(onVerified).toHaveBeenCalledWith('temp-token'));
    expect(api.post).toHaveBeenCalledWith('/api/share/abc123/verify', {
      password: 'secret',
    });
  });

  it('shows API errors without calling onVerified', async () => {
    vi.mocked(api.post).mockRejectedValue(new ApiError('incorrect password', 401));
    const onVerified = vi.fn();
    const user = userEvent.setup();

    render(<PasswordGate shareCode="abc123" onVerified={onVerified} />);

    await user.type(screen.getByLabelText('密码'), 'bad');
    await user.click(screen.getByRole('button', { name: '确认' }));

    expect(await screen.findByText('incorrect password')).toBeInTheDocument();
    expect(onVerified).not.toHaveBeenCalled();
  });
});
