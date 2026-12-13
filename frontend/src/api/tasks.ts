import {
  CreateTaskInput,
  DashboardStats,
  Task,
  TaskFilter,
  TaskListResult,
  TaskStatus,
  UpdateTaskInput,
} from '../types/task';
import { requestJSON } from './client';

export function fetchDashboard(): Promise<DashboardStats> {
  return requestJSON<DashboardStats>('/api/dashboard');
}

export function fetchTasks(filter: TaskFilter = {}): Promise<TaskListResult> {
  const params = new URLSearchParams();
  if (filter.search) params.set('search', filter.search);
  if (filter.status) params.set('status', filter.status);
  if (filter.priority) params.set('priority', filter.priority);
  if (filter.assigned_to) params.set('assigned_to', filter.assigned_to);
  if (filter.overdue !== undefined) params.set('overdue', String(filter.overdue));
  if (filter.sort_by) params.set('sort_by', filter.sort_by);
  if (filter.sort_order) params.set('sort_order', filter.sort_order);
  if (filter.page) params.set('page', String(filter.page));
  if (filter.page_size) params.set('page_size', String(filter.page_size));

  const qs = params.toString();
  return requestJSON<TaskListResult>(`/api/tasks${qs ? `?${qs}` : ''}`);
}

export function fetchTask(id: string): Promise<Task> {
  return requestJSON<Task>(`/api/tasks/${id}`);
}

export function createTask(input: CreateTaskInput): Promise<Task> {
  return requestJSON<Task>('/api/tasks', {
    method: 'POST',
    body: JSON.stringify(input),
  });
}

export function updateTask(id: string, input: UpdateTaskInput): Promise<Task> {
  return requestJSON<Task>(`/api/tasks/${id}`, {
    method: 'PUT',
    body: JSON.stringify(input),
  });
}

export function updateTaskStatus(id: string, status: TaskStatus): Promise<Task> {
  return requestJSON<Task>(`/api/tasks/${id}/status`, {
    method: 'PATCH',
    body: JSON.stringify({ status }),
  });
}

export function assignTask(id: string, assignedTo: string): Promise<Task> {
  return requestJSON<Task>(`/api/tasks/${id}/assign`, {
    method: 'PATCH',
    body: JSON.stringify({ assigned_to: assignedTo }),
  });
}

export function deleteTask(id: string): Promise<void> {
  return requestJSON<void>(`/api/tasks/${id}`, {
    method: 'DELETE',
  });
}
