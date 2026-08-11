import http from './http';

export async function uploadFile(
  file: File,
  relatedType: string,
  relatedId: number,
) {
  const form = new FormData();
  form.append('file', file);
  form.append('relatedType', relatedType);
  form.append('relatedId', String(relatedId));
  const { data } = await http.post<{
    fileId: number;
    fileUrl: string;
    ocrStatus: string;
  }>('/api/files/upload', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
  return data;
}