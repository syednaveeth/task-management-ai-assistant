import { ChevronDown, Eye, Pencil, Sparkles, Trash2, User } from 'lucide-react';
import { Priority, STATUSES, Task, TaskStatus } from '../types/task';

interface TaskTableProps {
  tasks: Task[];
  loading: boolean;
  page: number;
  totalPages: number;
  totalItems: number;
  isAIMode: boolean;
  onViewTask: (task: Task) => void;
  onEditTask: (task: Task) => void;
  onDeleteTask: (task: Task) => void;
  onStatusChange: (task: Task, status: TaskStatus) => void;
  onPageChange: (page: number) => void;
}

const priorityPillStyles: Record<Priority, { badge: string; dot: string }> = {
  Critical: {
    badge: 'bg-red-200 text-red-950 border-red-400',
    dot: 'bg-red-800',
  },
  High: {
    badge: 'bg-red-100 text-red-800 border-red-300',
    dot: 'bg-red-600',
  },
  Medium: {
    badge: 'bg-amber-50 text-amber-700 border-amber-200',
    dot: 'bg-amber-400',
  },
  Low: {
    badge: 'bg-blue-50 text-blue-700 border-blue-200',
    dot: 'bg-blue-500',
  },
};

const statusSelectStyles: Record<TaskStatus, string> = {
  Open: 'border-blue-200 bg-blue-50/70 text-blue-700',
  'In Progress': 'border-amber-200 bg-amber-50/80 text-amber-800',
  Completed: 'border-[#BBF7D0] bg-[#DCFCE7] text-[#166534]',
};

const AVATAR_COLORS = [
  'border-[#BBF7D0] bg-[#DCFCE7] text-[#166534]',
  'border-sky-200 bg-sky-100 text-sky-700',
  'border-violet-200 bg-violet-100 text-violet-700',
  'border-amber-200 bg-amber-100 text-amber-800',
  'border-teal-200 bg-teal-100 text-teal-700',
  'border-rose-200 bg-rose-100 text-rose-700',
];

function getAvatarColor(name: string): string {
  let hash = 0;
  for (let i = 0; i < name.length; i += 1) {
    hash = (hash * 31 + name.charCodeAt(i)) | 0;
  }
  return AVATAR_COLORS[Math.abs(hash) % AVATAR_COLORS.length];
}

function isOverdue(task: Task): boolean {
  if (!task.due_date || task.status === 'Completed') {
    return false;
  }
  const today = new Date().toISOString().slice(0, 10);
  return task.due_date < today;
}

