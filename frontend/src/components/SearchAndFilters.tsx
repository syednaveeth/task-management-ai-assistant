import { FormEvent, ReactNode, useEffect, useRef, useState } from 'react';
import {
  ArrowUpDown,
  CheckCircle2,
  ChevronDown,
  Clock,
  Search,
  Sparkles,
  TrendingUp,
  Users,
  X,
} from 'lucide-react';
import {
  AINLSearchResponse,
  DashboardStats,
  PRIORITIES,
  Priority,
  STATUSES,
  SortBy,
  SortOrder,
  TaskFilter,
  User,
} from '../types/task';

interface SearchAndFiltersProps {
  stats: DashboardStats | null;
  users?: User[];
  filter: TaskFilter;
  aiSearchResult: AINLSearchResponse | null;
  aiSearching: boolean;
  aiSearchError: string | null;
  onFilterChange: (patch: Partial<TaskFilter>) => void;
  onResetFilters: () => void;
  onAISearch: (query: string) => void;
  onClearAISearch: () => void;
  children?: ReactNode;
}

const EXAMPLE_QUERIES = [
  {
    text: 'Show me all high-priority tasks',
    icon: TrendingUp,
    iconColor: 'text-orange-500',
  },
  {
    text: 'Which tasks are overdue?',
    icon: Clock,
    iconColor: 'text-rose-500',
  },
  {
    text: 'Show tasks assigned to John that are still in progress.',
    icon: Clock,
    iconColor: 'text-amber-500',
  },
  {
    text: 'Which tasks should be addressed first?',
    icon: CheckCircle2,
    iconColor: 'text-[#16A34A]',
  },
];

const priorityDotColor: Record<Priority, string> = {
  Low: 'bg-blue-500',
  Medium: 'bg-amber-400',
  High: 'bg-red-600',
  Critical: 'bg-red-800',
};

