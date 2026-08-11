import { useEffect, useState } from 'react';
import { Card, Table, Button, Modal, Form, Input, message } from 'antd';
import { useNavigate } from 'react-router-dom';
import { createClass, listClasses } from '../../api/teacher';

export default function TeacherClassesPage() {
  const [loading, setLoading] = useState(true);
  const [items, setItems] = useState<Awaited<ReturnType<typeof listClasses>>>([]);
  const [open, setOpen] = useState(false);
  const [form] = Form.useForm();
  const navigate = useNavigate();

  const load = () => {
    setLoading(true);
    listClasses()
      .then(setItems)
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
  }, []);

  const onCreate = async () => {
    const v = await form.validateFields();
    await createClass(v.className, v.grade || '');
    message.success('班级已创建');
    setOpen(false);
    form.resetFields();
    load();
  };

  return (
    <Card
      title="班级管理"
      extra={
        <Button type="primary" onClick={() => setOpen(true)}>
          新建班级
        </Button>
      }
    >
      <Table
        loading={loading}
        rowKey="id"
        dataSource={items}
        columns={[
          { title: '班级名称', dataIndex: 'className' },
          { title: '年级', dataIndex: 'grade', width: 100 },
          { title: '学生人数', dataIndex: 'studentCount', width: 100 },
          {
            title: '操作',
            width: 120,
            render: (_, r) => (
              <Button type="link" onClick={() => navigate(`/teacher/classes/${r.id}`)}>
                学生名单
              </Button>
            ),
          },
        ]}
      />
      <Modal title="新建班级" open={open} onOk={onCreate} onCancel={() => setOpen(false)}>
        <Form form={form} layout="vertical">
          <Form.Item name="className" label="班级名称" rules={[{ required: true }]}>
            <Input placeholder="五年级一班" />
          </Form.Item>
          <Form.Item name="grade" label="年级">
            <Input placeholder="五年级" />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
}