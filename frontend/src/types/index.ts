export type UserRole = 'teacher' | 'student' | 'admin';

export interface User {
  id: number;
  username: string;
  realName: string;
  role: UserRole;
  avatar?: string;
}

export interface LoginResponse {
  token: string;
  user: User;
}

export interface HomeworkQuestion {
  id: number;
  questionNo: number;
  questionType: string;
  questionContent: string;
  optionsJson?: Record<string, string> | null;
  score: number;
  standardAnswer?: string;
  answerAnalysis?: string;
  gradingRubric?: string;
  knowledgePoints?: string;
}

export interface StudentHomeworkItem {
  homeworkId: number;
  title: string;
  subject: string;
  className: string;
  deadline: string;
  status: 'todo' | 'grading' | 'graded' | 'need_correction' | 'done' | string;
  submissionId?: number | null;
  totalScore?: number | null;
}

export interface TeacherHomeworkItem {
  id: number;
  title: string;
  subject: string;
  classId: number;
  className: string;
  status: string;
  deadline: string;
  submittedCount: number;
  studentCount: number;
  needReviewCount: number;
}

export interface SubmissionAnswerResult {
  answerId: number;
  questionNo: number;
  questionType: string;
  questionContent: string;
  studentAnswer: string;
  standardAnswer?: string;
  finalScore: number;
  score: number;
  isCorrect: boolean | null;
  finalComment: string;
  errorType?: string | null;
  knowledgePoints?: string;
  canCorrect?: boolean;
  reviewStatus?: string;
  confidence?: number;
  aiScore?: number;
}

export interface TeacherSubmissionAnswer extends SubmissionAnswerResult {
  aiComment?: string;
  teacherScore?: number | null;
  teacherComment?: string;
}