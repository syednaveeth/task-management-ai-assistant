import { useCallback, useEffect, useState } from 'react';
import { LogOut, Plus } from 'lucide-react';
import stsLogo from '../assets/sts-logo-active.svg';
import { searchTasksWithAI } from '../api/ai';
import {
  createTask,
  deleteTask,
  fetchDashboard,
  fetchTasks,
  updateTask,
  updateTaskStatus,
} from '../api/tasks';
import { createUser, fetchUsers } from '../api/users';
import { DashboardCards } from '../components/DashboardCards';
import { SearchAndFilters } from '../components/SearchAndFilters';
import { TaskDetailDrawer } from '../components/TaskDetailDrawer';
import { TaskFormModal } from '../components/TaskFormModal';
import { TaskTable } from '../components/TaskTable';
import {
  AINLSearchResponse,
  CreateTaskInput,
  CreateUserInput,
  DashboardStats,
  Task,
  TaskFilter,
  TaskStatus,
  UpdateTaskInput,
  User,
} from '../types/task';

const INITIAL_FILTER: TaskFilter = {
  search: '',
  status: '',
  priority: '',
  assigned_to: '',
  overdue: undefined,
  sort_by: 'created_at',
  sort_order: 'desc',
  page: 1,
  page_size: 10,
};

interface TasksPageProps {
  onLogout?: () => void;
}

