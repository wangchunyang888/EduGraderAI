import { useEffect, useState } from 'react';
import {
  Card,
  Upload,
  Button,
  Typography,
  Space,
  Spin,
  Table,
  Input,
  Alert,
  Tag,
  Image,
  message,
} from 'antd';
import { InboxOutlined, ThunderboltOutlined } from '@ant-design/icons';

import { useNavigate, useParams } from 'react-router-dom';
import { uploadFile } from '../../api/files';
import {
  getHomework,
  recognizeHomeworkImage,
  submitByRecognition,
  type RecognitionItem,
} from '../../api/student';
import type { HomeworkQuestion } from '../../types';
import { questionTypeLabel } from '../../utils/question';

type Row = RecognitionItem & {
  questionContent: string;
  questionType: string;
  editedAnswer: string;
  source: 'qwen_ocr' | 'manual_corrected';
};

function confidenceTag(conf: number) {
  if (conf >= 0.8) return <Tag color="green">{(conf * 100).toFixed(0)}%</Tag>;
  if (conf >= 0.6) return <Tag color="orange">{(conf * 100).toFixed(0)}% 请核对</Tag>;
  return <Tag color="red">{(conf * 100).toFixed(0)}% 建议手改</Tag>;
}

export default function StudentUploadHomeworkPage() {
  const { id } = useParams();
  const homeworkId = Number(id);
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [title, setTitle] = useState('');
  const [questions, setQuestions] = useState<HomeworkQuestion[]>([]);
  const [fileId, setFileId] = useState<number | null>(null);
  const [previewUrl, setPreviewUrl] = useState<string | null>(null);
  const [uploading, setUploading] = useState(false);
  const [recognizing, setRecognizing] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [mockMode, setMockMode] = useState(false);
  const [overallConf, setOverallConf] = useState<number | null>(null);
  const [rows, setRows] = useState<Row[]>([]);

  useEffect(() => {
    if (!homeworkId) return;
    getHomework(homeworkId)
      .then((hw) => {
        setTitle(hw.title);
        setQuestions(hw.questions);
      })
      .finally(() => setLoading(false));
  }, [homeworkId]);

  const onUpload = async (file: File) => {
    setUploading(true);
    try {
      const res = await uploadFile(file, 'homework', homeworkId);
      setFileId(res.fileId);
      setPreviewUrl(URL.createObjectURL(file));
      setRows([]);
      setOverallConf(null);
      message.success('图片已上传');
    } finally {
      setUploading(false);
    }
    return false;
  };

  const onRecognize = async () => {
    if (!fileId) {
      message.warning('请先上传图片');
      return;
    }
    setRecognizing(true);
    try {
      const res = await recognizeHomeworkImage(fileId, homeworkId);
      setMockMode(!!res.mock);
      setOverallConf(res.confidence);
      const qMap = new Map(questions.map((q) => [q.id, q]));
      const next: Row[] = res.items.map((item) => {
        const q = qMap.get(item.questionId);
        return {
          ...item,
          questionContent: q?.questionContent ?? '',
          questionType: q?.questionType ?? '',
          editedAnswer: item.recognizedAnswer ?? '',
          source: 'qwen_ocr' as const,
        };
      });
      for (const q of questions) {
        if (!next.find((r) => r.questionId === q.id)) {
          next.push({
            questionNo: q.questionNo,
            questionId: q.id,
            recognizedAnswer: '',
            confidence: 0,
            status: 'unmatched',
            questionContent: q.questionContent,
            questionType: q.questionType,
            editedAnswer: '',
            source: 'manual_corrected',
          });
        }
      }
      next.sort((a, b) => a.questionNo - b.questionNo);
      setRows(next);
      message.success(res.mock ? '识别完成（演示 Mock）' : '识别完成，请核对答案');
    } finally {
      setRecognizing(false);
    }
  };

  const updateAnswer = (questionId: number, value: string) => {
    setRows((prev) =>
      prev.map((r) => {
        if (r.questionId !== questionId) return r;
        const manual = value !== (r.recognizedAnswer ?? '');
        return {
          ...r,
          editedAnswer: value,
          source: manual ? 'manual_corrected' : 'qwen_ocr',
        };
      }),
    );
  };

  const onSubmit = async () => {
    if (!fileId) {
      message.warning('请先上传并识别');
      return;
    }
    if (rows.length === 0) {
      message.warning('请先点击「开始识别」');
      return;
    }
    for (const r of rows) {
      if (!r.editedAnswer.trim() && r.questionType !== 'essay') {
        message.warning(`请填写或确认第 ${r.questionNo} 题答案`);
        return;
      }
    }
    setSubmitting(true);
    try {
      const res = await submitByRecognition(homeworkId, {
        fileId,
        answers: rows.map((r) => ({
          questionId: r.questionId,
          studentAnswer: r.editedAnswer,
          source: r.source,
          recognitionConfidence: r.confidence,
        })),
      });
      message.success('提交成功');
      navigate(`/student/submissions/${res.submissionId}/result`);
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) return <Spin size="large" style={{ display: 'block', margin: '80px auto' }} />;

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <Card>
        <Typography.Title level={4} style={{ marginTop: 0 }}>
          上传图片交作业 · {title}
        </Typography.Title>
        <Typography.Paragraph type="secondary">
          将纸质答题卡或作业页拍照后，选择图片上传。系统通过千问识别题号与答案，请核对后再提交。
        </Typography.Paragraph>
        {mockMode && (
          <Alert
            type="info"
            showIcon
            message="当前为演示模式（未配置千问 API Key），识别结果为模拟数据，仍可走通提交与批改流程。"
            style={{ marginBottom: 16 }}
          />
        )}
      </Card>

      <Card title="1. 上传图片">
        <Upload.Dragger
          accept="image/*"
          maxCount={1}
          showUploadList={false}
          beforeUpload={onUpload}
          disabled={uploading}
        >
          <p className="ant-upload-drag-icon">
            <InboxOutlined />
          </p>
          <p className="ant-upload-text">点击或拖拽图片到此处（jpg / png）</p>
        </Upload.Dragger>
        {previewUrl && (
          <div style={{ marginTop: 16 }}>
            <Image src={previewUrl} alt="预览" style={{ maxHeight: 280, objectFit: 'contain' }} />
            {fileId != null && (
              <Typography.Text type="secondary" style={{ display: 'block', marginTop: 8 }}>
                文件 ID：{fileId}
              </Typography.Text>
            )}
          </div>
        )}
      </Card>

      <Card
        title="2. 识别与核对"
        extra={
          <Button
            type="primary"
            icon={<ThunderboltOutlined />}
            loading={recognizing}
            disabled={!fileId}
            onClick={onRecognize}
          >
            开始识别
          </Button>
        }
      >
        {overallConf != null && (
          <Typography.Paragraph>
            整体置信度：{confidenceTag(overallConf)}
          </Typography.Paragraph>
        )}
        {rows.length > 0 ? (
          <Table
            rowKey="questionId"
            pagination={false}
            dataSource={rows}
            columns={[
              { title: '题号', dataIndex: 'questionNo', width: 60 },
              {
                title: '题型',
                width: 90,
                render: (_, r) => questionTypeLabel(r.questionType),
              },
              {
                title: '题干',
                dataIndex: 'questionContent',
                ellipsis: true,
                render: (t: string) => (
                  <Typography.Text ellipsis style={{ maxWidth: 200 }}>
                    {t}
                  </Typography.Text>
                ),
              },
              {
                title: '识别置信度',
                width: 120,
                render: (_, r) => confidenceTag(r.confidence),
              },
              {
                title: '答案（可修改）',
                render: (_, r) => (
                  <Input.TextArea
                    rows={r.questionType === 'short_answer' ? 3 : 1}
                    value={r.editedAnswer}
                    onChange={(e) => updateAnswer(r.questionId, e.target.value)}
                    placeholder="识别结果或手动填写"
                  />
                ),
              },
            ]}
          />
        ) : (
          <Typography.Text type="secondary">上传图片后点击「开始识别」</Typography.Text>
        )}
      </Card>

      <Card>
        <Space>
          <Button type="primary" size="large" loading={submitting} disabled={rows.length === 0} onClick={onSubmit}>
            确认并提交作业
          </Button>
          <Button onClick={() => navigate(`/student/homeworks/${homeworkId}/answer`)}>改用在线答题</Button>
          <Button onClick={() => navigate('/student')}>返回列表</Button>
        </Space>
      </Card>
    </Space>
  );
}