import { useEffect, useState } from 'react';
import { Card, Col, Row, Statistic, Table, Button, Typography } from 'antd';
import { useNavigate } from 'react-router-dom';
import { getDashboard } from '../../api/teacher';

export default function TeacherDashboardPage() {
  const [loading, setLoading] = useState(true);
  const [data, setData] = useState<Awaited<ReturnType<typeof getDashboard>> | null>(null);
  const navigate = useNavigate();

  useEffect(() => {
    getDashboard()
      .then(setData)
      .finally(() => setLoading(false));
  }, []);

  return (
    <div>
      <Typography.Title level={4}>教师工作台</Typography.Title>
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col xs={12} sm={6}>
          <Card loading={loading}>
            <Statistic title="待复核提交" value={data?.pendingReviewSubmissions ?? 0} />
          </Card>
        </Col>
        <Col xs={12} sm={6}>
          <Card loading={loading}>
            <Statistic title="待复核题目" value={data?.pendingReviewAnswers ?? 0} />
          </Card>
        </Col>
        <Col xs={12} sm={6}>
          <Card loading={loading}>
            <Statistic title="待发布成绩" value={data?.awaitingPublishCount ?? 0} />
          </Card>
        </Col>
        <Col xs={12} sm={6}>
          <Card loading={loading}>
            <Statistic title="学生订正记录" value={data?.correctionsToView ?? 0} />
          </Card>
        </Col>
      </Row>
      <Card title="最近作业" loading={loading}>
        <Table
          rowKey="id"
          dataSource={data?.recentHomeworks ?? []}
          pagination={false}
          columns={[
            { title: '作业', dataIndex: 'title' },
            { title: '班级', dataIndex: 'className' },
            {
              title: '提交',
              render: (_, r) => `${r.submittedCount}/${r.studentCount}`,
            },
            { title: '待复核题', dataIndex: 'needReviewCount' },
            {
              title: '操作',
              render: (_, r) => (
                <Button
                  type="link"
                  onClick={() => navigate(`/teacher/homeworks/${r.id}/submissions`)}
                >
                  查看提交
                </Button>
              ),
            },
          ]}
        />
      </Card>
    </div>
  );
}