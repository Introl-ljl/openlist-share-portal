import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import FileBreadcrumb from './FileBreadcrumb';

describe('FileBreadcrumb', () => {
  it('renders paths relative to the share root and navigates to ancestors', async () => {
    const onNavigate = vi.fn();
    const user = userEvent.setup();

    render(<FileBreadcrumb path="/share/root/folder/file" rootPath="/share/root" onNavigate={onNavigate} />);

    expect(screen.getByText('folder')).toBeInTheDocument();
    expect(screen.getByText('file')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /Root/ }));
    expect(onNavigate).toHaveBeenCalledWith('/share/root');

    await user.click(screen.getByRole('button', { name: 'folder' }));
    expect(onNavigate).toHaveBeenCalledWith('/share/root/folder');
  });
});
