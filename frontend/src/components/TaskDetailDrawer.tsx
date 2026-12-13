import { useEffect, useState } from 'react';
import { Sparkles, X } from 'lucide-react';
import { summarizeTask } from '../api/ai';
import { AISummaryResponse, Task } from '../types/task';

interface TaskDetailDrawerProps {
  task: Task | null;
  onClose: () => void;
  onEdit: (task: Task) => void;
}

export function TaskDetailDrawer({ task, onClose, onEdit }: TaskDetailDrawerProps) {
  const [loadingSummary, setLoadingSummary] = useState(false);
  const [summary, setSummary] = useState<AISummaryResponse | null>(null);
  const [summaryError, setSummaryError] = useState<string | null>(null);

  useEffect(() => {
    setSummary(null);
    setSummaryError(null);
  }, [task?.id]);

  if (!task) return null;

  const handleGenerateSummary = async () => {
    setLoadingSummary(true);
    setSummaryError(null);
    try {
      const resp = await summarizeTask(task.id);
      setSummary(resp);
    } catch (err) {
      setSummaryError(err instanceof Error ? err.message : 'Failed to generate AI summary.');
    } finally {
      setLoadingSummary(false);
    }
  };

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="drawer-task-title"
      className="fixed inset-0 z-40 flex justify-end bg-slate-900/40 backdrop-blur-[1px]"
    >
      <div className="h-full w-full max-w-lg overflow-y-auto border-l border-[#E2E8F0] bg-white p-6 shadow-2xl">
        <div className="flex items-start justify-between border-b border-[#E2E8F0] pb-4">
          <div>
            <span className="inline-flex items-center gap-1.5 rounded-full bg-[#DCFCE7] px-2.5 py-0.5 text-[11px] font-semibold uppercase tracking-wider text-[#166534]">
              Task Details
            </span>
            <h2 id="drawer-task-title" className="mt-2 text-lg font-bold text-[#0F172A]">
              {task.title}
            </h2>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close details drawer"
            className="rounded-xl p-1.5 text-[#475569] transition hover:bg-[#F6FAF7] hover:text-[#0F172A]"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        <div className="mt-5 space-y-5 text-sm">
          <div className="grid grid-cols-2 gap-3.5 rounded-2xl border border-[#BBF7D0] bg-[#F6FAF7] p-4">
            <div>
              <span className="text-xs font-medium text-[#475569]">Status</span>
              <p className="mt-0.5 font-semibold text-[#0F172A]">{task.status}</p>
            </div>
            <div>
              <span className="text-xs font-medium text-[#475569]">Priority</span>
              <p className="mt-0.5 font-semibold text-[#0F172A]">{task.priority}</p>
            </div>
            <div>
              <span className="text-xs font-medium text-[#475569]">Assigned To</span>
              <p className="mt-0.5 font-semibold text-[#0F172A]">{task.assigned_to || 'Unassigned'}</p>
            </div>
            <div>
              <span className="text-xs font-medium text-[#475569]">Due Date</span>
              <p className="mt-0.5 font-semibold text-[#0F172A]">{task.due_date ?? 'None'}</p>
            </div>
          </div>

          <div>
            <h3 className="text-xs font-semibold uppercase tracking-wider text-[#475569]">Description</h3>
            <p className="mt-1.5 whitespace-pre-wrap leading-relaxed text-[#0F172A]">
              {task.description || 'No description provided.'}
            </p>
          </div>

          <div className="flex gap-2.5">
            <button
              type="button"
              onClick={() => onEdit(task)}
              className="min-h-[38px] rounded-xl border border-[#E2E8F0] bg-white px-4 py-2 text-xs font-semibold text-[#0F172A] transition hover:border-[#BBF7D0] hover:bg-[#F6FAF7]"
            >
              Edit Task
            </button>
            <button
              type="button"
              onClick={handleGenerateSummary}
              disabled={loadingSummary}
              className="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-[#16A34A] px-4 py-2 text-xs font-semibold text-white shadow-sm transition hover:bg-[#15803D] disabled:opacity-50"
            >
              <Sparkles className="h-3.5 w-3.5" />
              {loadingSummary ? 'Summarizing...' : 'Generate AI Summary'}
            </button>
          </div>

          {summaryError && (
            <div className="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">
              {summaryError}
            </div>
          )}

          {summary && (
            <div
              data-testid="ai-summary-card"
              className="space-y-3 rounded-2xl border border-[#BBF7D0] bg-[#F6FAF7] p-4 text-xs"
            >
              <div className="flex items-center justify-between">
                <span className="inline-flex items-center gap-1.5 font-semibold text-[#166534]">
                  <Sparkles className="h-4 w-4 text-[#16A34A]" />
                  AI Task Summary
                </span>
                {summary.fallback && (
                  <span className="rounded bg-amber-100 px-2 py-0.5 font-medium text-amber-800">
                    Fallback
                  </span>
                )}
              </div>

              <div>
                <h4 className="font-semibold text-slate-900">What Needs to Be Done</h4>
                <p className="mt-0.5 text-slate-700">{summary.what_needs_to_be_done}</p>
              </div>
              <div>
                <h4 className="font-semibold text-slate-900">Why It Is Required</h4>
                <p className="mt-0.5 text-slate-700">{summary.why_it_is_required}</p>
              </div>
              <div>
                <h4 className="font-semibold text-slate-900">Important Activities</h4>
                <ul className="mt-1 list-disc space-y-0.5 pl-4 text-slate-700">
                  {summary.important_activities.map((activity, idx) => (
                    <li key={idx}>{activity}</li>
                  ))}
                </ul>
              </div>
              <div>
                <h4 className="font-semibold text-slate-900">Expected Outcome</h4>
                <p className="mt-0.5 text-slate-700">{summary.expected_outcome}</p>
              </div>
              {summary.warning && <p className="text-amber-800">{summary.warning}</p>}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
