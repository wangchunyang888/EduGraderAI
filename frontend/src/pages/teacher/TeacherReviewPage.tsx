import { useEffect, useState } from 'react';
import {
  Card,
  Tag,
  Typography,
  Space,
  Spin,
  Button,
  Modal,
  Input,
  InputNumber,
  Radio,
  message,
  Alert,
  Image,
} from 'antd';
import { useNavigate, useParams } from 'react-router-dom';
import { getSubmission, reviewAnswer, publishResult } from '../../api/teacher';
import type { TeacherSubmissionAnswer } from '../../types';

export default function TeacherReviewPage() {
  const { id } = useParams();
  const submissionId = Number(id);
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [publishing, setPublishing] = useState(false);
  const [studentName, setStudentName] = useState('');
  const [homeworkTitle, setHomeworkTitle] = useState('');
  const [status, setStatus] = useState('');
  const [totalScore, setTotalScore] = useState(0);
  const [answers, setAnswers] = useState<TeacherSubmissionAnswer[]>([]);
  const [reviewing, setReviewing] = useState<TeacherSubmissionAnswer | null>(null);
  const [reviewMode, setReviewMode] = useState<'teacher_confirmed' | 'teacher_modified'>(
    'teacher_confirmed',
  );
  const [teacherScore, setTeacherScore] = useState<number>(0);
  const [teacherComment, setTeacherComment] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [sourceImageUrl, setSourceImageUrl] = useState<string | null>(null);

  const load = () => {
    setLoading(true);
    getSubmission(submissionId)
      .then((data) => {
        setStudentName(data.student.realName);
        setHomeworkTitle(data.homework.title);
        setStatus(data.status);
        setTotalScore(data.totalScore);
        setAnswers(data.answers);
        setSourceImageUrl(data.sourceImageUrl ?? null);
      })
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    if (submissionId) load();
  }, [submissionId]);

  const needReviewCount = answers.filter((a) => a.reviewStatus === 'need_review').length;

  const openReview = (a: TeacherSubmissionAnswer) => {
    setReviewing(a);
    setReviewMode('teacher_confirmed');
    setTeacherScore(a.aiScore ?? a.finalScore ?? 0);
    setTeacherComment('');
  };

  const doReview = async () => {
    if (!reviewing) return;
    setSubmitting(true);
    try {
      await reviewAnswer(reviewing.answerId, {
        reviewStatus: reviewMode,
        teacherScore: reviewMode === 'teacher_modified' ? teacherScore : undefined,
        teacherComment: teacherComment || undefined,
      });
      message.success('复核已保存');
      setReviewing(null);
      load();
    } finally {
      setSubmitting(false);
    }
  };

  const doPublish = async () => {
    setPublishing(true);
    try {
      await publishResult(submissionId);
      message.success('成绩已发布给学生');
      load();
    } finally {
      setPublishing(false);
    }
  };

  if (loading) return <Spin size="large" style={{ display: 'block', margin: '80px auto' }} />;

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <Card>
        <Typography.Title level={4} style={{ marginTop: 0 }}>
          {homeworkTitle}
        </Typography.Title>
        <Space wrap>
          <span>学生：{studentName}</span>
          <Tag>状态：{status}</Tag>
          <span>总分：{totalScore}</span>
        </Space>
        {sourceImageUrl && (
          <div style={{ marginTop: 16 }}>
            <Typography.Text strong style={{ display: 'block', marginBottom: 8 }}>
              学生上传的作业原图
            </Typography.Text>
            <Image src={sourceImageUrl} alt="作业原图" style={{ maxWidth: 480, borderRadius: 8 }} />
          </div>
        )}
        {needReviewCount > 0 && (
          <Alert
            style={{ marginTop: 16 }}
            type="warning"
            showIcon
            message={`还有 ${needReviewCount} 道题待复核，全部处理后才能发布成绩。`}
          />
        )}
        {status !== 'published' && (
          <div style={{ marginTop: 16 }}>
            <Button
              type="primary"
              loading={publishing}
              disabled={needReviewCount > 0}
              onClick={doPublish}
            >
              发布成绩给学生
            </Button>
          </div>
        )}
      </Card>

      {answers.map((a) => (
        <Card
          key={a.answerId}
          title={
            <Space>
              <span>第 {a.questionNo} 题</span>
              <Tag color={a.reviewStatus === 'need_review' ? 'orange' : 'default'}>
                {a.reviewStatus}
              </Tag>
              <Tag>
                {a.finalScore}/{a.score} 分
              </Tag>
              {a.confidence != null && (
                <Typography.Text type="secondary">置信度 {(a.confidence * 100).toFixed(0)}%</Typography.Text>
              )}
            </Space>
          }
          extra={
            a.reviewStatus === 'need_review' ? (
              <Button type="primary" size="small" onClick={() => openReview(a)}>
                复核
              </Button>
            ) : null
          }
        >
          <Typography.Paragraph>{a.questionContent}</Typography.Paragraph>
          <Typography.Paragraph>
            <strong>学生答案：</strong>
            {a.studentAnswer || '（空）'}
          </Typography.Paragraph>
          <Typography.Paragraph type="secondary">
            <strong>标准答案：</strong>
            {a.standardAnswer}
          </Typography.Paragraph>
          {a.aiComment && (
            <Typography.Paragraph>
              <strong>AI 评语：</strong>
              {a.aiComment}
            </Typography.Paragraph>
          )}
        </Card>
      ))}

      <Button onClick={() => navigate(-1)}>返回</Button>

      <Modal
        title={`复核 · 第 ${reviewing?.questionNo} 题`}
        open={!!reviewing}
        onOk={doReview}
        confirmLoading={submitting}
        onCancel={() => setReviewing(null)}
        width={520}
      >
        <Radio.Group
          value={reviewMode}
          onChange={(e) => setReviewMode(e.target.value)}
          style={{ marginBottom: 16 }}
        >
          <Radio value="teacher_confirmed">确认 AI 评分</Radio>
          <Radio value="teacher_modified">修改分数</Radio>
        </Radio.Group>
        {reviewMode === 'teacher_modified' && (
          <div style={{ marginBottom: 16 }}>
            <Typography.Text>教师给分：</Typography.Text>
            <InputNumber
              min={0}
              max={reviewing?.score ?? 100}
              value={teacherScore}
              onChange={(v) => setTeacherScore(v ?? 0)}
              style={{ marginLeft: 8, width: 120 }}
            />
          </div>
        )}
        <Input.TextArea
          rows={3}
          placeholder="教师评语（可选）"
          value={teacherComment}
          onChange={(e) => setTeacherComment(e.target.value)}
        />
      </Modal>
    </Space>
  );
}