import { requestJSON } from './client';
import { CreateUserInput, User } from '../types/task';

interface UserListResponse {
  items: User[];
}

export async function fetchUsers(): Promise<User[]> {
  const resp = await requestJSON<UserListResponse>('/api/users');
  return resp.items ?? [];
}

export function createUser(input: CreateUserInput): Promise<User> {
  return requestJSON<User>('/api/users', {
    method: 'POST',
    body: JSON.stringify(input),
  });
}
