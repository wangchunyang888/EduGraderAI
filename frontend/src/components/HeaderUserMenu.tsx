import { Avatar, Dropdown, Space, Typography } from 'antd';
import { DownOutlined, LogoutOutlined, SwapOutlined } from '@ant-design/icons';
import { useAuth } from '../context/AuthContext';

const DEFAULT_AVATAR = '/default-avatar.svg';

export function HeaderUserMenu() {
  const { user, logout } = useAuth();
  const displayName = user?.realName || user?.username || '用户';

  const roleLabel =
    user?.role === 'admin'
      ? '管理员'
      : user?.role === 'teacher'
        ? '教师'
        : user?.role === 'student'
          ? '学生'
          : '';

  return (
    <Dropdown
      trigger={['click']}
      menu={{
        items: [
          {
            key: 'info',
            label: (
              <div style={{ padding: '4px 0', minWidth: 160 }}>
                <Typography.Text strong>{displayName}</Typography.Text>
                <br />
                <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                  {user?.username}
                  {roleLabel ? ` · ${roleLabel}` : ''}
                </Typography.Text>
              </div>
            ),
            disabled: true,
          },
          { type: 'divider' },
          {
            key: 'switch',
            icon: <SwapOutlined />,
            label: '切换账号',
            onClick: logout,
          },
          {
            key: 'logout',
            icon: <LogoutOutlined />,
            label: '退出登录',
            onClick: logout,
          },
        ],
      }}
    >
      <Space
        style={{
          cursor: 'pointer',
          padding: '4px 8px',
          borderRadius: 8,
          transition: 'background 0.2s',
        }}
        className="header-user-trigger"
        onMouseEnter={(e) => {
          (e.currentTarget as HTMLElement).style.background = 'rgba(255,255,255,0.08)';
        }}
        onMouseLeave={(e) => {
          (e.currentTarget as HTMLElement).style.background = 'transparent';
        }}
      >
        <Avatar src={user?.avatar || DEFAULT_AVATAR} size={36} alt={displayName} />
        <span style={{ color: 'rgba(255,255,255,0.92)', maxWidth: 96, overflow: 'hidden', textOverflow: 'ellipsis' }}>
          {displayName}
        </span>
        <DownOutlined style={{ color: 'rgba(255,255,255,0.65)', fontSize: 10 }} />
      </Space>
    </Dropdown>
  );
}