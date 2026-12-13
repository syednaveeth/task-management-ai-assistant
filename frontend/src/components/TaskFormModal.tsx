import { FormEvent, useEffect, useRef, useState } from 'react';
import { Check, ChevronDown, Plus, Search, Sparkles, X } from 'lucide-react';
import { suggestTask } from '../api/ai';
import { APIError } from '../api/client';
import { DatePicker } from './DatePicker';
import {
  AISuggestResponse,
  CreateTaskInput,
  CreateUserInput,
  PRIORITIES,
  Priority,
  STATUSES,
  Task,
  TaskStatus,
  UpdateTaskInput,
  User,
} from '../types/task';

interface TaskFormModalProps {
  open: boolean;
  initialTask: Task | null;
  users?: User[];
  onCreateUser?: (input: CreateUserInput) => Promise<User>;
  onClose: () => void;
  onSubmit: (payload: CreateTaskInput | UpdateTaskInput, existingId?: string) => Promise<void>;
}

export function TaskFormModal({
  open,
  initialTask,
  users = [],
  onCreateUser,
  onClose,
  onSubmit,
}: TaskFormModalProps) {
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [assignedUserId, setAssignedUserId] = useState('');
  const [priority, setPriority] = useState<Priority>('Medium');
  const [status, setStatus] = useState<TaskStatus>('Open');
  const [dueDate, setDueDate] = useState('');

  const [addingUser, setAddingUser] = useState(false);
  const [newUserName, setNewUserName] = useState('');
  const [newUserEmail, setNewUserEmail] = useState('');
  const [newUserRole, setNewUserRole] = useState('');
  const [userCreateError, setUserCreateError] = useState<string | null>(null);
  const [creatingUser, setCreatingUser] = useState(false);
  const [assigneeMenuOpen, setAssigneeMenuOpen] = useState(false);
  const [userSearch, setUserSearch] = useState('');
  const assigneeDropdownRef = useRef<HTMLDivElement>(null);

  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  const [suggestLoading, setSuggestLoading] = useState(false);
  const [suggestion, setSuggestion] = useState<AISuggestResponse | null>(null);
  const [suggestError, setSuggestError] = useState<string | null>(null);
  const [suggestionDecision, setSuggestionDecision] = useState<'pending' | 'accepted' | null>(null);

  useEffect(() => {
    if (!open) return;
    setTitle(initialTask?.title ?? '');
    setDescription(initialTask?.description ?? '');
    const matchedUserId =
      initialTask?.assigned_user_id ??
      users.find(
        (u) => u.name.trim().toLowerCase() === (initialTask?.assigned_to ?? '').trim().toLowerCase(),
      )?.id ??
      '';
    setAssignedUserId(matchedUserId);
    setPriority(initialTask?.priority ?? 'Medium');
    setStatus(initialTask?.status ?? 'Open');
    setDueDate(initialTask?.due_date ?? '');
    setAddingUser(false);
    setAssigneeMenuOpen(false);
    setUserSearch('');
    setNewUserName('');
    setNewUserEmail('');
    setNewUserRole('');
    setUserCreateError(null);
    setFormError(null);
    setFieldErrors({});
    setSuggestion(null);
    setSuggestError(null);
    setSuggestionDecision(null);
  }, [open, initialTask]);

  useEffect(() => {
    if (!open || assignedUserId || !initialTask?.assigned_to) return;
    const matched = users.find(
      (u) => u.name.trim().toLowerCase() === initialTask.assigned_to.trim().toLowerCase(),
    );
    if (matched) {
      setAssignedUserId(matched.id);
    }
  }, [open, initialTask, users, assignedUserId]);

  useEffect(() => {
    if (!assigneeMenuOpen) return;
    const handleOutsideClick = (event: MouseEvent) => {
      if (
        assigneeDropdownRef.current &&
        !assigneeDropdownRef.current.contains(event.target as Node)
      ) {
        setAssigneeMenuOpen(false);
      }
    };
    document.addEventListener('mousedown', handleOutsideClick);
    return () => document.removeEventListener('mousedown', handleOutsideClick);
  }, [assigneeMenuOpen]);

  if (!open) return null;

  const selectedAssignee = users.find((u) => u.id === assignedUserId);
  const normalizedUserSearch = userSearch.trim().toLowerCase();
  const filteredUsers = normalizedUserSearch
    ? users.filter(
        (u) =>
          u.name.toLowerCase().includes(normalizedUserSearch) ||
          (u.role ?? '').toLowerCase().includes(normalizedUserSearch) ||
          (u.email ?? '').toLowerCase().includes(normalizedUserSearch),
      )
    : users;

  const handleGenerateSuggestions = async () => {
    if (!title.trim()) {
      setFieldErrors((prev) => ({ ...prev, title: 'Enter a title before requesting AI suggestions.' }));
      return;
    }
    setSuggestLoading(true);
    setSuggestError(null);
    try {
      const resp = await suggestTask(title.trim(), description.trim());
      setSuggestion(resp);
      setSuggestionDecision('pending');
    } catch (err) {
      setSuggestError(err instanceof Error ? err.message : 'Failed to generate AI suggestions.');
    } finally {
      setSuggestLoading(false);
    }
  };

  // Explicit user confirmation updates only local draft state — never auto-saves.
  const handleAcceptSuggestion = () => {
    if (!suggestion) return;
    setPriority(suggestion.priority);
    if (suggestion.suggested_due_date) {
      setDueDate(suggestion.suggested_due_date);
    }
    setSuggestionDecision('accepted');
  };

  const handleRejectSuggestion = () => {
    setSuggestion(null);
    setSuggestionDecision(null);
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    const errors: Record<string, string> = {};
    if (!title.trim()) {
      errors.title = 'Title is required';
    }
    if (Object.keys(errors).length > 0) {
      setFieldErrors(errors);
      return;
    }

    setSubmitting(true);
    setFormError(null);
    setFieldErrors({});

    try {
      const selectedUser = users.find((u) => u.id === assignedUserId);
      const payload: UpdateTaskInput = {
        title: title.trim(),
        description: description.trim(),
        assigned_user_id: assignedUserId ? assignedUserId : null,
        assigned_to: selectedUser ? selectedUser.name : '',
        priority,
        status,
        due_date: dueDate ? dueDate : null,
      };
      await onSubmit(payload, initialTask?.id);
      onClose();
    } catch (err) {
      if (err instanceof APIError) {
        setFormError(err.message);
        setFieldErrors(err.details);
      } else {
        setFormError(err instanceof Error ? err.message : 'Failed to save task.');
      }
    } finally {
      setSubmitting(false);
    }
  };

  const handleAddUser = async () => {
    if (!onCreateUser) return;
    const trimmedName = newUserName.trim();
    const trimmedEmail = newUserEmail.trim();
    if (!trimmedEmail) {
      setUserCreateError('Email is required');
      return;
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmedEmail)) {
      setUserCreateError('Please enter a valid email address');
      return;
    }
    if (!trimmedName) {
      setUserCreateError('User name is required');
      return;
    }
    setCreatingUser(true);
    setUserCreateError(null);
    try {
      const created = await onCreateUser({
        name: trimmedName,
        email: trimmedEmail,
        role: newUserRole.trim(),
      });
      setAssignedUserId(created.id);
      setAddingUser(false);
      setNewUserName('');
      setNewUserEmail('');
      setNewUserRole('');
    } catch (err) {
      if (err instanceof APIError && Object.keys(err.details).length > 0) {
        setUserCreateError(Object.values(err.details).join(', '));
      } else {
        setUserCreateError(err instanceof Error ? err.message : 'Failed to create user.');
      }
    } finally {
      setCreatingUser(false);
    }
  };

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="task-modal-title"
      className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4"
    >
      <div className="max-h-[92vh] w-full max-w-xl overflow-y-auto rounded-2xl bg-white p-6 shadow-xl">
        <div className="flex items-center justify-between border-b border-slate-100 pb-3">
          <h2 id="task-modal-title" className="text-lg font-semibold text-slate-900">
            {initialTask ? 'Edit Task' : 'Create Task'}
          </h2>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close modal"
            className="rounded-lg p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-600"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        <form onSubmit={handleSubmit} noValidate className="mt-4 space-y-4">
          {formError && (
            <div className="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
              {formError}
            </div>
          )}

          <div>
            <label htmlFor="task-title" className="block text-sm font-medium text-slate-700">
              Title <span className="text-red-500">*</span>
            </label>
            <input
              id="task-title"
              type="text"
              value={title}
              onChange={(e) => {
                setTitle(e.target.value);
                if (fieldErrors.title) setFieldErrors((prev) => ({ ...prev, title: '' }));
              }}
              placeholder="e.g., Improve API response time"
              className="mt-1 w-full rounded-xl border border-[#E2E8F0] px-3 py-2 text-sm text-[#0F172A] transition focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
            />
            {fieldErrors.title && <p className="mt-1 text-xs text-red-600">{fieldErrors.title}</p>}
          </div>

          <div>
            <div className="flex items-center justify-between">
              <label htmlFor="task-description" className="block text-sm font-medium text-slate-700">
                Description
              </label>
              <button
                type="button"
                onClick={handleGenerateSuggestions}
                disabled={suggestLoading}
                className="inline-flex items-center gap-1.5 rounded-lg border border-[#BBF7D0] bg-[#DCFCE7]/70 px-2.5 py-1 text-xs font-semibold text-[#166534] transition hover:bg-[#DCFCE7] disabled:opacity-50"
              >
                <Sparkles className="h-3.5 w-3.5" />
                {suggestLoading ? 'Analyzing...' : 'Get AI Suggestions'}
              </button>
            </div>
            <textarea
              id="task-description"
              rows={3}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Describe the context, symptoms, or acceptance criteria..."
              className="mt-1 w-full rounded-xl border border-[#E2E8F0] px-3 py-2 text-sm text-[#0F172A] transition focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
            />
            {fieldErrors.description && (
              <p className="mt-1 text-xs text-red-600">{fieldErrors.description}</p>
            )}
          </div>

          {suggestError && (
            <div className="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">
              {suggestError}
            </div>
          )}

          {/* Non-auto-saving AI Suggestion Review Card */}
          {suggestion && (
            <div
              data-testid="ai-suggestion-card"
              className="space-y-3 rounded-2xl border border-[#BBF7D0] bg-gradient-to-br from-[#F0FDF4] via-[#F6FAF7] to-white p-4 shadow-sm"
            >
              <div className="flex items-center justify-between gap-2">
                <span className="inline-flex items-center gap-1.5 rounded-full border border-[#BBF7D0] bg-white px-3 py-1 text-xs font-semibold text-[#166534] shadow-xs">
                  <Sparkles className="h-3.5 w-3.5 text-[#16A34A]" />
                  AI Task Suggestions (Review before saving)
                </span>
                {suggestion.fallback && (
                  <span className="rounded-full bg-amber-100 px-2.5 py-0.5 text-[11px] font-semibold text-amber-800">
                    Fallback
                  </span>
                )}
              </div>

              <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
                <div className="rounded-xl border border-[#E2E8F0] bg-white px-3 py-2.5 shadow-xs">
                  <span className="block text-[11px] font-semibold uppercase tracking-wider text-[#475569]">
                    Category
                  </span>
                  <span className="mt-0.5 block text-sm font-semibold text-[#0F172A]">
                    {suggestion.category}
                  </span>
                </div>
                <div className="rounded-xl border border-[#E2E8F0] bg-white px-3 py-2.5 shadow-xs">
                  <span className="block text-[11px] font-semibold uppercase tracking-wider text-[#475569]">
                    Priority
                  </span>
                  <span className="mt-0.5 block text-sm font-semibold text-[#0F172A]">
                    {suggestion.priority}
                  </span>
                </div>
                <div className="rounded-xl border border-[#E2E8F0] bg-white px-3 py-2.5 shadow-xs">
                  <span className="block text-[11px] font-semibold uppercase tracking-wider text-[#475569]">
                    Complexity
                  </span>
                  <span className="mt-0.5 block text-sm font-semibold text-[#0F172A]">
                    {suggestion.complexity}
                  </span>
                </div>
                <div className="rounded-xl border border-[#E2E8F0] bg-white px-3 py-2.5 shadow-xs">
                  <span className="block text-[11px] font-semibold uppercase tracking-wider text-[#475569]">
                    Effort
                  </span>
                  <span className="mt-0.5 block text-sm font-semibold text-[#0F172A]">
                    {suggestion.suggested_effort}
                  </span>
                </div>
              </div>

              <div className="rounded-xl border border-[#E2E8F0] bg-white/90 px-3.5 py-2.5 text-[13px] leading-relaxed text-[#475569]">
                <span className="font-semibold text-[#0F172A]">Reasoning:</span> {suggestion.reason}
              </div>

              {suggestion.warning && (
                <p className="text-xs font-medium text-amber-800">{suggestion.warning}</p>
              )}

              <div className="flex items-center justify-end gap-2.5 pt-0.5">
                {suggestionDecision === 'accepted' ? (
                  <span className="inline-flex items-center gap-1.5 rounded-full bg-[#DCFCE7] px-3 py-1 text-xs font-semibold text-[#166534]">
                    <Check className="h-3.5 w-3.5 text-[#16A34A]" />
                    Applied to form draft (click Save/Create to persist)
                  </span>
                ) : (
                  <>
                    <button
                      type="button"
                      onClick={handleRejectSuggestion}
                      className="min-h-[36px] rounded-xl border border-[#E2E8F0] bg-white px-3.5 py-1.5 text-xs font-semibold text-[#475569] transition hover:border-slate-300 hover:bg-slate-50 hover:text-[#0F172A]"
                    >
                      Reject
                    </button>
                    <button
                      type="button"
                      onClick={handleAcceptSuggestion}
                      className="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl bg-[#16A34A] px-4 py-1.5 text-xs font-semibold text-white shadow-sm transition hover:bg-[#15803D]"
                    >
                      <Check className="h-3.5 w-3.5" />
                      Accept Suggestions
                    </button>
                  </>
                )}
              </div>
            </div>
          )}

          <div ref={assigneeDropdownRef} className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <div className="flex items-center justify-between">
                <label htmlFor="task-assignee" className="block text-sm font-medium text-slate-700">
                  Assigned To
                </label>
                {onCreateUser && (
                  <button
                    type="button"
                    onClick={() => {
                      setAddingUser((prev) => !prev);
                      setUserCreateError(null);
                    }}
                    className="inline-flex items-center gap-1 text-xs font-semibold text-[#16A34A] hover:text-[#15803D]"
                  >
                    <Plus className="h-3.5 w-3.5" />
                    {addingUser ? 'Close' : 'Add User'}
                  </button>
                )}
              </div>
              <div className="relative mt-1">
                <button
                  id="task-assignee"
                  type="button"
                  aria-haspopup="listbox"
                  aria-expanded={assigneeMenuOpen}
                  aria-label="Assigned To"
                  onClick={() => setAssigneeMenuOpen((prev) => !prev)}
                  className="flex w-full items-center justify-between rounded-xl border border-[#E2E8F0] bg-white py-2 pl-3 pr-2.5 text-left text-sm text-[#0F172A] transition focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
                >
                  <span className={selectedAssignee ? 'font-medium text-[#0F172A]' : 'text-[#475569]'}>
                    {selectedAssignee
                      ? `${selectedAssignee.name}${selectedAssignee.role ? ` (${selectedAssignee.role})` : ''}`
                      : 'Unassigned'}
                  </span>
                  <ChevronDown
                    className={`h-4 w-4 shrink-0 text-[#475569] transition-transform duration-150 ${
                      assigneeMenuOpen ? 'rotate-180' : ''
                    }`}
                  />
                </button>
              </div>
              {fieldErrors.assigned_user_id && (
                <p className="mt-1 text-xs text-red-600">{fieldErrors.assigned_user_id}</p>
              )}
            </div>

            <div>
              <label htmlFor="task-due-date" className="block text-sm font-medium text-slate-700">
                Due Date
              </label>
              <DatePicker
                id="task-due-date"
                value={dueDate}
                onOpenChange={(isOpen) => {
                  if (isOpen) setAssigneeMenuOpen(false);
                }}
                onChange={(next) => {
                  setDueDate(next);
                  if (fieldErrors.due_date) setFieldErrors((prev) => ({ ...prev, due_date: '' }));
                }}
              />
              {fieldErrors.due_date && (
                <p className="mt-1 text-xs text-red-600">{fieldErrors.due_date}</p>
              )}
            </div>

            {assigneeMenuOpen && (
              <div className="sm:col-span-2 overflow-hidden rounded-xl border border-[#BBF7D0] bg-white shadow-sm">
                <div className="border-b border-[#E2E8F0] bg-[#F6FAF7] p-2">
                  <div className="relative">
                    <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[#475569]" />
                    <input
                      type="text"
                      aria-label="Search user"
                      value={userSearch}
                      onChange={(e) => setUserSearch(e.target.value)}
                      placeholder="Search user by name or role..."
                      autoFocus
                      className="w-full rounded-lg border border-[#E2E8F0] bg-white py-1.5 pl-8 pr-2.5 text-xs text-[#0F172A] placeholder:text-[#475569]/70 focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/20"
                    />
                  </div>
                </div>

                <ul
                  role="listbox"
                  aria-label="Assignable users"
                  className="grid max-h-44 grid-cols-1 gap-1 overflow-y-auto p-1.5 text-sm sm:grid-cols-2"
                >
                  <li
                    role="option"
                    aria-selected={assignedUserId === ''}
                    onClick={() => {
                      setAssignedUserId('');
                      setAssigneeMenuOpen(false);
                      setUserSearch('');
                    }}
                    className={`flex cursor-pointer items-center justify-between rounded-lg px-3 py-2 text-xs transition ${
                      assignedUserId === ''
                        ? 'bg-[#DCFCE7]/70 font-semibold text-[#166534]'
                        : 'text-[#475569] hover:bg-[#F6FAF7]'
                    }`}
                  >
                    <span>Unassigned</span>
                    {assignedUserId === '' && <Check className="h-3.5 w-3.5 text-[#16A34A]" />}
                  </li>

                  {filteredUsers.map((u) => {
                    const selected = u.id === assignedUserId;
                    return (
                      <li
                        key={u.id}
                        role="option"
                        aria-selected={selected}
                        onClick={() => {
                          setAssignedUserId(u.id);
                          setAssigneeMenuOpen(false);
                          setUserSearch('');
                          if (fieldErrors.assigned_user_id) {
                            setFieldErrors((prev) => ({ ...prev, assigned_user_id: '' }));
                          }
                        }}
                        className={`flex cursor-pointer items-center justify-between rounded-lg px-3 py-2 text-xs transition ${
                          selected
                            ? 'bg-[#DCFCE7]/70 font-semibold text-[#166534]'
                            : 'text-[#0F172A] hover:bg-[#F6FAF7]'
                        }`}
                      >
                        <span className="truncate">
                          <span className="font-medium">
                            {u.name}
                            {u.role && <span className="ml-1 font-normal text-[#475569]">({u.role})</span>}
                          </span>
                          {u.email && (
                            <span className="block truncate text-[11px] font-normal text-[#475569]">
                              {u.email}
                            </span>
                          )}
                        </span>
                        {selected && <Check className="h-3.5 w-3.5 shrink-0 text-[#16A34A]" />}
                      </li>
                    );
                  })}

                  {filteredUsers.length === 0 && (
                    <li className="col-span-full px-3 py-2.5 text-center text-xs text-[#475569]">
                      No users match "{userSearch}"
                    </li>
                  )}
                </ul>
              </div>
            )}
          </div>

          {addingUser && onCreateUser && (
            <div className="space-y-2.5 rounded-xl border border-[#BBF7D0] bg-[#F6FAF7] p-3.5 text-xs">
              <p className="font-semibold text-[#166534]">Add New Team Member</p>
              <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
                <input
                  type="email"
                  aria-label="New user email"
                  value={newUserEmail}
                  onChange={(e) => setNewUserEmail(e.target.value)}
                  placeholder="Email *"
                  className="rounded-lg border border-[#E2E8F0] bg-white px-2.5 py-1.5 text-sm text-[#0F172A] focus:border-[#16A34A] focus:outline-none"
                />
                <input
                  type="text"
                  aria-label="New user name"
                  value={newUserName}
                  onChange={(e) => setNewUserName(e.target.value)}
                  placeholder="Name *"
                  className="rounded-lg border border-[#E2E8F0] bg-white px-2.5 py-1.5 text-sm text-[#0F172A] focus:border-[#16A34A] focus:outline-none"
                />
                <input
                  type="text"
                  aria-label="New user role"
                  value={newUserRole}
                  onChange={(e) => setNewUserRole(e.target.value)}
                  placeholder="Role (e.g., Engineer)"
                  className="rounded-lg border border-[#E2E8F0] bg-white px-2.5 py-1.5 text-sm text-[#0F172A] focus:border-[#16A34A] focus:outline-none"
                />
              </div>
              {userCreateError && <p className="font-medium text-red-600">{userCreateError}</p>}
              <div className="flex justify-end">
                <button
                  type="button"
                  onClick={handleAddUser}
                  disabled={creatingUser}
                  className="rounded-lg bg-[#16A34A] px-3 py-1.5 text-xs font-semibold text-white transition hover:bg-[#15803D] disabled:opacity-50"
                >
                  {creatingUser ? 'Saving...' : 'Save User'}
                </button>
              </div>
            </div>
          )}

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">

            <div>
              <label htmlFor="task-priority" className="block text-sm font-medium text-slate-700">
                Priority
              </label>
              <select
                id="task-priority"
                value={priority}
                onChange={(e) => setPriority(e.target.value as Priority)}
                className="mt-1 w-full rounded-xl border border-[#E2E8F0] bg-white px-3 py-2 text-sm text-[#0F172A] transition focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
              >
                {PRIORITIES.map((p) => (
                  <option key={p} value={p}>
                    {p}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label htmlFor="task-status" className="block text-sm font-medium text-slate-700">
                Status
              </label>
              <select
                id="task-status"
                value={status}
                onChange={(e) => setStatus(e.target.value as TaskStatus)}
                className="mt-1 w-full rounded-xl border border-[#E2E8F0] bg-white px-3 py-2 text-sm text-[#0F172A] transition focus:border-[#16A34A] focus:outline-none focus:ring-2 focus:ring-green-500/30"
              >
                {STATUSES.map((s) => (
                  <option key={s} value={s}>
                    {s}
                  </option>
                ))}
              </select>
            </div>
          </div>

          <div className="flex items-center justify-end gap-2 border-t border-slate-100 pt-4">
            <button
              type="button"
              onClick={onClose}
              className="rounded-xl border border-[#E2E8F0] px-4 py-2 text-sm font-medium text-[#0F172A] transition hover:bg-slate-50"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={submitting}
              className="rounded-xl bg-[#16A34A] px-4 py-2 text-sm font-semibold text-white shadow-sm transition hover:bg-[#15803D] disabled:opacity-50"
            >
              {submitting ? 'Saving...' : initialTask ? 'Save Changes' : 'Create Task'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
