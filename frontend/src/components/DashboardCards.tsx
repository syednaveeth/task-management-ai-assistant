import { AlertTriangle, CheckCircle2, Clock, Layers, ListTodo } from 'lucide-react';
import { DashboardStats } from '../types/task';

interface DashboardCardsProps {
  stats: DashboardStats | null;
  loading: boolean;
  onQuickFilter: (patch: { status?: string; priority?: string; overdue?: boolean }) => void;
}

export function DashboardCards({ stats, loading, onQuickFilter }: DashboardCardsProps) {
  const total = stats?.total_tasks ?? 0;
  const open = stats?.open_tasks ?? 0;
  const inProgress = stats?.in_progress_tasks ?? 0;
  const completed = stats?.completed_tasks ?? 0;
  const overdue = stats?.overdue_tasks ?? 0;

  const pct = (value: number) => (total > 0 ? Math.min(100, Math.round((value / total) * 100)) : 0);
  const completedPct = pct(completed);

  return (
    <section aria-label="Task dashboard summary">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-5 lg:gap-5">
        {/* Total Tasks */}
        <button
          type="button"
          onClick={() => onQuickFilter({ status: '', priority: '', overdue: undefined })}
          className="flex min-h-[160px] flex-col justify-between rounded-2xl border border-[#E2E8F0] bg-white p-5 text-left shadow-sm transition-all duration-200 hover:-translate-y-1 hover:border-[#BBF7D0] hover:shadow-lg"
        >
          <div className="flex w-full items-start justify-between">
            <div>
              <p className="text-[13px] font-semibold uppercase tracking-wider text-[#475569]">
                Total Tasks
              </p>
              <p className="mt-2 text-4xl font-bold tabular-nums tracking-tight text-[#0F172A]">
                {loading && !stats ? '—' : total}
              </p>
            </div>
            <span className="rounded-xl bg-[#DCFCE7] p-3 text-[#16A34A]">
              <Layers className="h-6 w-6" />
            </span>
          </div>
          <div className="mt-4 flex items-center justify-between gap-2">
            <span className="inline-flex items-center rounded-full bg-[#DCFCE7] px-3 py-1 text-xs font-semibold text-[#166534]">
              Active workspace
            </span>
            <svg viewBox="0 0 80 20" className="h-6 w-24 shrink-0" fill="none" aria-hidden="true">
              <path
                d="M2 16 C 18 14, 28 11, 42 12 C 56 13, 66 6, 78 4"
                stroke="#16A34A"
                strokeWidth="2.5"
                strokeLinecap="round"
              />
            </svg>
          </div>
        </button>

        {/* Open */}
        <button
          type="button"
          onClick={() => onQuickFilter({ status: 'Open', overdue: undefined })}
          className="flex min-h-[160px] flex-col justify-between rounded-2xl border border-[#E2E8F0] bg-white p-5 text-left shadow-sm transition-all duration-200 hover:-translate-y-1 hover:border-[#BBF7D0] hover:shadow-lg"
        >
          <div className="flex w-full items-start justify-between">
            <div>
              <p className="text-[13px] font-semibold uppercase tracking-wider text-[#475569]">
                Open
              </p>
              <p className="mt-2 text-4xl font-bold tabular-nums tracking-tight text-[#0F172A]">
                {loading && !stats ? '—' : open}
              </p>
            </div>
            <span className="rounded-xl bg-[#DCFCE7] p-3 text-[#16A34A]">
              <ListTodo className="h-6 w-6" />
            </span>
          </div>
          <div className="mt-4 space-y-2">
            <p className="text-[13px] font-medium text-[#475569]">Needs action</p>
            <div className="h-2 w-full overflow-hidden rounded-full bg-slate-100">
              <div
                className="h-full rounded-full bg-[#16A34A] transition-all duration-300"
                style={{ width: `${pct(open)}%` }}
              />
            </div>
          </div>
        </button>

        {/* In Progress */}
        <button
          type="button"
          onClick={() => onQuickFilter({ status: 'In Progress', overdue: undefined })}
          className="flex min-h-[160px] flex-col justify-between rounded-2xl border border-[#E2E8F0] bg-white p-5 text-left shadow-sm transition-all duration-200 hover:-translate-y-1 hover:border-[#BBF7D0] hover:shadow-lg"
        >
          <div className="flex w-full items-start justify-between">
            <div>
              <p className="text-[13px] font-semibold uppercase tracking-wider text-[#475569]">
                In Progress
              </p>
              <p className="mt-2 text-4xl font-bold tabular-nums tracking-tight text-[#0F172A]">
                {loading && !stats ? '—' : inProgress}
              </p>
            </div>
            <span className="rounded-xl bg-amber-50 p-3 text-amber-600">
              <Clock className="h-6 w-6" />
            </span>
          </div>
          <div className="mt-4 space-y-2">
            <p className="text-[13px] font-medium text-[#475569]">Active now</p>
            <div className="h-2 w-full overflow-hidden rounded-full bg-slate-100">
              <div
                className="h-full rounded-full bg-amber-400 transition-all duration-300"
                style={{ width: `${pct(inProgress)}%` }}
              />
            </div>
          </div>
        </button>

        {/* Completed */}
        <button
          type="button"
          onClick={() => onQuickFilter({ status: 'Completed', overdue: undefined })}
          className="flex min-h-[160px] flex-col justify-between rounded-2xl border border-[#E2E8F0] bg-white p-5 text-left shadow-sm transition-all duration-200 hover:-translate-y-1 hover:border-[#BBF7D0] hover:shadow-lg"
        >
          <div className="flex w-full items-start justify-between">
            <div>
              <p className="text-[13px] font-semibold uppercase tracking-wider text-[#475569]">
                Completed
              </p>
              <p className="mt-2 text-4xl font-bold tabular-nums tracking-tight text-[#0F172A]">
                {loading && !stats ? '—' : completed}
              </p>
            </div>
            <span className="rounded-xl bg-[#DCFCE7] p-3 text-[#16A34A]">
              <CheckCircle2 className="h-6 w-6" />
            </span>
          </div>
          <div className="mt-4 space-y-2">
            <span className="inline-flex items-center rounded-full bg-[#DCFCE7] px-3 py-0.5 text-xs font-semibold text-[#166534]">
              {completedPct}% done
            </span>
            <div className="h-2 w-full overflow-hidden rounded-full bg-slate-100">
              <div
                className="h-full rounded-full bg-[#16A34A] transition-all duration-300"
                style={{ width: `${completedPct}%` }}
              />
            </div>
          </div>
        </button>

        {/* Overdue */}
        <button
          type="button"
          onClick={() => onQuickFilter({ overdue: true, status: '' })}
          className={`flex min-h-[160px] flex-col justify-between rounded-2xl border p-5 text-left shadow-sm transition-all duration-200 hover:-translate-y-1 hover:shadow-lg ${overdue > 0
            ? 'border-red-200 bg-red-50/40 hover:border-red-300'
            : 'border-[#E2E8F0] bg-white hover:border-[#BBF7D0]'
            }`}
        >
          <div className="flex w-full items-start justify-between">
            <div>
              <p className="text-[13px] font-semibold uppercase tracking-wider text-[#475569]">
                Overdue
              </p>
              <p className="mt-2 text-4xl font-bold tabular-nums tracking-tight text-[#0F172A]">
                {loading && !stats ? '—' : overdue}
              </p>
            </div>
            <span
              className={`rounded-xl p-3 ${overdue > 0 ? 'bg-red-100/80 text-red-600' : 'bg-slate-100 text-slate-500'
                }`}
            >
              <AlertTriangle className="h-6 w-6" />
            </span>
          </div>
          <div className="mt-4 flex items-center justify-between gap-2">
            <p className="text-[13px] font-medium text-[#475569]">
              {overdue > 0 ? 'Critical priority' : 'On schedule'}
            </p>
            <svg viewBox="0 0 80 20" className="h-6 w-24 shrink-0" fill="none" aria-hidden="true">
              <path
                d="M2 15 C 18 13, 32 16, 48 14 C 60 12, 68 8, 78 6"
                stroke={overdue > 0 ? '#DC2626' : '#94A3B8'}
                strokeWidth="2.25"
                strokeLinecap="round"
              />
            </svg>
          </div>
        </button>
      </div>
    </section>
  );
}
