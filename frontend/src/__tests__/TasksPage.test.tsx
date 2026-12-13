import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import * as aiApi from '../api/ai';
import * as tasksApi from '../api/tasks';
import * as usersApi from '../api/users';
import { TasksPage } from '../pages/TasksPage';
import { DashboardStats, Task, TaskListResult, User } from '../types/task';

vi.mock('../api/tasks');
vi.mock('../api/ai');
vi.mock('../api/users');

const sampleUsers: User[] = [
  {
    id: '22222222-2222-2222-2222-222222222201',
    name: 'John',
    email: 'john@sourcetrace.com',
    role: 'Engineer',
    created_at: '2026-12-01T10:00:00Z',
    updated_at: '2026-12-01T10:00:00Z',
  },
  {
    id: '22222222-2222-2222-2222-222222222202',
    name: 'Priya',
    email: 'priya@sourcetrace.com',
    role: 'Security Lead',
    created_at: '2026-12-01T10:00:00Z',
    updated_at: '2026-12-01T10:00:00Z',
  },
  {
    id: '22222222-2222-2222-2222-222222222203',
    name: 'Alex',
    email: 'alex@sourcetrace.com',
    role: 'Frontend Engineer',
    created_at: '2026-12-01T10:00:00Z',
    updated_at: '2026-12-01T10:00:00Z',
  },
];

const mockStats: DashboardStats = {
  total_tasks: 2,
  open_tasks: 1,
  in_progress_tasks: 1,
  completed_tasks: 0,
  overdue_tasks: 1,
  by_priority: {
    Low: 0,
    Medium: 1,
    High: 1,
    Critical: 0,
  },
};

const sampleTasks: Task[] = [
  {
    id: '11111111-1111-1111-1111-111111111101',
    title: 'Improve API response time',
    description: 'Dashboard takes more than 10 seconds to load.',
    assigned_to: 'John',
    priority: 'High',
    status: 'In Progress',
    due_date: '2026-12-10',
    created_at: '2026-12-08T10:00:00Z',
    updated_at: '2026-12-09T10:00:00Z',
  },
  {
    id: '11111111-1111-1111-1111-111111111102',
    title: 'Add CSV export',
    description: 'Export task reports as CSV.',
    assigned_to: 'Priya',
    priority: 'Medium',
    status: 'Open',
    due_date: '2026-12-20',
    created_at: '2026-12-10T10:00:00Z',
    updated_at: '2026-12-10T10:00:00Z',
  },
];

const mockListResult: TaskListResult = {
  items: sampleTasks,
  page: 1,
  page_size: 10,
  total_items: 2,
  total_pages: 1,
};

