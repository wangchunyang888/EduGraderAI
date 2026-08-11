import { Layout, Menu, Typography, Space } from 'antd';
import {
  BookOutlined,
  DashboardOutlined,
  TeamOutlined,
  UserOutlined,
  EditOutlined,
  ReadOutlined,
} from '@ant-design/icons';
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { HeaderWorkflow } from './HeaderWorkflow';
import { HeaderUserMenu } from './HeaderUserMenu';

const { Header, Content, Sider } = Layout;

export function AppLayout({ role }: { role: 'teacher' | 'student' }) {
  const { user } = useAuth();
  const location = useLocation();

  const teacherItems = [
    { key: '/teacher', icon: <DashboardOutlined />, label: <Link to="/teacher">工作台</Link> },
    { key: '/teacher/homeworks', icon: <BookOutlined />, label: <Link to="/teacher/homeworks">作业管理</Link> },
    ...(user?.role === 'admin'
      ? [
          {
            key: '/teacher/teachers',
            icon: <UserOutlined />,
            label: <Link to="/teacher/teachers">教师管理</Link>,
          },
        ]
      : []),
    { key: '/teacher/classes', icon: <TeamOutlined />, label: <Link to="/teacher/classes">班级管理</Link> },
    { key: '/teacher/students', icon: <UserOutlined />, label: <Link to="/teacher/students">学生管理</Link> },
    {
      key: '/teacher/subjects',
      icon: <ReadOutlined />,
      label: <Link to="/teacher/subjects">课程定义</Link>,
    },
  ];

  const studentItems = [
    { key: '/student', icon: <BookOutlined />, label: <Link to="/student">我的作业</Link> },
    { key: '/student/corrections', icon: <EditOutlined />, label: <Link to="/student/corrections">订正记录</Link> },
  ];

  const items = role === 'teacher' ? teacherItems : studentItems;
  const path = location.pathname;
  const selected =
    [...items]
      .sort((a, b) => b.key.length - a.key.length)
      .find((i) => path === i.key || path.startsWith(`${i.key}/`))?.key || items[0].key;

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          background: '#001529',
          padding: '0 16px 0 24px',
          height: 'auto',
          minHeight: 64,
          lineHeight: 'normal',
          gap: 12,
        }}
      >
        <Typography.Title
          level={4}
          style={{ color: '#fff', margin: 0, flexShrink: 0, whiteSpace: 'nowrap' }}
        >
          EduGraderAI 作业批改子系统
        </Typography.Title>
        <Space style={{ flexShrink: 0, alignItems: 'center' }} size="middle">
          <HeaderWorkflow />
          <HeaderUserMenu />
        </Space>
      </Header>
      <Layout>
        <Sider width={200} theme="light" breakpoint="lg" collapsedWidth={0}>
          <Menu mode="inline" selectedKeys={[selected]} items={items} style={{ height: '100%' }} />
        </Sider>
        <Content style={{ padding: 24, background: '#f5f5f5' }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
}

export function LoginRedirect({ children }: { children: React.ReactNode }) {
  const { user, loading } = useAuth();
  const navigate = useNavigate();
  if (loading) return null;
  if (user) {
    const dest = user.role === 'student' ? '/student' : '/teacher';
    navigate(dest, {
      replace: true,
    });
    return null;
  }
  return <>{children}</>;
}