import http from './http';

export async function listTeachers(keyword?: string) {
  const { data } = await http.get<{
    items: {
      id: number;
      username: string;
      realName: string;
      role: string;
      classCount: number;
      createdAt: string;
    }[];
    total: number;
  }>('/api/admin/teachers', { params: keyword ? { keyword } : {} });
  return data;
}

export async function createTeacher(body: {
  username: string;
  password: string;
  realName: string;
  role?: 'teacher' | 'admin';
}) {
  const { data } = await http.post('/api/admin/teachers', body);
  return data;
}

export async function getTeacher(id: number) {
  const { data } = await http.get<{
    id: number;
    username: string;
    realName: string;
    role: string;
    classes: { id: number; className: string; grade: string; studentCount: number }[];
  }>(`/api/admin/teachers/${id}`);
  return data;
}