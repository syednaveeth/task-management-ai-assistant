export type Priority = 'Low' | 'Medium' | 'High' | 'Critical';
export type TaskStatus = 'Open' | 'In Progress' | 'Completed';
export type SortBy = 'created_at' | 'due_date' | 'urgency';
export type SortOrder = 'asc' | 'desc';

export const PRIORITIES: Priority[] = ['Low', 'Medium', 'High', 'Critical'];
export const STATUSES: TaskStatus[] = ['Open', 'In Progress', 'Completed'];

export interface User {
  id: string;
  name: string;
  email: string;
  role: string;
  created_at: string;
  updated_at: string;
}

export interface CreateUserInput {
  name: string;
  email: string;
  role?: string;
}

export interface Task {
  id: string;
  title: string;
  description: string;
  assigned_user_id?: string | null;
  assigned_to: string;
  priority: Priority;
  status: TaskStatus;
  due_date: string | null;
  created_at: string;
  updated_at: string;
}

export interface CreateTaskInput {
  title: string;
  description: string;
  assigned_user_id?: string | null;
  assigned_to: string;
  priority: Priority;
  status?: TaskStatus;
  due_date: string | null;
}

export interface UpdateTaskInput {
  title: string;
  description: string;
  assigned_user_id?: string | null;
  assigned_to: string;
  priority: Priority;
  status: TaskStatus;
  due_date: string | null;
}

export interface TaskFilter {
  search?: string;
  status?: string;
  priority?: string;
  assigned_to?: string;
  overdue?: boolean;
  sort_by?: SortBy;
  sort_order?: SortOrder;
  page?: number;
  page_size?: number;
}

export interface TaskListResult {
  items: Task[];
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
}

export interface DashboardStats {
  total_tasks: number;
  open_tasks: number;
  in_progress_tasks: number;
  completed_tasks: number;
  overdue_tasks: number;
  by_priority: Record<Priority, number>;
}

export interface AISuggestResponse {
  category: string;
  priority: Priority;
  complexity: 'Low' | 'Medium' | 'High';
  suggested_effort: string;
  suggested_due_days: number;
  suggested_due_date: string;
  reason: string;
  provider: string;
  fallback: boolean;
  warning?: string;
}

export interface AISummaryResponse {
  task_id: string;
  what_needs_to_be_done: string;
  why_it_is_required: string;
  important_activities: string[];
  expected_outcome: string;
  provider: string;
  fallback: boolean;
  warning?: string;
}

export interface AINLSearchResponse {
  query: string;
  interpreted_filters: TaskFilter;
  explanation: string;
  items: Task[];
  total_items: number;
  provider: string;
  fallback: boolean;
  warning?: string;
}