describe('TasksPage workflows', () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(tasksApi.fetchDashboard).mockResolvedValue(mockStats);
    vi.mocked(tasksApi.fetchTasks).mockResolvedValue(mockListResult);
    vi.mocked(usersApi.fetchUsers).mockResolvedValue(sampleUsers);
  });

  it('validates mandatory fields and creates a task on submit', async () => {
    const user = userEvent.setup();
    vi.mocked(tasksApi.createTask).mockResolvedValue({
      ...sampleTasks[1],
      id: '11111111-1111-1111-1111-111111111199',
      title: 'Verify database backups',
    });

    render(<TasksPage />);
    await waitFor(() => expect(screen.getByText('Improve API response time')).toBeInTheDocument());

    await user.click(screen.getByRole('button', { name: /New Task/i }));
    const dialog = screen.getByRole('dialog');
    await user.click(within(dialog).getByRole('button', { name: /Create Task/i }));

    expect(within(dialog).getByText('Title is required')).toBeInTheDocument();
    expect(tasksApi.createTask).not.toHaveBeenCalled();

    await user.type(within(dialog).getByLabelText(/Title/i), 'Verify database backups');
    await user.click(within(dialog).getByRole('button', { name: /Open calendar/i }));
    const calendarPopover = screen.getByRole('dialog', { name: /Choose date/i });
    await user.click(within(calendarPopover).getByRole('button', { name: /^Today$/i }));
    expect((within(dialog).getByLabelText(/Due Date/i) as HTMLInputElement).value).toMatch(
      /^\d{4}-\d{2}-\d{2}$/,
    );
    await user.click(within(dialog).getByRole('button', { name: /Assigned To/i }));
    await user.type(within(dialog).getByLabelText(/Search user/i), 'Alex');
    await user.click(within(dialog).getByRole('option', { name: /Alex/i }));
    await user.click(within(dialog).getByRole('button', { name: /Create Task/i }));

    await waitFor(() =>
      expect(tasksApi.createTask).toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'Verify database backups',
          assigned_user_id: '22222222-2222-2222-2222-222222222203',
          assigned_to: 'Alex',
          priority: 'Medium',
          status: 'Open',
        }),
      ),
    );
  });

  it('filters task listing by priority and supports AI natural language search', async () => {
    const user = userEvent.setup();
    vi.mocked(aiApi.searchTasksWithAI).mockResolvedValue({
      query: 'Which tasks are overdue?',
      interpreted_filters: { overdue: true, sort_by: 'due_date', sort_order: 'asc' },
      explanation: 'Showing overdue tasks ordered by due date.',
      items: [sampleTasks[0]],
      total_items: 1,
      provider: 'gemini:gemini-2.5-flash',
      fallback: false,
    });

    render(<TasksPage />);
    await waitFor(() => expect(screen.getByText('Add CSV export')).toBeInTheDocument());

    await user.selectOptions(screen.getByLabelText('Filter by priority'), 'High');
    await waitFor(() =>
      expect(tasksApi.fetchTasks).toHaveBeenCalledWith(
        expect.objectContaining({ priority: 'High', page: 1 }),
      ),
    );

    await user.type(screen.getByLabelText('Ask AI to search tasks'), 'Which tasks are overdue?');
    await user.click(screen.getByRole('button', { name: /Ask AI/i }));

    await waitFor(() => expect(screen.getByTestId('ai-search-banner')).toBeInTheDocument());
    expect(screen.getByText(/Showing overdue tasks ordered by due date/i)).toBeInTheDocument();
    expect(screen.queryByText('Add CSV export')).not.toBeInTheDocument();
  });

  it('shows a clear read-only message when AI search rejects an action command', async () => {
    const user = userEvent.setup();
    vi.mocked(aiApi.searchTasksWithAI).mockRejectedValue(
      new Error(
        'AI Search is read-only and can only find or filter tasks. Use + New Task or the task table controls to create, edit, or delete tasks.',
      ),
    );

    render(<TasksPage />);
    await waitFor(() => expect(screen.getByText('Improve API response time')).toBeInTheDocument());

    await user.type(
      screen.getByLabelText('Ask AI to search tasks'),
      'change the mano task to in progress',
    );
    await user.click(screen.getByRole('button', { name: /Ask AI/i }));

    await waitFor(() =>
      expect(
        screen.getByText(/AI Search is read-only and can only find or filter tasks/i),
      ).toBeInTheDocument(),
    );
  });

  it('reviews and accepts AI suggestions without auto-saving until user submits', async () => {
    const user = userEvent.setup();
    vi.mocked(aiApi.suggestTask).mockResolvedValue({
      category: 'Performance',
      priority: 'High',
      complexity: 'Medium',
      suggested_effort: '2-3 days',
      suggested_due_days: 3,
      suggested_due_date: '2026-12-25',
      reason: 'Dashboard latency directly impacts customer experience.',
      provider: 'gemini:gemini-2.5-flash',
      fallback: false,
    });
    vi.mocked(tasksApi.createTask).mockResolvedValue(sampleTasks[0]);

    render(<TasksPage />);
    await waitFor(() => expect(screen.getByText('Improve API response time')).toBeInTheDocument());

    await user.click(screen.getByRole('button', { name: /New Task/i }));
    const dialog = screen.getByRole('dialog');
    await user.type(within(dialog).getByLabelText(/Title/i), 'Improve API response time');
    await user.type(within(dialog).getByLabelText(/Description/i), 'Dashboard takes >10 seconds');

    await user.click(within(dialog).getByRole('button', { name: /Get AI Suggestions/i }));

    await waitFor(() => expect(within(dialog).getByTestId('ai-suggestion-card')).toBeInTheDocument());
    expect(within(dialog).getByText('Performance')).toBeInTheDocument();
    // Crucial requirement: AI must NOT auto-save before user confirmation & submit.
    expect(tasksApi.createTask).not.toHaveBeenCalled();

    await user.click(within(dialog).getByRole('button', { name: /Accept Suggestions/i }));
    expect(tasksApi.createTask).not.toHaveBeenCalled();
    expect((within(dialog).getByLabelText(/Priority/i) as HTMLSelectElement).value).toBe('High');
    expect((within(dialog).getByLabelText(/Due Date/i) as HTMLInputElement).value).toBe('2026-12-25');

    await user.click(within(dialog).getByRole('button', { name: /Create Task/i }));
    await waitFor(() =>
      expect(tasksApi.createTask).toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'Improve API response time',
          priority: 'High',
          due_date: '2026-12-25',
        }),
      ),
    );
  });

  it('rejects AI suggestions without changing user form inputs and opens task summary', async () => {
    const user = userEvent.setup();
    vi.mocked(aiApi.suggestTask).mockResolvedValue({
      category: 'Security',
      priority: 'Critical',
      complexity: 'High',
      suggested_effort: '1 day',
      suggested_due_days: 1,
      suggested_due_date: '2026-12-25',
      reason: 'Security issue.',
      provider: 'gemini:gemini-2.5-flash',
      fallback: false,
    });
    vi.mocked(aiApi.summarizeTask).mockResolvedValue({
      task_id: sampleTasks[0].id,
      what_needs_to_be_done: 'Optimize analytics query latency.',
      why_it_is_required: 'Users wait >10 seconds for dashboard loads.',
      important_activities: ['Profile slow SQL', 'Add missing index'],
      expected_outcome: 'Dashboard loads under 1 second.',
      provider: 'gemini:gemini-2.5-flash',
      fallback: false,
    });

    render(<TasksPage />);
    await waitFor(() => expect(screen.getByText('Improve API response time')).toBeInTheDocument());

    await user.click(screen.getByRole('button', { name: /New Task/i }));
    const dialog = screen.getByRole('dialog');
    await user.type(within(dialog).getByLabelText(/Title/i), 'Minor copy change');
    await user.click(within(dialog).getByRole('button', { name: /Get AI Suggestions/i }));
    await waitFor(() => expect(within(dialog).getByTestId('ai-suggestion-card')).toBeInTheDocument());

    await user.click(within(dialog).getByRole('button', { name: /Reject/i }));
    expect(within(dialog).queryByTestId('ai-suggestion-card')).not.toBeInTheDocument();
    expect((within(dialog).getByLabelText(/Priority/i) as HTMLSelectElement).value).toBe('Medium');

    await user.click(within(dialog).getByRole('button', { name: /Cancel/i }));

    await user.click(screen.getByRole('button', { name: /View and summarize Improve API response time/i }));
    const drawer = screen.getByRole('dialog');
    await user.click(within(drawer).getByRole('button', { name: /Generate AI Summary/i }));

    await waitFor(() => expect(within(drawer).getByTestId('ai-summary-card')).toBeInTheDocument());
    expect(within(drawer).getByText('Optimize analytics query latency.')).toBeInTheDocument();
  });
});
