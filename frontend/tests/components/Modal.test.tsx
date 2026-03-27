import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Modal } from '@/presentation/components/ui/Modal';

describe('Modal', () => {
  it('renders content when open', () => {
    render(
      <Modal isOpen onClose={() => {}} title="Test Modal">
        <p>Modal Content</p>
      </Modal>,
    );
    expect(screen.getByText('Test Modal')).toBeInTheDocument();
    expect(screen.getByText('Modal Content')).toBeInTheDocument();
  });

  it('does not render when closed', () => {
    render(
      <Modal isOpen={false} onClose={() => {}} title="Hidden">
        <p>Hidden Content</p>
      </Modal>,
    );
    expect(screen.queryByText('Hidden Content')).not.toBeInTheDocument();
  });

  it('calls onClose when close button is clicked', async () => {
    const user = userEvent.setup();
    let closed = false;
    render(
      <Modal isOpen onClose={() => { closed = true; }} title="Closeable">
        <p>Content</p>
      </Modal>,
    );
    const closeBtn = screen.getByRole('button');
    await user.click(closeBtn);
    expect(closed).toBe(true);
  });

  it('calls onClose on Escape key', async () => {
    const user = userEvent.setup();
    let closed = false;
    render(
      <Modal isOpen onClose={() => { closed = true; }} title="Escape">
        <p>Content</p>
      </Modal>,
    );
    await user.keyboard('{Escape}');
    expect(closed).toBe(true);
  });

  it('renders footer when provided', () => {
    render(
      <Modal
        isOpen
        onClose={() => {}}
        title="With Footer"
        footer={<button>Save</button>}
      >
        <p>Content</p>
      </Modal>,
    );
    expect(screen.getByRole('button', { name: 'Save' })).toBeInTheDocument();
  });
});
