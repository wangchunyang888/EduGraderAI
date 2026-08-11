import { useEffect, useState } from 'react';
import { Card, Table, Tag, Button, Space, message } from 'antd';
import { Link, useNavigate } from 'react-router-dom';
import { listHomeworks, publishHomework } from '../../api/teacher';
import type { TeacherHomeworkItem } from '../../types';

export default function TeacherHomeworkListPage() {
  const [loading, setLoading] = useState(true);
  const [items, setItems] = useState<TeacherHomeworkItem[]>([]);
  const navigate = useNavigate();

  const load = () => {
    setLoading(true);
    listHomeworks()
      .then(setItems)
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
  }, []);

  const onPublish = async (id: number) => {
    await publishHomework(id);
    message.success('作业已发布');
    load();
  };

  return (
    <Card
      title="作业管理"
      extra={
        <Button type="primary" onClick={() => navigate('/teacher/homeworks/create')}>
          创建作业
        </Button>
      }
    >
      <Table
        loading={loading}
        rowKey="id"
        dataSource={items}
        columns={[
          {
            title: '标题',
            dataIndex: 'title',
            render: (title: string, r: TeacherHomeworkItem) => (
              <Link to={`/teacher/homeworks/${r.id}/preview`}>{title}</Link>
            ),
          },
          { title: '科目', dataIndex: 'subject', width: 80 },
          { title: '班级', dataIndex: 'className', width: 120 },
          {
            title: '状态',
            dataIndex: 'status',
            width: 90,
            render: (s: string) => (
              <Tag color={s === 'published' ? 'green' : 'default'}>{s}</Tag>
            ),
          },
          { title: '截止', dataIndex: 'deadline', width: 170 },
          {
            title: '提交',
            width: 90,
            render: (_, r) => `${r.submittedCount}/${r.studentCount}`,
          },
          { title: '待复核', dataIndex: 'needReviewCount', width: 80 },
          {
            title: '操作',
            width: 280,
            render: (_, r) => (
              <Space wrap size="small">
                {r.status === 'draft' && (
                  <Button type="link" size="small" onClick={() => onPublish(r.id)}>
                    发布
                  </Button>
                )}
                <Button
                  type="link"
                  size="small"
                  onClick={() => navigate(`/teacher/homeworks/${r.id}/submissions`)}
                >
                  提交
                </Button>
                <Button
                  type="link"
                  size="small"
                  onClick={() => navigate(`/teacher/homeworks/${r.id}/stats`)}
                >
                  统计
                </Button>
                <Button
                  type="link"
                  size="small"
                  onClick={() => navigate(`/teacher/homeworks/${r.id}/corrections`)}
                >
                  订正
                </Button>
              </Space>
            ),
          },
        ]}
      />
    </Card>
  );
}