import { Button, Card, Form, Input, Typography, Space, Tag } from 'antd';
import { UserOutlined, LockOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { message } from 'antd';

export default function LoginPage() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const [form] = Form.useForm();

  const onFinish = async (values: { username: string; password: string }) => {
    try {
      const user = await login(values.username, values.password);
      message.success(`欢迎，${user.realName || user.username}`);
      navigate(user.role === 'student' ? '/student' : '/teacher');
    } catch {
      /* http interceptor */
    }
  };

  const fillDemo = (role: 'teacher' | 'student') => {
    form.setFieldsValue({
      username: role === 'teacher' ? 'teacher001' : 'student001',
      password: '123456',
    });
  };

  return (
    <div
      style={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
        padding: 16,
      }}
    >
      <Card style={{ width: 400, maxWidth: '100%' }} title="AI 作业批改系统">
        <Typography.Paragraph type="secondary">
          教师布置 · AI 批改 · 学生订正 · 教师复核
        </Typography.Paragraph>
        <Form form={form} layout="vertical" onFinish={onFinish} initialValues={{ password: '123456' }}>
          <Form.Item name="username" label="账号" rules={[{ required: true }]}>
            <Input prefix={<UserOutlined />} placeholder="teacher001 / student001" />
          </Form.Item>
          <Form.Item name="password" label="密码" rules={[{ required: true }]}>
            <Input.Password prefix={<LockOutlined />} />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit" block size="large">
              登录
            </Button>
          </Form.Item>
        </Form>
        <Space wrap>
          <Typography.Text type="secondary">Demo：</Typography.Text>
          <Tag color="blue" style={{ cursor: 'pointer' }} onClick={() => fillDemo('teacher')}>
            教师
          </Tag>
          <Tag color="green" style={{ cursor: 'pointer' }} onClick={() => fillDemo('student')}>
            学生
          </Tag>
        </Space>
        <Typography.Paragraph type="secondary" style={{ marginTop: 12, marginBottom: 0, fontSize: 12 }}>
          教师账号：teacher001（管理员）、teacher002、teacher003，密码均为 123456
        </Typography.Paragraph>
      </Card>
    </div>
  );
}