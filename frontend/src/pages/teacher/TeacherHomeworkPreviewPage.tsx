import { useEffect, useState } from 'react';
import { Card, Typography, Space, Spin, Button, Tag, Descriptions } from 'antd';
import { useNavigate, useParams } from 'react-router-dom';
import { getHomework } from '../../api/teacher';
import type { HomeworkQuestion } from '../../types';
import { questionTypeLabel, AnswerEditor } from '../../utils/question';

export default function TeacherHomeworkPreviewPage() {
  const { id } = useParams();
  const homeworkId = Number(id);
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [title, setTitle] = useState('');
  const [subject, setSubject] = useState('');
  const [description, setDescription] = useState('');
  const [deadline, setDeadline] = useState('');
  const [status, setStatus] = useState('');
  const [questions, setQuestions] = useState<HomeworkQuestion[]>([]);

  useEffect(() => {
    if (!homeworkId) return;
    getHomework(homeworkId)
      .then((hw) => {
        setTitle(hw.title);
        setSubject(hw.subject);
        setDescription(hw.description);
        setDeadline(hw.deadline);
        setStatus(hw.status);
        setQuestions(hw.questions);
      })
      .finally(() => setLoading(false));
  }, [homeworkId]);

  if (loading) return <Spin size="large" style={{ display: 'block', margin: '80px auto' }} />;

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <Button onClick={() => navigate('/teacher/homeworks')}>返回作业列表</Button>

      <Card>
        <Typography.Title level={4} style={{ marginTop: 0 }}>
          {title}
        </Typography.Title>
        <Descriptions size="small" column={3}>
          <Descriptions.Item label="科目">{subject || '—'}</Descriptions.Item>
          <Descriptions.Item label="截止时间">{deadline || '—'}</Descriptions.Item>
          <Descriptions.Item label="状态">
            <Tag color={status === 'published' ? 'green' : 'default'}>{status}</Tag>
          </Descriptions.Item>
        </Descriptions>
        {description && (
          <Typography.Paragraph style={{ marginTop: 12, marginBottom: 0 }}>
            {description}
          </Typography.Paragraph>
        )}
        <Typography.Text type="secondary" style={{ display: 'block', marginTop: 12 }}>
          试卷预览（只读，与学生答题页题目一致，不含作答区）
        </Typography.Text>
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

          {(q.questionType === 'single_choice' ||
            q.questionType === 'true_false' ||
            q.questionType === 'fill_blank') && (
            <div style={{ marginBottom: 16, opacity: 0.85 }}>
              <AnswerEditor question={q} value="" onChange={() => {}} disabled />
            </div>
          )}

          {(q.questionType === 'short_answer' || q.questionType === 'essay') && (
            <Typography.Paragraph type="secondary" style={{ fontStyle: 'italic' }}>
              （学生在此题型作答区书写答案）
            </Typography.Paragraph>
          )}

          {q.standardAnswer && (
            <Typography.Paragraph>
              <strong>标准答案：</strong>
              <span style={{ color: '#389e0d' }}>{q.standardAnswer}</span>
            </Typography.Paragraph>
          )}
          {q.answerAnalysis && (
            <Typography.Paragraph type="secondary">
              <strong>解析：</strong>
              {q.answerAnalysis}
            </Typography.Paragraph>
          )}
          {q.gradingRubric && (
            <Typography.Paragraph type="secondary">
              <strong>评分规则：</strong>
              {q.gradingRubric}
            </Typography.Paragraph>
          )}
          {q.knowledgePoints && <Tag color="blue">{q.knowledgePoints}</Tag>}
        </Card>
      ))}
    </Space>
  );
}