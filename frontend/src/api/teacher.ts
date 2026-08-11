import http from './http';
import type { HomeworkQuestion, TeacherHomeworkItem, TeacherSubmissionAnswer } from '../types';

export async function listSubjects() {
  const { data } = await http.get<{
    items: { id: number; code: string; name: string; sortOrder: number }[];
  }>('/api/teacher/subjects');
  return data.items;
}

export async function getDashboard() {
  const { data } = await http.get<{
    pendingReviewSubmissions: number;
    pendingReviewAnswers: number;
    awaitingPublishCount: number;
    correctionsToView: number;
    recentHomeworks: {
      id: number;
      title: string;
      className: string;
      status: string;
      submittedCount: number;
      studentCount: number;
      needReviewCount: number;
    }[];
  }>('/api/teacher/dashboard');
  return data;
}

export async function listHomeworks(params?: { classId?: number; status?: string }) {
  const { data } = await http.get<{ items: TeacherHomeworkItem[] }>('/api/teacher/homeworks', {
    params,
  });
  return data.items;
}

export async function getHomework(id: number) {
  const { data } = await http.get<{
    id: number;
    title: string;
    subject: string;
    classId: number;
    description: string;
    status: string;
    deadline: string;
    questions: HomeworkQuestion[];
  }>(`/api/teacher/homeworks/${id}`);
  return data;
}

export async function listSubmissions(homeworkId: number) {
  const { data } = await http.get<{
    items: {
      submissionId: number;
      studentId: number;
      studentName: string;
      submitTime: string;
      status: string;
      totalScore: number;
      needReviewCount: number;
      teacherReviewed: boolean;
    }[];
  }>(`/api/teacher/homeworks/${homeworkId}/submissions`);
  return data.items;
}

export async function getSubmission(submissionId: number) {
  const { data } = await http.get<{
    submissionId: number;
    student: { id: number; realName: string };
    homework: { id: number; title: string };
    totalScore: number;
    status: string;
    sourceImageUrl?: string | null;
    answers: TeacherSubmissionAnswer[];
  }>(`/api/teacher/submissions/${submissionId}`);
  return data;
}

export async function reviewAnswer(
  answerId: number,
  body: {
    reviewStatus: 'teacher_confirmed' | 'teacher_modified';
    teacherScore?: number;
    teacherComment?: string;
  },
) {
  const { data } = await http.post(`/api/teacher/answers/${answerId}/review`, body);
  return data;
}

export async function publishResult(submissionId: number) {
  const { data } = await http.post<{ submissionId: number; status: string }>(
    `/api/teacher/submissions/${submissionId}/publish-result`,
    {},
  );
  return data;
}

export async function getHomeworkStats(homeworkId: number) {
  const { data } = await http.get(`/api/teacher/homeworks/${homeworkId}/stats`);
  return data;
}

export async function listClasses() {
  const { data } = await http.get<{
    items: { id: number; className: string; grade: string; studentCount: number }[];
  }>('/api/teacher/classes');
  return data.items;
}

export async function createClass(className: string, grade: string) {
  const { data } = await http.post<{ id: number; className: string; grade: string }>(
    '/api/teacher/classes',
    { className, grade },
  );
  return data;
}

export async function listStudents(params?: { classId?: number; grade?: string; keyword?: string }) {
  const { data } = await http.get<{
    items: {
      id: number;
      studentNo: string;
      realName: string;
      username: string;
      classId: number;
      className: string;
      grade: string;
    }[];
    total: number;
  }>('/api/teacher/students', { params });
  return data;
}

export async function listClassStudents(classId: number) {
  const { data } = await http.get<{
    items: { id: number; realName: string; username: string }[];
  }>(`/api/teacher/classes/${classId}/students`);
  return data.items;
}

export async function createHomework(body: {
  title: string;
  subject: string;
  classId: number;
  description?: string;
  deadline?: string;
  questions: {
    questionNo: number;
    questionType: string;
    questionContent: string;
    optionsJson?: Record<string, string>;
    standardAnswer?: string;
    answerAnalysis?: string;
    gradingRubric?: string;
    score: number;
    knowledgePoints?: string;
  }[];
}) {
  const { data } = await http.post<{ id: number; status: string }>('/api/teacher/homeworks', body);
  return data;
}

export async function publishHomework(homeworkId: number) {
  const { data } = await http.post<{ id: number; status: string }>(
    `/api/teacher/homeworks/${homeworkId}/publish`,
    {},
  );
  return data;
}

export async function getHomeworkCorrections(homeworkId: number) {
  const { data } = await http.get<{
    items: {
      studentId: number;
      studentName: string;
      wrongAnswerCount: number;
      correctedCount: number;
      stillWrongCount: number;
      lastCorrectedAt: string;
    }[];
  }>(`/api/teacher/homeworks/${homeworkId}/corrections`);
  return data.items;
}