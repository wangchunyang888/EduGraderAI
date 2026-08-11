import { useEffect, useState } from 'react';
import { Card, Button, Typography, Space, Spin, message } from 'antd';
import { useNavigate, useParams } from 'react-router-dom';
import { getHomework, submitHomework } from '../../api/student';
import type { HomeworkQuestion } from '../../types';
import { AnswerEditor, questionTypeLabel } from '../../utils/question';

export default function StudentAnswerPage() {
  const { id } = useParams();
  const homeworkId = Number(id);
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [questions, setQuestions] = useState<HomeworkQuestion[]>([]);
  const [answers, setAnswers] = useState<Record<number, string>>({});

  useEffect(() => {
    if (!homeworkId) return;
    getHomework(homeworkId)
      .then((hw) => {
        setTitle(hw.title);
        setDescription(hw.description);
        setQuestions(hw.questions);
        const init: Record<number, string> = {};
        hw.questions.forEach((q) => {
          init[q.id] = '';
        });
        setAnswers(init);
      })
      .finally(() => setLoading(false));
  }, [homeworkId]);

  const setAnswer = (questionId: number, value: string) => {
    setAnswers((prev) => ({ ...prev, [questionId]: value }));
  };

  const onSubmit = async () => {
    for (const q of questions) {
      if (!answers[q.id]?.trim() && q.questionType !== 'essay') {
        message.warning(`请完成第 ${q.questionNo} 题`);
        return;
      }
    }
    setSubmitting(true);
    try {
      const payload = questions.map((q) => ({
        questionId: q.id,
        studentAnswer: answers[q.id] ?? '',
      }));
      const res = await submitHomework(homeworkId, payload);
      message.success('提交成功，正在批改…');
      navigate(`/student/submissions/${res.submissionId}/result`);
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) return <Spin size="large" style={{ display: 'block', margin: '80px auto' }} />;

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <Card>
        <Typography.Title level={4}>{title}</Typography.Title>
        {description && <Typography.Paragraph>{description}</Typography.Paragraph>}
      </Card>
      {questions.map((q) => (
        <Card
          key={q.id}
          title={
            <Space>
              <span>第 {q.questionNo} 题</span>
              <Typography.Text type="secondary">{questionTypeLabel(q.questionType)}</Typography.Text>
              <Typography.Text type="secondary">({q.score} 分)</Typography.Text>
            </Space>
          }
        >
          <Typography.Paragraph style={{ whiteSpace: 'pre-wrap' }}>{q.questionContent}</Typography.Paragraph>
          <AnswerEditor question={q} value={answers[q.id] ?? ''} onChange={(v) => setAnswer(q.id, v)} />
        </Card>
      ))}
      <Card>
        <Button type="primary" size="large" loading={submitting} onClick={onSubmit}>
          提交作业
        </Button>
        <Button style={{ marginLeft: 12 }} onClick={() => navigate(`/student/homeworks/${homeworkId}/upload`)}>
          上传图片交作业
        </Button>
        <Button style={{ marginLeft: 12 }} onClick={() => navigate('/student')}>
          返回列表
        </Button>
      </Card>
    </Space>
  );
}