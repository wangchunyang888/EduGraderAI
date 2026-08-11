import { useEffect, useState, useCallback } from 'react';
import { Card, Table, Input, Button, Space, Tag, Modal, Form, Select, message, Drawer, Descriptions } from 'antd';
import { SearchOutlined, PlusOutlined } from '@ant-design/icons';
import { createTeacher, getTeacher, listTeachers } from '../../api/admin';

export default function AdminTeachersPage() {
  const [keyword, setKeyword] = useState('');
  const [searchInput, setSearchInput] = useState('');
  const [loading, setLoading] = useState(true);
  const [items, setItems] = useState<Awaited<ReturnType<typeof listTeachers>>['items']>([]);
  const [createOpen, setCreateOpen] = useState(false);
  const [form] = Form.useForm();
  const [detailOpen, setDetailOpen] = useState(false);
  const [detail, setDetail] = useState<Awaited<ReturnType<typeof getTeacher>> | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);

  const load = useCallback(() => {
    setLoading(true);
    listTeachers(keyword || undefined)
      .then((res) => setItems(res.items))
      .finally(() => setLoading(false));
  }, [keyword]);

  useEffect(() => {
    load();
  }, [load]);

  const onSearch = () => setKeyword(searchInput.trim());

  const onCreate = async () => {
    const v = await form.validateFields();
    await createTeacher(v);
    message.success('教师账号已创建');
    setCreateOpen(false);
    form.resetFields();
    load();
  };

  const openDetail = async (id: number) => {
    setDetailOpen(true);
    setDetailLoading(true);
    try {
      setDetail(await getTeacher(id));
    } finally {
      setDetailLoading(false);
    }
  };

  return (
    <>
      <Card
        title="教师管理"
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>
            新建教师
          </Button>
        }
      >
        <Space style={{ marginBottom: 16 }} wrap>
          <Input
            allowClear
            placeholder="按姓名或登录账号查询"
            style={{ width: 280 }}
            value={searchInput}
            onChange={(e) => setSearchInput(e.target.value)}
            onPressEnter={onSearch}
          />
          <Button icon={<SearchOutlined />} onClick={onSearch}>
            查询
          </Button>
        </Space>

        <Table
          rowKey="id"
          loading={loading}
          dataSource={items}
          pagination={{ pageSize: 10, showTotal: (t) => `共 ${t} 人` }}
          columns={[
            { title: '登录账号', dataIndex: 'username', width: 140 },
            { title: '姓名', dataIndex: 'realName', width: 120 },
            {
              title: '角色',
              dataIndex: 'role',
              width: 100,
              render: (r: string) => (
                <Tag color={r === 'admin' ? 'purple' : 'blue'}>{r === 'admin' ? '管理员' : '教师'}</Tag>
              ),
            },
            { title: '任教班级数', dataIndex: 'classCount', width: 110 },
            { title: '创建时间', dataIndex: 'createdAt', width: 170 },
            {
              title: '操作',
              width: 100,
              render: (_, r) => (
                <Button type="link" size="small" onClick={() => openDetail(r.id)}>
                  详情
                </Button>
              ),
            },
          ]}
        />
      </Card>

      <Modal
        title="新建教师"
        open={createOpen}
        onOk={onCreate}
        onCancel={() => setCreateOpen(false)}
        destroyOnClose
      >
        <Form form={form} layout="vertical" initialValues={{ role: 'teacher' }}>
          <Form.Item name="username" label="登录账号" rules={[{ required: true }]}>
            <Input placeholder="teacher002" />
          </Form.Item>
          <Form.Item name="realName" label="姓名" rules={[{ required: true }]}>
            <Input placeholder="李老师" />
          </Form.Item>
          <Form.Item name="password" label="初始密码" rules={[{ required: true, min: 6 }]}>
            <Input.Password placeholder="至少 6 位" />
          </Form.Item>
          <Form.Item name="role" label="角色">
            <Select
              options={[
                { value: 'teacher', label: '教师' },
                { value: 'admin', label: '管理员' },
              ]}
            />
          </Form.Item>
        </Form>
      </Modal>

      <Drawer
        title="教师详情"
        open={detailOpen}
        onClose={() => setDetailOpen(false)}
        width={480}
        loading={detailLoading}
      >
        {detail && (
          <>
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label="账号">{detail.username}</Descriptions.Item>
              <Descriptions.Item label="姓名">{detail.realName}</Descriptions.Item>
              <Descriptions.Item label="角色">{detail.role}</Descriptions.Item>
            </Descriptions>
            <Card title="任教班级" size="small" style={{ marginTop: 16 }}>
              <Table
                rowKey="id"
                dataSource={detail.classes}
                pagination={false}
                size="small"
                columns={[
                  { title: '班级', dataIndex: 'className' },
                  { title: '年级', dataIndex: 'grade', width: 80 },
                  { title: '学生数', dataIndex: 'studentCount', width: 80 },
                ]}
              />
            </Card>
          </>
        )}
      </Drawer>
    </>
  );
}