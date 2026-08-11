import { useEffect, useState } from 'react';
import { Card, Tag, Typography, Space, Spin, Button, List, Modal, Input, message } from 'antd';
import { CheckCircleOutlined, CloseCircleOutlined } from '@ant-design/icons';
import { useNavigate, useParams } from 'react-router-dom';
import { getSubmissionResult, submitCorrection } from '../../api/student';
import type { SubmissionAnswerResult } from '../../types';

export default function StudentResultPage() {
  const { id } = useParams();
  const submissionId = Number(id);
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [status, setStatus] = useState('');
  const [totalScore, setTotalScore] = useState(0);
  const [answers, setAnswers] = useState<SubmissionAnswerResult[]>([]);
  const [correcting, setCorrecting] = useState<SubmissionAnswerResult | null>(null);
  const [correctText, setCorrectText] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const load = () => {
    setLoading(true);
    getSubmissionResult(submissionId)
      .then((data) => {
        setStatus(data.status);
        setTotalScore(data.totalScore);
        setAnswers(data.answers);
      })
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    if (submissionId) load();
  }, [submissionId]);

  const openCorrect = (a: SubmissionAnswerResult) => {
    setCorrecting(a);
    setCorrectText('');
  };

  const doCorrect = async () => {
    if (!correcting || !correctText.trim()) {
      message.warning('请输入订正答案');
      return;
    }
    setSubmitting(true);
    try {
      const res = await submitCorrection(correcting.answerId, correctText.trim());
      message.success(res.isCorrect ? '订正正确！' : '已提交订正，请查看反馈');
      setCorrecting(null);
      load();
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) return <Spin size="large" style={{ display: 'block', margin: '80px auto' }} />;

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <Card>
        <Space align="center" size="large">
          <Typography.Title level={3} style={{ margin: 0 }}>
            总分：{totalScore}
          </Typography.Title>
          <Tag color={status === 'published' ? 'green' : 'processing'}>{status}</Tag>
        </Space>
        {status !== 'published' && (
          <Typography.Paragraph type="secondary" style={{ marginTop: 8 }}>
            教师发布成绩后，可对错题进行订正。
          </Typography.Paragraph>
        )}
      </Card>

      <List
        dataSource={answers}
        renderItem={(a) => (
          <Card
            style={{ marginBottom: 16 }}
            title={
              <Space>
                {a.isCorrect ? (
                  <CheckCircleOutlined style={{ color: '#52c41a' }} />
                ) : (
                  <CloseCircleOutlined style={{ color: '#ff4d4f' }} />
                )}
                <span>第 {a.questionNo} 题</span>
                <Tag>
                  {a.finalScore}/{a.score} 分
                </Tag>
              </Space>
            }
            extra={
              a.canCorrect ? (
                <Button type="primary" size="small" onClick={() => openCorrect(a)}>
                  订正
                </Button>
              ) : null
            }
          >
            <Typography.Paragraph>
              <strong>题目：</strong>
              {a.questionContent}
            </Typography.Paragraph>
            <Typography.Paragraph>
              <strong>你的答案：</strong>
              {a.studentAnswer || '（空）'}
            </Typography.Paragraph>
            {a.standardAnswer && status === 'published' && (
              <Typography.Paragraph type="secondary">
                <strong>参考答案：</strong>
                {a.standardAnswer}
              </Typography.Paragraph>
            )}
            {a.finalComment && (
              <Typography.Paragraph>
                <strong>评语：</strong>
                {a.finalComment}
              </Typography.Paragraph>
            )}
            {a.knowledgePoints && (
              <Tag color="blue">建议复习：{a.knowledgePoints}</Tag>
            )}
          </Card>
        )}
      />

      <Button onClick={() => navigate('/student')}>返回作业列表</Button>

      <Modal
        title={`订正 · 第 ${correcting?.questionNo} 题`}
        open={!!correcting}
        onOk={doCorrect}
        confirmLoading={submitting}
        onCancel={() => setCorrecting(null)}
      >
        <Input.TextArea
          rows={4}
          value={correctText}
          onChange={(e) => setCorrectText(e.target.value)}
          placeholder="输入订正后的答案"
        />
      </Modal>
    </Space>
  );
}