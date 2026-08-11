import http from './http';
import type { LoginResponse, User } from '../types';

export async function login(username: string, password: string) {
  const { data } = await http.post<LoginResponse>('/api/auth/login', {
    username,
    password,
  });
  return data;
}

export async function getMe() {
  const { data } = await http.get<User>('/api/auth/me');
  return data;
}