export function TasksPage({ onLogout }: TasksPageProps = {}) {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [users, setUsers] = useState<User[]>([]);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [totalItems, setTotalItems] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [filter, setFilter] = useState<TaskFilter>(INITIAL_FILTER);

  const [loading, setLoading] = useState(true);
  const [pageError, setPageError] = useState<string | null>(null);

  const [aiSearchResult, setAiSearchResult] = useState<AINLSearchResponse | null>(null);
  const [aiSearching, setAiSearching] = useState(false);
  const [aiSearchError, setAiSearchError] = useState<string | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editingTask, setEditingTask] = useState<Task | null>(null);
  const [viewingTask, setViewingTask] = useState<Task | null>(null);
  const [deletingTask, setDeletingTask] = useState<Task | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);
  const [pendingStatusChange, setPendingStatusChange] = useState<{
    task: Task;
    status: TaskStatus;
  } | null>(null);
  const [isUpdatingStatus, setIsUpdatingStatus] = useState(false);
  const [confirmSignOut, setConfirmSignOut] = useState(false);

  const loadWorkspace = useCallback(async (activeFilter: TaskFilter, skipTaskFetch = false) => {
    setLoading(true);
    setPageError(null);
    try {
      const statsPromise = fetchDashboard();
      if (skipTaskFetch) {
        const nextStats = await statsPromise;
        setStats(nextStats);
      } else {
        const [nextStats, listRes] = await Promise.all([statsPromise, fetchTasks(activeFilter)]);
        setStats(nextStats);
        setTasks(listRes.items);
        setTotalItems(listRes.total_items);
        setTotalPages(listRes.total_pages || 1);
      }
    } catch (err) {
      setPageError(err instanceof Error ? err.message : 'Failed to load workspace data.');
    } finally {
      setLoading(false);
    }
  }, []);

  const loadUsers = useCallback(async () => {
    try {
      const items = await fetchUsers();
      setUsers(items);
    } catch {
      // Keep UI responsive even if users list fails transiently.
    }
  }, []);

  useEffect(() => {
    void loadUsers();
  }, [loadUsers]);

  useEffect(() => {
    if (modalOpen) {
      void loadUsers();
    }
  }, [modalOpen, loadUsers]);

  useEffect(() => {
    if (!aiSearchResult) {
      void loadWorkspace(filter);
    }
  }, [filter, aiSearchResult, loadWorkspace]);

  const handleFilterChange = (patch: Partial<TaskFilter>) => {
    setAiSearchResult(null);
    setAiSearchError(null);
    setFilter((prev) => ({ ...prev, ...patch }));
  };

  const handleResetFilters = () => {
    setAiSearchResult(null);
    setAiSearchError(null);
    setFilter(INITIAL_FILTER);
  };

  const handleAISearch = async (query: string) => {
    setAiSearching(true);
    setAiSearchError(null);
    try {
      const resp = await searchTasksWithAI(query);
      setAiSearchResult(resp);
      setTasks(resp.items);
      setTotalItems(resp.total_items);
      setTotalPages(1);
    } catch (err) {
      setAiSearchError(err instanceof Error ? err.message : 'AI search failed.');
    } finally {
      setAiSearching(false);
    }
  };

  const handleClearAISearch = () => {
    setAiSearchResult(null);
    setAiSearchError(null);
  };

  const handleCreateUser = async (input: CreateUserInput): Promise<User> => {
    const created = await createUser(input);
    setUsers((prev) => [...prev, created].sort((a, b) => a.name.localeCompare(b.name)));
    void loadUsers();
    return created;
  };

  const handleSaveTask = async (payload: CreateTaskInput | UpdateTaskInput, existingId?: string) => {
    if (existingId) {
      const updated = await updateTask(existingId, payload as UpdateTaskInput);
      if (viewingTask?.id === existingId) {
        setViewingTask(updated);
      }
    } else {
      await createTask(payload as CreateTaskInput);
    }

    if (aiSearchResult) {
      const refreshed = await searchTasksWithAI(aiSearchResult.query);
      setAiSearchResult(refreshed);
      setTasks(refreshed.items);
      setTotalItems(refreshed.total_items);
      await loadWorkspace(filter, true);
    } else {
      await loadWorkspace(filter);
    }
  };

  const handleConfirmStatusChange = async () => {
    if (!pendingStatusChange) return;
    const { task, status } = pendingStatusChange;
    setIsUpdatingStatus(true);
    try {
      const updated = await updateTaskStatus(task.id, status);
      setPendingStatusChange(null);
      setTasks((prev) => prev.map((item) => (item.id === task.id ? updated : item)));
      if (viewingTask?.id === task.id) {
        setViewingTask(updated);
      }
      await loadWorkspace(filter, Boolean(aiSearchResult));
    } catch (err) {
      setPageError(err instanceof Error ? err.message : 'Failed to update task status.');
      setPendingStatusChange(null);
    } finally {
      setIsUpdatingStatus(false);
    }
  };

  const handleConfirmDelete = async () => {
    if (!deletingTask) return;
    const task = deletingTask;
    setIsDeleting(true);
    try {
      await deleteTask(task.id);
      setDeletingTask(null);
      if (viewingTask?.id === task.id) {
        setViewingTask(null);
      }
      if (aiSearchResult) {
        setTasks((prev) => prev.filter((item) => item.id !== task.id));
        setTotalItems((prev) => Math.max(0, prev - 1));
        await loadWorkspace(filter, true);
      } else {
        await loadWorkspace(filter);
      }
    } catch (err) {
      setPageError(err instanceof Error ? err.message : 'Failed to delete task.');
      setDeletingTask(null);
    } finally {
      setIsDeleting(false);
    }
  };

  return (
    <div className="min-h-screen bg-[#F6FAF7]">
      <div className="lg:sticky lg:top-0 lg:z-30">
        <header className="sticky top-0 z-30 border-b border-[#E2E8F0]/80 bg-white/90 backdrop-blur-md lg:static">
          <div className="mx-auto flex w-full flex-wrap items-center justify-between gap-3 px-4 py-3.5 sm:px-6 lg:px-8">
            <div className="flex flex-wrap items-center gap-4">
              <img
                src={stsLogo}
                alt="SourceTrace"
                className="h-7 w-auto shrink-0 select-none"
              />
              <div className="hidden h-8 w-px bg-[#E2E8F0] sm:block" aria-hidden="true" />
              <div>
                <div className="flex flex-wrap items-center gap-2.5">
                  <h1 className="text-xl font-bold tracking-tight text-[#0F172A]">
                    Task Management &amp; AI Assistant
                  </h1>
                  <span className="inline-flex items-center gap-1.5 rounded-full bg-[#DCFCE7] px-2.5 py-0.5 text-xs font-semibold text-[#166534]">
                    <span className="h-1.5 w-1.5 rounded-full bg-[#16A34A]" />
                    SourceTrace
                  </span>
                </div>
                <p className="text-[13px] text-[#475569]">
                  Create, prioritize, summarize, and query tasks with human-in-the-loop AI
                </p>
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2.5">
              {onLogout && (
                <button
                  type="button"
                  onClick={() => setConfirmSignOut(true)}
                  className="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl border border-[#E2E8F0] bg-white px-3.5 py-2 text-sm font-medium text-[#475569] transition-all duration-150 hover:border-[#BBF7D0] hover:bg-[#F6FAF7] hover:text-[#0F172A]"
                >
                  <LogOut className="h-4 w-4" />
                  Sign Out
                </button>
              )}
              <button
                type="button"
                onClick={() => {
                  setEditingTask(null);
                  setModalOpen(true);
                }}
                className="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-[#16A34A] px-4 py-2 text-sm font-semibold text-white shadow-sm transition-all duration-150 hover:bg-[#15803D] active:scale-[0.99]"
              >
                <Plus className="h-4 w-4" />
                New Task
              </button>
            </div>
          </div>
        </header>

        <div className="border-b border-[#E2E8F0]/70 bg-[#F6FAF7]/95 backdrop-blur-md">
          <div className="mx-auto w-full px-4 py-4 sm:px-6 lg:px-8">
            <DashboardCards
              stats={stats}
              loading={loading}
              onQuickFilter={(patch) => handleFilterChange({ ...patch, page: 1 })}
            />
          </div>
        </div>
      </div>

      <main className="mx-auto w-full space-y-5 px-4 pb-6 pt-5 sm:px-6 lg:px-8">
        {pageError && (
          <div className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
            {pageError}
          </div>
        )}

        <SearchAndFilters
          stats={stats}
          users={users}
          filter={filter}
          aiSearchResult={aiSearchResult}
          aiSearching={aiSearching}
          aiSearchError={aiSearchError}
          onFilterChange={handleFilterChange}
          onResetFilters={handleResetFilters}
          onAISearch={handleAISearch}
          onClearAISearch={handleClearAISearch}
        >
          <TaskTable
            tasks={tasks}
            loading={loading}
            page={filter.page ?? 1}
            totalPages={totalPages}
            totalItems={totalItems}
            isAIMode={Boolean(aiSearchResult)}
            onViewTask={(task) => setViewingTask(task)}
            onEditTask={(task) => {
              setEditingTask(task);
              setModalOpen(true);
            }}
            onDeleteTask={(task) => setDeletingTask(task)}
            onStatusChange={(task, status) => {
              if (status !== task.status) {
                setPendingStatusChange({ task, status });
              }
            }}
            onPageChange={(page) => handleFilterChange({ page })}
          />
        </SearchAndFilters>
      </main>

      <TaskFormModal
        open={modalOpen}
        initialTask={editingTask}
        users={users}
        onCreateUser={handleCreateUser}
        onClose={() => setModalOpen(false)}
        onSubmit={handleSaveTask}
      />

      <TaskDetailDrawer
        task={viewingTask}
        onClose={() => setViewingTask(null)}
        onEdit={(task) => {
          setViewingTask(null);
          setEditingTask(task);
          setModalOpen(true);
        }}
      />

      {deletingTask && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs"
          role="dialog"
          aria-modal="true"
          aria-labelledby="delete-dialog-title"
        >
          <div className="w-full max-w-md rounded-2xl border border-[#E2E8F0] bg-white p-6 shadow-xl">
            <h2 id="delete-dialog-title" className="text-lg font-semibold text-[#0F172A]">
              Delete Task
            </h2>
            <p className="mt-2 text-sm text-[#475569]">
              Are you sure you want to delete{' '}
              <span className="font-semibold text-[#0F172A]">"{deletingTask.title}"</span>? This
              action cannot be undone.
            </p>
            <div className="mt-6 flex justify-end gap-3">
              <button
                type="button"
                onClick={() => setDeletingTask(null)}
                disabled={isDeleting}
                className="min-h-[40px] rounded-xl border border-[#E2E8F0] px-4 py-2 text-sm font-medium text-[#0F172A] transition hover:bg-slate-50 disabled:opacity-50"
              >
                Cancel
              </button>
              <button
                type="button"
                onClick={handleConfirmDelete}
                disabled={isDeleting}
                className="min-h-[40px] rounded-xl bg-red-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-red-700 disabled:opacity-50"
              >
                {isDeleting ? 'Deleting...' : 'Delete'}
              </button>
            </div>
          </div>
        </div>
      )}

      {pendingStatusChange && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs"
          role="dialog"
          aria-modal="true"
          aria-labelledby="status-dialog-title"
        >
          <div className="w-full max-w-md rounded-2xl border border-[#E2E8F0] bg-white p-6 shadow-xl">
            <h2 id="status-dialog-title" className="text-lg font-semibold text-[#0F172A]">
              Change Task Status
            </h2>
            <p className="mt-2 text-sm text-[#475569]">
              Are you sure you want to change{' '}
              <span className="font-semibold text-[#0F172A]">
                "{pendingStatusChange.task.title}"
              </span>{' '}
              from{' '}
              <span className="font-semibold text-[#0F172A]">
                {pendingStatusChange.task.status}
              </span>{' '}
              to{' '}
              <span className="font-semibold text-[#16A34A]">
                {pendingStatusChange.status}
              </span>
              ?
            </p>
            <div className="mt-6 flex justify-end gap-3">
              <button
                type="button"
                onClick={() => setPendingStatusChange(null)}
                disabled={isUpdatingStatus}
                className="min-h-[40px] rounded-xl border border-[#E2E8F0] px-4 py-2 text-sm font-medium text-[#0F172A] transition hover:bg-slate-50 disabled:opacity-50"
              >
                Cancel
              </button>
              <button
                type="button"
                onClick={handleConfirmStatusChange}
                disabled={isUpdatingStatus}
                className="min-h-[40px] rounded-xl bg-[#16A34A] px-4 py-2 text-sm font-semibold text-white transition hover:bg-[#15803D] disabled:opacity-50"
              >
                {isUpdatingStatus ? 'Updating...' : 'Confirm'}
              </button>
            </div>
          </div>
        </div>
      )}
      {confirmSignOut && onLogout && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs"
          role="dialog"
          aria-modal="true"
          aria-labelledby="signout-dialog-title"
        >
          <div className="w-full max-w-md rounded-2xl border border-[#E2E8F0] bg-white p-6 shadow-xl">
            <h2 id="signout-dialog-title" className="text-lg font-semibold text-[#0F172A]">
              Sign Out
            </h2>
            <p className="mt-2 text-sm text-[#475569]">
              Do you want to sign out of your workspace?
            </p>
            <div className="mt-6 flex justify-end gap-3">
              <button
                type="button"
                onClick={() => setConfirmSignOut(false)}
                className="min-h-[40px] rounded-xl border border-[#E2E8F0] px-4 py-2 text-sm font-medium text-[#0F172A] transition hover:bg-slate-50"
              >
                Cancel
              </button>
              <button
                type="button"
                onClick={() => {
                  setConfirmSignOut(false);
                  onLogout();
                }}
                className="min-h-[40px] rounded-xl bg-[#16A34A] px-4 py-2 text-sm font-semibold text-white transition hover:bg-[#15803D]"
              >
                Sign Out
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