export function SearchAndFilters({
  stats,
  users = [],
  filter,
  aiSearchResult,
  aiSearching,
  aiSearchError,
  onFilterChange,
  onResetFilters,
  onAISearch,
  onClearAISearch,
  children,
}: SearchAndFiltersProps) {
  const [nlQuery, setNlQuery] = useState('');
  const [searchInput, setSearchInput] = useState(filter.search ?? '');
  const [assigneeInput, setAssigneeInput] = useState(filter.assigned_to ?? '');

  const onFilterChangeRef = useRef(onFilterChange);
  onFilterChangeRef.current = onFilterChange;

  useEffect(() => {
    setSearchInput(filter.search ?? '');
  }, [filter.search]);

  useEffect(() => {
    setAssigneeInput(filter.assigned_to ?? '');
  }, [filter.assigned_to]);

  useEffect(() => {
    if (searchInput === (filter.search ?? '')) return;
    const timer = window.setTimeout(() => {
      onFilterChangeRef.current({ search: searchInput, page: 1 });
    }, 350);
    return () => window.clearTimeout(timer);
  }, [searchInput, filter.search]);

  useEffect(() => {
    if (assigneeInput === (filter.assigned_to ?? '')) return;
    const timer = window.setTimeout(() => {
      onFilterChangeRef.current({ assigned_to: assigneeInput, page: 1 });
    }, 350);
    return () => window.clearTimeout(timer);
  }, [assigneeInput, filter.assigned_to]);

  const handleAISubmit = (e: FormEvent) => {
    e.preventDefault();
    if (!nlQuery.trim() || aiSearching) return;
    onAISearch(nlQuery.trim());
  };

  const hasActiveFilters = Boolean(
    searchInput ||
      filter.search ||
      filter.status ||
      filter.priority ||
      assigneeInput ||
      filter.assigned_to ||
      filter.overdue !== undefined,
  );

  return (
    <div className="space-y-5">
      {/* Mint-tinted Animated AI Assistant Card */}
      <section
        aria-label="AI Assistant search"
        className="ai-animated-bg space-y-3 rounded-2xl border border-[#BBF7D0] p-5 shadow-sm"
      >
        <div className="relative z-10 flex flex-wrap items-center justify-between gap-2">
          <span className="inline-flex items-center gap-1.5 rounded-full border border-[#BBF7D0] bg-white/95 px-3 py-1 text-xs font-semibold text-[#166534] shadow-sm">
            <span className="h-2 w-2 animate-pulse rounded-full bg-[#16A34A]" />
            <Sparkles className="h-3.5 w-3.5 text-[#16A34A]" />
            AI Task Search
          </span>
          <span className="text-xs font-medium text-[#475569]">
            Search &amp; filter only — use + New Task or row controls to edit
          </span>
        </div>

        <form onSubmit={handleAISubmit} className="relative z-10 space-y-3">
          <div className="flex flex-col gap-2.5 sm:flex-row">
            <div className="relative flex-1">
              <Sparkles className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#16A34A]" />
              <input
                type="text"
                aria-label="Ask AI to search tasks"
                value={nlQuery}
                onChange={(e) => setNlQuery(e.target.value)}
                placeholder='Search tasks in plain English (e.g., "Which tasks are overdue?")'
                className="min-h-[44px] w-full rounded-xl border border-[#E2E8F0] bg-white py-2.5 pl-10 pr-28 text-sm text-[#0F172A] shadow-sm transition-all duration-150 placeholder:text-[#475569]/70 focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
              />
              <span className="pointer-events-none absolute right-3 top-1/2 hidden -translate-y-1/2 rounded-md border border-[#E2E8F0] bg-[#F6FAF7] px-2 py-0.5 text-[11px] font-medium text-[#475569] sm:inline-flex">
                Press Enter ↵
              </span>
            </div>
            <button
              type="submit"
              disabled={aiSearching || !nlQuery.trim()}
              className="inline-flex min-h-[44px] items-center justify-center gap-2 rounded-xl bg-[#16A34A] px-5 py-2.5 text-sm font-semibold text-white shadow-sm transition-all duration-150 hover:bg-[#15803D] active:scale-[0.99] disabled:cursor-not-allowed disabled:opacity-50"
            >
              <Sparkles className="h-4 w-4" />
              {aiSearching ? 'Searching...' : 'Ask AI'}
            </button>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            <span className="text-[13px] font-medium text-[#475569]">Try asking AI:</span>
            {EXAMPLE_QUERIES.map(({ text, icon: Icon, iconColor }) => (
              <button
                key={text}
                type="button"
                onClick={() => {
                  setNlQuery(text);
                  onAISearch(text);
                }}
                className="inline-flex items-center gap-2 rounded-full border border-[#E2E8F0] bg-white px-4 py-1.5 text-[13px] font-medium text-[#0F172A] shadow-sm transition-all duration-150 hover:border-[#BBF7D0] hover:bg-[#DCFCE7]/40 hover:text-[#166534]"
              >
                <Icon className={`h-4 w-4 ${iconColor}`} />
                {text}
              </button>
            ))}
          </div>
        </form>

        {aiSearchError && (
          <div className="relative z-10 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs text-red-700">
            {aiSearchError}
          </div>
        )}

        {aiSearchResult && (
          <div
            data-testid="ai-search-banner"
            className="relative z-10 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[#BBF7D0] bg-white px-4 py-2.5 text-xs text-[#166534] shadow-sm"
          >
            <div className="space-y-1">
              <p className="font-semibold">
                AI Interpretation:{' '}
                <span className="font-normal text-[#0F172A]">{aiSearchResult.explanation}</span>
              </p>
              <div className="flex flex-wrap gap-1.5">
                {aiSearchResult.interpreted_filters.status && (
                  <span className="rounded-full bg-[#DCFCE7] px-2.5 py-0.5 font-medium text-[#166534]">
                    Status: {aiSearchResult.interpreted_filters.status}
                  </span>
                )}
                {aiSearchResult.interpreted_filters.priority && (
                  <span className="rounded-full bg-[#DCFCE7] px-2.5 py-0.5 font-medium text-[#166534]">
                    Priority: {aiSearchResult.interpreted_filters.priority}
                  </span>
                )}
                {aiSearchResult.interpreted_filters.assigned_to && (
                  <span className="rounded-full bg-[#DCFCE7] px-2.5 py-0.5 font-medium text-[#166534]">
                    Assignee: {aiSearchResult.interpreted_filters.assigned_to}
                  </span>
                )}
                {aiSearchResult.interpreted_filters.overdue && (
                  <span className="rounded-full bg-red-50 px-2.5 py-0.5 font-medium text-red-700">
                    Overdue Only
                  </span>
                )}
                {aiSearchResult.interpreted_filters.sort_by && (
                  <span className="rounded-full bg-slate-100 px-2.5 py-0.5 font-medium text-slate-700">
                    Sort: {aiSearchResult.interpreted_filters.sort_by}
                  </span>
                )}
                {aiSearchResult.fallback && (
                  <span className="rounded-full bg-amber-100 px-2.5 py-0.5 font-medium text-amber-800">
                    Fallback filter ({aiSearchResult.warning})
                  </span>
                )}
              </div>
            </div>
            <button
              type="button"
              onClick={() => {
                setNlQuery('');
                onClearAISearch();
              }}
              className="inline-flex items-center gap-1 rounded-lg border border-[#BBF7D0] bg-[#DCFCE7]/50 px-2.5 py-1 text-xs font-medium text-[#166534] transition hover:bg-[#DCFCE7]"
            >
              <X className="h-3.5 w-3.5" />
              Clear AI Search
            </button>
          </div>
        )}
      </section>

      {/* Unified Priority + Filters + Table Card */}
      <section className="overflow-hidden rounded-2xl border border-[#E2E8F0] bg-white shadow-sm">
        {/* Top Row: By Priority Pills & Sort Controls */}
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[#E2E8F0] px-5 py-3.5">
          <div className="flex flex-wrap items-center gap-2">
            <span className="mr-1 text-xs font-semibold uppercase tracking-wider text-[#475569]">
              By Priority
            </span>
            <button
              type="button"
              onClick={() => onFilterChange({ priority: '', overdue: undefined, page: 1 })}
              className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-[13px] font-semibold transition-all duration-150 ${
                !filter.priority
                  ? 'border-[#BBF7D0] bg-[#DCFCE7] text-[#166534]'
                  : 'border-[#E2E8F0] bg-white text-[#475569] hover:border-[#BBF7D0] hover:text-[#166534]'
              }`}
            >
              <span className="h-2 w-2 rounded-full bg-[#16A34A]" />
              All <span className="font-bold">{stats?.total_tasks ?? 0}</span>
            </button>
            {PRIORITIES.map((priority) => {
              const active = filter.priority === priority;
              return (
                <button
                  key={priority}
                  type="button"
                  onClick={() =>
                    onFilterChange({
                      priority: active ? '' : priority,
                      overdue: undefined,
                      page: 1,
                    })
                  }
                  className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-[13px] font-medium transition-all duration-150 ${
                    active
                      ? 'border-[#BBF7D0] bg-[#DCFCE7] text-[#166534]'
                      : 'border-[#E2E8F0] bg-white text-[#475569] hover:border-[#BBF7D0] hover:text-[#0F172A]'
                  }`}
                >
                  <span className={`h-2 w-2 rounded-full ${priorityDotColor[priority]}`} />
                  {priority}{' '}
                  <span className="font-semibold text-[#0F172A]">
                    {stats?.by_priority?.[priority] ?? 0}
                  </span>
                </button>
              );
            })}
          </div>

          <div className="flex items-center gap-2">
            <div className="relative inline-flex items-center">
              <select
                aria-label="Sort tasks by"
                value={filter.sort_by ?? 'created_at'}
                onChange={(e) => onFilterChange({ sort_by: e.target.value as SortBy, page: 1 })}
                className="min-h-[38px] cursor-pointer appearance-none rounded-xl border border-[#E2E8F0] bg-white py-1.5 pl-3.5 pr-8 text-[13px] font-medium text-[#0F172A] transition-all duration-150 hover:border-[#BBF7D0] focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
              >
                <option value="created_at">Created Date</option>
                <option value="due_date">Due Date</option>
                <option value="urgency">Urgency</option>
              </select>
              <ChevronDown className="pointer-events-none absolute right-2.5 h-3.5 w-3.5 text-[#475569]" />
            </div>
            <div className="relative inline-flex items-center">
              <ArrowUpDown className="pointer-events-none absolute left-3 h-3.5 w-3.5 text-[#475569]" />
              <select
                aria-label="Sort order"
                value={filter.sort_order ?? 'desc'}
                onChange={(e) => onFilterChange({ sort_order: e.target.value as SortOrder, page: 1 })}
                className="min-h-[38px] cursor-pointer appearance-none rounded-xl border border-[#E2E8F0] bg-white py-1.5 pl-8 pr-8 text-[13px] font-medium text-[#0F172A] transition-all duration-150 hover:border-[#BBF7D0] focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
              >
                <option value="desc">Desc</option>
                <option value="asc">Asc</option>
              </select>
              <ChevronDown className="pointer-events-none absolute right-2.5 h-3.5 w-3.5 text-[#475569]" />
            </div>
          </div>
        </div>

        {/* Second Row: Structured Search & Filters */}
        <div className="flex flex-wrap items-center justify-between gap-2.5 border-b border-[#E2E8F0] bg-[#F6FAF7]/50 px-5 py-3">
          <div className="relative min-w-[220px] flex-1 sm:max-w-md">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-[#475569]" />
            <input
              type="text"
              aria-label="Search tasks by title or description"
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              placeholder="Search title or description..."
              className="min-h-[38px] w-full rounded-xl border border-[#E2E8F0] bg-white py-1.5 pl-9 pr-3 text-sm text-[#0F172A] transition-all duration-150 placeholder:text-[#475569]/70 focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
            />
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <div className="relative w-full sm:w-48">
              <Users className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[#475569]" />
              <input
                type="text"
                list="assignee-filter-list"
                aria-label="Filter by assignee"
                value={assigneeInput}
                onChange={(e) => setAssigneeInput(e.target.value)}
                placeholder="Filter assignee..."
                className="min-h-[38px] w-full rounded-xl border border-[#E2E8F0] bg-white py-1.5 pl-8 pr-3 text-[13px] font-medium text-[#0F172A] transition-all duration-150 placeholder:text-[#475569]/70 focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
              />
              {users.length > 0 && (
                <datalist id="assignee-filter-list">
                  {users.map((u) => (
                    <option key={u.id} value={u.name} />
                  ))}
                </datalist>
              )}
            </div>

            <div className="relative inline-flex items-center">
              <select
                aria-label="Filter by status"
                value={filter.status ?? ''}
                onChange={(e) => onFilterChange({ status: e.target.value, page: 1 })}
                className="min-h-[38px] cursor-pointer appearance-none rounded-xl border border-[#E2E8F0] bg-white py-1.5 pl-3.5 pr-8 text-[13px] font-medium text-[#0F172A] transition-all duration-150 hover:border-[#BBF7D0] focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
              >
                <option value="">All Statuses</option>
                {STATUSES.map((s) => (
                  <option key={s} value={s}>
                    {s}
                  </option>
                ))}
              </select>
              <ChevronDown className="pointer-events-none absolute right-2.5 h-3.5 w-3.5 text-[#475569]" />
            </div>

            <div className="relative inline-flex items-center">
              <select
                aria-label="Filter by priority"
                value={filter.priority ?? ''}
                onChange={(e) => onFilterChange({ priority: e.target.value, page: 1 })}
                className="min-h-[38px] cursor-pointer appearance-none rounded-xl border border-[#E2E8F0] bg-white py-1.5 pl-3.5 pr-8 text-[13px] font-medium text-[#0F172A] transition-all duration-150 hover:border-[#BBF7D0] focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
              >
                <option value="">All Priorities</option>
                {PRIORITIES.map((p) => (
                  <option key={p} value={p}>
                    {p}
                  </option>
                ))}
              </select>
              <ChevronDown className="pointer-events-none absolute right-2.5 h-3.5 w-3.5 text-[#475569]" />
            </div>

            {hasActiveFilters && (
              <button
                type="button"
                onClick={() => {
                  setSearchInput('');
                  setAssigneeInput('');
                  onResetFilters();
                }}
                className="rounded-lg px-2.5 py-1.5 text-xs font-medium text-[#166534] underline decoration-[#BBF7D0] underline-offset-4 transition hover:bg-[#DCFCE7]/50"
              >
                Reset
              </button>
            )}
          </div>
        </div>

        {/* Table Content */}
        {children}
      </section>
    </div>
  );
}
