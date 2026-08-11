import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import { AuthProvider, useAuth } from './context/AuthContext';
import { AppLayout, LoginRedirect } from './components/AppLayout';
import AdminTeachersPage from './pages/admin/AdminTeachersPage';
import LoginPage from './pages/LoginPage';
import TeacherDashboardPage from './pages/teacher/TeacherDashboardPage';
import TeacherHomeworkListPage from './pages/teacher/TeacherHomeworkListPage';
import TeacherHomeworkPreviewPage from './pages/teacher/TeacherHomeworkPreviewPage';
import TeacherSubmissionsPage from './pages/teacher/TeacherSubmissionsPage';
import TeacherReviewPage from './pages/teacher/TeacherReviewPage';
import TeacherClassesPage from './pages/teacher/TeacherClassesPage';
import TeacherClassDetailPage from './pages/teacher/TeacherClassDetailPage';
import TeacherStudentsPage from './pages/teacher/TeacherStudentsPage';
import TeacherCreateHomeworkPage from './pages/teacher/TeacherCreateHomeworkPage';
import TeacherSubjectsPage from './pages/teacher/TeacherSubjectsPage';
import TeacherHomeworkStatsPage from './pages/teacher/TeacherHomeworkStatsPage';
import TeacherHomeworkCorrectionsPage from './pages/teacher/TeacherHomeworkCorrectionsPage';
import StudentHomeworkListPage from './pages/student/StudentHomeworkListPage';
import StudentAnswerPage from './pages/student/StudentAnswerPage';
import StudentResultPage from './pages/student/StudentResultPage';
import StudentCorrectionsPage from './pages/student/StudentCorrectionsPage';
import StudentUploadHomeworkPage from './pages/student/StudentUploadHomeworkPage';
import { Spin } from 'antd';

function RequireAuth({
  role,
  children,
}: {
  role?: 'teacher' | 'student';
  children: React.ReactNode;
}) {
  const { user, loading } = useAuth();
  if (loading) {
    return <Spin size="large" style={{ display: 'block', margin: '120px auto' }} />;
  }
  if (!user) return <Navigate to="/login" replace />;
  if (role === 'teacher' && user.role !== 'teacher' && user.role !== 'admin') {
    return <Navigate to="/student" replace />;
  }
  if (role === 'student' && user.role !== 'student') {
    return <Navigate to="/teacher" replace />;
  }
  return <>{children}</>;
}

function AdminTeachersGuard({ children }: { children: React.ReactNode }) {
  const { user, loading } = useAuth();
  if (loading) return <Spin size="large" style={{ display: 'block', margin: '80px auto' }} />;
  if (user?.role !== 'admin') return <Navigate to="/teacher" replace />;
  return <>{children}</>;
}

function AppRoutes() {
  return (
    <Routes>
      <Route
        path="/login"
        element={
          <LoginRedirect>
            <LoginPage />
          </LoginRedirect>
        }
      />
      <Route
        path="/teacher"
        element={
          <RequireAuth role="teacher">
            <AppLayout role="teacher" />
          </RequireAuth>
        }
      >
        <Route index element={<TeacherDashboardPage />} />
        <Route
          path="teachers"
          element={
            <AdminTeachersGuard>
              <AdminTeachersPage />
            </AdminTeachersGuard>
          }
        />
        <Route path="classes" element={<TeacherClassesPage />} />
        <Route path="classes/:id" element={<TeacherClassDetailPage />} />
        <Route path="students" element={<TeacherStudentsPage />} />
        <Route path="homeworks" element={<TeacherHomeworkListPage />} />
        <Route path="subjects" element={<TeacherSubjectsPage />} />
        <Route path="homeworks/create" element={<TeacherCreateHomeworkPage />} />
        <Route path="homeworks/:id/preview" element={<TeacherHomeworkPreviewPage />} />
        <Route path="homeworks/:id/submissions" element={<TeacherSubmissionsPage />} />
        <Route path="homeworks/:id/stats" element={<TeacherHomeworkStatsPage />} />
        <Route path="homeworks/:id/corrections" element={<TeacherHomeworkCorrectionsPage />} />
        <Route path="submissions/:id/review" element={<TeacherReviewPage />} />
      </Route>
      <Route
        path="/student"
        element={
          <RequireAuth role="student">
            <AppLayout role="student" />
          </RequireAuth>
        }
      >
        <Route index element={<StudentHomeworkListPage />} />
        <Route path="homeworks/:id/answer" element={<StudentAnswerPage />} />
        <Route path="homeworks/:id/upload" element={<StudentUploadHomeworkPage />} />
        <Route path="submissions/:id/result" element={<StudentResultPage />} />
        <Route path="corrections" element={<StudentCorrectionsPage />} />
      </Route>
      <Route path="/" element={<Navigate to="/login" replace />} />
      <Route path="*" element={<Navigate to="/login" replace />} />
    </Routes>
  );
}

export default function App() {
  return (
    <ConfigProvider locale={zhCN}>
      <AuthProvider>
        <BrowserRouter>
          <AppRoutes />
        </BrowserRouter>
      </AuthProvider>
    </ConfigProvider>
  );
}