import { useEffect, useState } from 'react';
import { Card, Table, Button, Typography } from 'antd';
import { useNavigate, useParams } from 'react-router-dom';
import { getHomework, getHomeworkCorrections } from '../../api/teacher';

export default function TeacherHomeworkCorrectionsPage() {
  const { id } = useParams();
  const homeworkId = Number(id);
  const navigate = useNavigate();
  const [title, setTitle] = useState('');
  const [loading, setLoading] = useState(true);
  const [items, setItems] = useState<Awaited<ReturnType<typeof getHomeworkCorrections>>>([]);

  useEffect(() => {
    if (!homeworkId) return;
    Promise.all([getHomework(homeworkId), getHomeworkCorrections(homeworkId)])
      .then(([hw, list]) => {
        setTitle(hw.title);
        setItems(list);
      })
      .finally(() => setLoading(false));
  }, [homeworkId]);

  return (
    <Card
      title={`订正情况 · ${title}`}
      extra={<Button onClick={() => navigate('/teacher/homeworks')}>返回</Button>}
    >
      <Typography.Paragraph type="secondary">
        统计每位学生的错题数、已订正题数及最近一次订正时间。
      </Typography.Paragraph>
      <Table
        loading={loading}
        rowKey="studentId"
        dataSource={items}
        columns={[
          { title: '学生', dataIndex: 'studentName' },
          { title: '错题数', dataIndex: 'wrongAnswerCount', width: 90 },
          { title: '已订正', dataIndex: 'correctedCount', width: 90 },
          { title: '仍未订正', dataIndex: 'stillWrongCount', width: 100 },
          { title: '最近订正', dataIndex: 'lastCorrectedAt', width: 180 },
        ]}
      />
    </Card>
  );
}