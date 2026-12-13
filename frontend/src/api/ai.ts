import { AINLSearchResponse, AISuggestResponse, AISummaryResponse } from '../types/task';
import { requestJSON } from './client';

export function suggestTask(title: string, description: string): Promise<AISuggestResponse> {
  return requestJSON<AISuggestResponse>('/api/ai/suggest', {
    method: 'POST',
    body: JSON.stringify({ title, description }),
  });
}

export function summarizeTask(taskId: string): Promise<AISummaryResponse> {
  return requestJSON<AISummaryResponse>(`/api/tasks/${taskId}/ai-summary`, {
    method: 'POST',
  });
}

export function searchTasksWithAI(query: string): Promise<AINLSearchResponse> {
  return requestJSON<AINLSearchResponse>('/api/ai/search', {
    method: 'POST',
    body: JSON.stringify({ query }),
  });
}
