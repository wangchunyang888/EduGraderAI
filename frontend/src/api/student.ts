import http from './http';
import type { HomeworkQuestion, StudentHomeworkItem, SubmissionAnswerResult } from '../types';

export async function listHomeworks() {
  const { data } = await http.get<{ items: StudentHomeworkItem[] }>('/api/student/homeworks');
  return data.items;
}

export async function getHomework(id: number) {
  const { data } = await http.get<{
    id: number;
    title: string;
    subject: string;
    description: string;
    deadline: string;
    questions: HomeworkQuestion[];
  }>(`/api/student/homeworks/${id}`);
  return data;
}

export async function submitHomework(
  homeworkId: number,
  answers: { questionId: number; studentAnswer: string }[],
) {
  const { data } = await http.post<{ submissionId: number; status: string }>(
    `/api/student/homeworks/${homeworkId}/submit`,
    { answers },
  );
  return data;
}

export async function getSubmissionResult(submissionId: number) {
  const { data } = await http.get<{
    submissionId: number;
    status: string;
    totalScore: number;
    answers: SubmissionAnswerResult[];
  }>(`/api/student/submissions/${submissionId}/result`);
  return data;
}

export async function submitCorrection(answerId: number, correctedAnswer: string) {
  const { data } = await http.post<{
    correctionId: number;
    status: string;
    isCorrect: boolean | null;
    correctedScore: number;
    aiFeedback: string;
  }>(`/api/student/answers/${answerId}/corrections`, { correctedAnswer });
  return data;
}

export interface RecognitionItem {
  questionNo: number;
  questionId: number;
  recognizedAnswer: string;
  confidence: number;
  status: string;
}

export async function recognizeHomeworkImage(fileId: number, homeworkId: number) {
  const { data } = await http.post<{
    fileId: number;
    ocrStatus: string;
    provider: string;
    confidence: number;
    items: RecognitionItem[];
    mock?: boolean;
  }>('/api/ai/qwen/recognize-homework-image', { fileId, homeworkId });
  return data;
}

export async function submitByRecognition(
  homeworkId: number,
  body: {
    fileId: number;
    answers: {
      questionId: number;
      studentAnswer: string;
      source?: string;
      recognitionConfidence?: number;
    }[];
  },
) {
  const { data } = await http.post<{ submissionId: number; status: string }>(
    `/api/student/homeworks/${homeworkId}/submit-by-recognition`,
    body,
  );
  return data;
}

export async function listCorrections() {
  const { data } = await http.get<{
    items: {
      correctionId: number;
      answerId: number;
      homeworkTitle: string;
      questionNo: number;
      attemptNo: number;
      correctedAnswer: string;
      isCorrect: boolean | null;
      aiFeedback: string;
      createdAt: string;
    }[];
  }>('/api/student/corrections');
  return data.items;
}