import { useEffect, useState } from 'react';
import { Card, Table, Statistic, Row, Col, Button, Typography } from 'antd';
import { useNavigate, useParams } from 'react-router-dom';
import { getHomework, getHomeworkStats } from '../../api/teacher';

export default function TeacherHomeworkStatsPage() {
  const { id } = useParams();
  const homeworkId = Number(id);
  const navigate = useNavigate();
  const [title, setTitle] = useState('');
  const [loading, setLoading] = useState(true);
  const [stats, setStats] = useState<Awaited<ReturnType<typeof getHomeworkStats>> | null>(null);

  useEffect(() => {
    if (!homeworkId) return;
    Promise.all([getHomework(homeworkId), getHomeworkStats(homeworkId)])
      .then(([hw, s]) => {
        setTitle(hw.title);
        setStats(s);
      })
      .finally(() => setLoading(false));
  }, [homeworkId]);

  const qStats = (stats?.questionStats as {
    questionNo: number;
    correctRate: number;
    averageScore: number;
    mainErrorType?: string | null;
    knowledgePoints?: string;
  }[]) ?? [];

  return (
    <div>
      <Button style={{ marginBottom: 16 }} onClick={() => navigate('/teacher/homeworks')}>
        返回作业列表
      </Button>
      <Typography.Title level={4}>作业统计 · {title}</Typography.Title>
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={6}>
          <Card loading={loading}>
            <Statistic title="提交人数" value={stats?.submittedCount ?? 0} suffix={`/ ${stats?.studentCount ?? 0}`} />
          </Card>
        </Col>
        <Col span={6}>
          <Card loading={loading}>
            <Statistic title="平均分" value={stats?.averageScore ?? 0} precision={1} />
          </Card>
        </Col>
        <Col span={6}>
          <Card loading={loading}>
            <Statistic title="最高分" value={stats?.maxScore ?? 0} />
          </Card>
        </Col>
        <Col span={6}>
          <Card loading={loading}>
            <Statistic
              title="订正率"
              value={((stats?.correctionRate as number) ?? 0) * 100}
              precision={0}
              suffix="%"
            />
          </Card>
        </Col>
      </Row>
      <Card title="各题表现" loading={loading}>
        <Table
          rowKey="questionNo"
          dataSource={qStats}
          pagination={false}
          columns={[
            { title: '题号', dataIndex: 'questionNo', width: 70 },
            {
              title: '正确率',
              render: (_, r) => `${(r.correctRate * 100).toFixed(0)}%`,
            },
            {
              title: '平均分',
              render: (_, r) => r.averageScore.toFixed(1),
            },
            { title: '主要错因', dataIndex: 'mainErrorType', render: (v) => v || '—' },
            { title: '知识点', dataIndex: 'knowledgePoints' },
          ]}
        />
      </Card>
    </div>
  );
}