export function TaskTable({
  tasks,
  loading,
  page,
  totalPages,
  totalItems,
  isAIMode,
  onViewTask,
  onEditTask,
  onDeleteTask,
  onStatusChange,
  onPageChange,
}: TaskTableProps) {
  if (loading && tasks.length === 0) {
    return (
      <div className="p-8 text-center text-sm text-[#475569]">
        Loading tasks...
      </div>
    );
  }

  if (tasks.length === 0) {
    return (
      <div className="p-10 text-center">
        <p className="text-sm font-semibold text-[#0F172A]">No tasks match the current view.</p>
        <p className="mt-1 text-xs text-[#475569]">
          Try clearing filters or create a new task to get started.
        </p>
      </div>
    );
  }

  const safeTotalPages = Math.max(1, totalPages);
  const pageNumbers = Array.from({ length: safeTotalPages }, (_, idx) => idx + 1);

  return (
    <div>
      <div className="overflow-x-auto">
        <table className="min-w-full divide-y divide-[#E2E8F0] text-left text-sm">
          <thead className="bg-[#F6FAF7] text-xs font-semibold uppercase tracking-wider text-[#475569]">
            <tr>
              <th className="px-5 py-3">Task</th>
              <th className="px-4 py-3">Assigned To</th>
              <th className="px-4 py-3">Priority</th>
              <th className="px-4 py-3">Status</th>
              <th className="px-4 py-3">Due Date</th>
              <th className="px-4 py-3">Created At</th>
              <th className="px-5 py-3 text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[#E2E8F0]/70">
            {tasks.map((task) => {
              const overdue = isOverdue(task);
              const priorityStyle = priorityPillStyles[task.priority];
              const assignee = task.assigned_to?.trim();
              return (
                <tr key={task.id} className="transition-colors duration-150 hover:bg-[#F6FAF7]/70">
                  <td className="max-w-md px-5 py-4">
                    <button
                      type="button"
                      onClick={() => onViewTask(task)}
                      className="text-left text-sm font-semibold leading-snug text-[#0F172A] transition-colors duration-150 hover:text-[#16A34A]"
                    >
                      {task.title}
                    </button>
                    {task.description && (
                      <p className="mt-1 line-clamp-1 text-[13px] leading-relaxed text-[#475569]">
                        {task.description}
                      </p>
                    )}
                  </td>
                  <td className="whitespace-nowrap px-4 py-4 text-sm text-[#0F172A]">
                    <div className="inline-flex items-center gap-2.5">
                      {assignee ? (
                        <>
                          <span
                            className={`inline-flex h-7 w-7 items-center justify-center rounded-full border text-xs font-semibold ${getAvatarColor(assignee)}`}
                          >
                            {assignee.charAt(0).toUpperCase()}
                          </span>
                          <span className="font-medium text-[#0F172A]">{assignee}</span>
                        </>
                      ) : (
                        <>
                          <span className="inline-flex h-7 w-7 items-center justify-center rounded-full border border-slate-200 bg-slate-100 text-slate-400">
                            <User className="h-3.5 w-3.5" />
                          </span>
                          <span className="font-medium text-[#475569]">Unassigned</span>
                        </>
                      )}
                    </div>
                  </td>
                  <td className="whitespace-nowrap px-4 py-4">
                    <span
                      className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold ${priorityStyle.badge}`}
                    >
                      <span className={`h-1.5 w-1.5 rounded-full ${priorityStyle.dot}`} />
                      {task.priority}
                    </span>
                  </td>
                  <td className="whitespace-nowrap px-4 py-4">
                    <div className="relative inline-flex items-center">
                      <select
                        aria-label={`Status for ${task.title}`}
                        value={task.status}
                        onChange={(e) => onStatusChange(task, e.target.value as TaskStatus)}
                        className={`min-h-[32px] cursor-pointer appearance-none rounded-full border py-1 pl-3 pr-7 text-xs font-semibold transition-all duration-150 focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30 ${statusSelectStyles[task.status]}`}
                      >
                        {STATUSES.map((s) => (
                          <option key={s} value={s} className="bg-white text-[#0F172A]">
                            {s}
                          </option>
                        ))}
                      </select>
                      <ChevronDown className="pointer-events-none absolute right-2.5 h-3.5 w-3.5 opacity-70" />
                    </div>
                  </td>
                  <td className="whitespace-nowrap px-4 py-4 text-sm font-medium tabular-nums text-[#334155]">
                    <div className="flex items-center gap-2">
                      <span>{task.due_date ?? '—'}</span>
                      {overdue && (
                        <span className="rounded-full border border-red-200 bg-red-50 px-2 py-0.5 text-[11px] font-semibold text-red-600">
                          Overdue
                        </span>
                      )}
                    </div>
                  </td>
                  <td className="whitespace-nowrap px-4 py-4 text-sm tabular-nums text-[#475569]">
                    {task.created_at
                      ? new Date(task.created_at).toLocaleString(undefined, {
                          dateStyle: 'medium',
                          timeStyle: 'short',
                        })
                      : '—'}
                  </td>
                  <td className="whitespace-nowrap px-5 py-4 text-right">
                    <div className="inline-flex items-center gap-1">
                      <button
                        type="button"
                        onClick={() => onViewTask(task)}
                        title="View Details & AI Summary"
                        aria-label={`View and summarize ${task.title}`}
                        className="inline-flex items-center gap-1 rounded-lg px-2 py-1.5 text-xs font-medium text-[#16A34A] transition-colors duration-150 hover:bg-[#DCFCE7]"
                      >
                        <Sparkles className="h-3.5 w-3.5" />
                        <Eye className="h-3.5 w-3.5" />
                      </button>
                      <button
                        type="button"
                        onClick={() => onEditTask(task)}
                        title="Edit Task"
                        aria-label={`Edit ${task.title}`}
                        className="rounded-lg p-1.5 text-[#475569] transition-colors duration-150 hover:bg-slate-100 hover:text-[#0F172A]"
                      >
                        <Pencil className="h-4 w-4" />
                      </button>
                      <button
                        type="button"
                        onClick={() => onDeleteTask(task)}
                        title="Delete Task"
                        aria-label={`Delete ${task.title}`}
                        className="rounded-lg p-1.5 text-[#475569] transition-colors duration-150 hover:bg-red-50 hover:text-red-600"
                      >
                        <Trash2 className="h-4 w-4" />
                      </button>
                    </div>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      {/* Pagination Footer */}
      <div className="flex flex-wrap items-center justify-between gap-3 border-t border-[#E2E8F0] bg-[#F6FAF7]/50 px-5 py-3 text-[13px] text-[#475569]">
        <span>
          {isAIMode
            ? `AI Search returned ${totalItems} task${totalItems === 1 ? '' : 's'}`
            : `Showing ${tasks.length} of ${totalItems} tasks (page ${page} of ${safeTotalPages})`}
        </span>
        {!isAIMode && (
          <div className="flex items-center gap-1.5">
            <button
              type="button"
              disabled={page <= 1}
              onClick={() => onPageChange(page - 1)}
              className="rounded-lg border border-[#E2E8F0] bg-white px-3 py-1 font-medium text-[#0F172A] transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-40"
            >
              Previous
            </button>
            {pageNumbers.map((num) => (
              <button
                key={num}
                type="button"
                onClick={() => onPageChange(num)}
                className={`min-w-[28px] rounded-lg border px-2 py-1 font-medium transition ${
                  num === page
                    ? 'border-[#BBF7D0] bg-[#DCFCE7] text-[#166534]'
                    : 'border-[#E2E8F0] bg-white text-[#475569] hover:bg-slate-50'
                }`}
              >
                {num}
              </button>
            ))}
            <button
              type="button"
              disabled={page >= safeTotalPages}
              onClick={() => onPageChange(page + 1)}
              className="rounded-lg border border-[#E2E8F0] bg-white px-3 py-1 font-medium text-[#0F172A] transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-40"
            >
              Next
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
