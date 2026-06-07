import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import FileList from './FileList';

const files = [
  { name: 'docs', is_dir: true, size: 0, modified: '2026-06-01T10:00:00Z' },
  { name: 'report.pdf', is_dir: false, size: 2048, modified: '2026-06-01T11:00:00Z' },
];

describe('FileList', () => {
  it('renders empty state', () => {
    render(<FileList files={[]} currentPath="/" selectedItems={new Set()} onNavigate={vi.fn()} onDownload={vi.fn()} onSelectionChange={vi.fn()} />);

    expect(screen.getByText('此目录为空')).toBeInTheDocument();
  });

  it('selects files, navigates directories, and downloads files', async () => {
    const onSelectionChange = vi.fn();
    const onNavigate = vi.fn();
    const onDownload = vi.fn();
    const user = userEvent.setup();

    render(
      <FileList
        files={files}
        currentPath="/root"
        selectedItems={new Set()}
        onNavigate={onNavigate}
        onDownload={onDownload}
        onSelectionChange={onSelectionChange}
      />,
    );

    await user.click(screen.getByTitle('进入目录'));
    expect(onNavigate).toHaveBeenCalledWith('/root/docs');

    await user.click(screen.getByTitle('下载'));
    expect(onDownload).toHaveBeenCalledWith('/root/report.pdf');

    await user.click(screen.getAllByRole('checkbox')[1]);
    expect(Array.from(onSelectionChange.mock.calls[0][0])).toEqual(['docs']);
  });
});
