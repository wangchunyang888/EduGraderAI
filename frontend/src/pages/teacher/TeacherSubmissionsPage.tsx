import { useEffect, useState } from 'react';
import { Card, Table, Tag, Button, Typography } from 'antd';
import { useNavigate, useParams } from 'react-router-dom';
import { listSubmissions } from '../../api/teacher';

export default function TeacherSubmissionsPage() {
  const { id } = useParams();
  const homeworkId = Number(id);
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [items, setItems] = useState<Awaited<ReturnType<typeof listSubmissions>>>([]);

  useEffect(() => {
    if (!homeworkId) return;
    listSubmissions(homeworkId)
      .then(setItems)
      .finally(() => setLoading(false));
  }, [homeworkId]);

  return (
    <Card
      title="作业提交列表"
      extra={
        <Button onClick={() => navigate('/teacher/homeworks')}>返回作业列表</Button>
      }
    >
      <Typography.Paragraph type="secondary">作业 ID：{homeworkId}</Typography.Paragraph>
      <Table
        loading={loading}
        rowKey="submissionId"
        dataSource={items}
        columns={[
          { title: '学生', dataIndex: 'studentName' },
          { title: '提交时间', dataIndex: 'submitTime', width: 170 },
          {
            title: '状态',
            dataIndex: 'status',
            width: 110,
            render: (s: string) => <Tag>{s}</Tag>,
          },
          { title: '总分', dataIndex: 'totalScore', width: 80 },
          { title: '待复核', dataIndex: 'needReviewCount', width: 80 },
          {
            title: '操作',
            width: 120,
            render: (_, r) => (
              <Button
                type="primary"
                size="small"
                onClick={() => navigate(`/teacher/submissions/${r.submissionId}/review`)}
              >
                复核
              </Button>
            ),
          },
        ]}
      />
    </Card>
  );
}