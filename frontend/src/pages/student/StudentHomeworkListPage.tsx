import { useEffect, useState } from 'react';
import { Card, Table, Tag, Button, Typography, Space } from 'antd';
import { useNavigate } from 'react-router-dom';
import { listHomeworks } from '../../api/student';
import type { StudentHomeworkItem } from '../../types';
import { studentStatusTag } from '../../utils/question';

export default function StudentHomeworkListPage() {
  const [loading, setLoading] = useState(true);
  const [items, setItems] = useState<StudentHomeworkItem[]>([]);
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

  const columns = [
    { title: '作业', dataIndex: 'title', key: 'title' },
    { title: '科目', dataIndex: 'subject', width: 80 },
    { title: '班级', dataIndex: 'className', width: 120 },
    { title: '截止时间', dataIndex: 'deadline', width: 170 },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (s: string) => {
        const t = studentStatusTag(s);
        return <Tag color={t.color}>{t.text}</Tag>;
      },
    },
    {
      title: '得分',
      width: 80,
      render: (_: unknown, r: StudentHomeworkItem) =>
        r.totalScore != null ? r.totalScore : '—',
    },
    {
      title: '操作',
      width: 280,
      render: (_: unknown, r: StudentHomeworkItem) => {
        if (r.status === 'todo') {
          return (
            <Space wrap size="small">
              <Button type="primary" size="small" onClick={() => navigate(`/student/homeworks/${r.homeworkId}/answer`)}>
                在线答题
              </Button>
              <Button size="small" onClick={() => navigate(`/student/homeworks/${r.homeworkId}/upload`)}>
                上传图片
              </Button>
            </Space>
          );
        }
        if (r.submissionId) {
          return (
            <Button size="small" onClick={() => navigate(`/student/submissions/${r.submissionId}/result`)}>
              查看结果
            </Button>
          );
        }
        return null;
      },
    },
  ];

  return (
    <Card title="我的作业">
      <Typography.Paragraph type="secondary">
        支持在线答题，或上传纸质作业图片（千问识别后确认提交）。
      </Typography.Paragraph>
      <Table rowKey="homeworkId" loading={loading} dataSource={items} columns={columns} pagination={false} />
    </Card>
  );
}