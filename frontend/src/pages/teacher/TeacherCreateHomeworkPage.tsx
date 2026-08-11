import { useEffect, useState } from 'react';
import {
  Card,
  Form,
  Input,
  Select,
  Button,
  Space,
  InputNumber,
  DatePicker,
  message,
  Divider,
} from 'antd';
import { MinusCircleOutlined, PlusOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import dayjs from 'dayjs';
import { createHomework, listClasses, listSubjects } from '../../api/teacher';

const questionTypes = [
  { value: 'single_choice', label: '单选题' },
  { value: 'true_false', label: '判断题' },
  { value: 'fill_blank', label: '填空题' },
  { value: 'short_answer', label: '简答题' },
];

export default function TeacherCreateHomeworkPage() {
  const [form] = Form.useForm();
  const navigate = useNavigate();
  const [classes, setClasses] = useState<Awaited<ReturnType<typeof listClasses>>>([]);
  const [subjects, setSubjects] = useState<Awaited<ReturnType<typeof listSubjects>>>([]);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    listClasses().then(setClasses);
    listSubjects().then(setSubjects);
  }, []);

  const onFinish = async (values: {
    title: string;
    subject: string;
    classId: number;
    description?: string;
    deadline?: dayjs.Dayjs;
    questions: {
      questionNo: number;
      questionType: string;
      questionContent: string;
      standardAnswer?: string;
      answerAnalysis?: string;
      score: number;
      knowledgePoints?: string;
      optionA?: string;
      optionB?: string;
      optionC?: string;
      optionD?: string;
    }[];
  }) => {
    setSubmitting(true);
    try {
      const questions = values.questions.map((q, idx) => {
        let optionsJson: Record<string, string> | undefined;
        if (q.questionType === 'single_choice') {
          optionsJson = {
            A: q.optionA || '',
            B: q.optionB || '',
            C: q.optionC || '',
            D: q.optionD || '',
          };
        }
        return {
          questionNo: q.questionNo ?? idx + 1,
          questionType: q.questionType,
          questionContent: q.questionContent,
          optionsJson,
          standardAnswer: q.standardAnswer,
          answerAnalysis: q.answerAnalysis,
          score: q.score ?? 5,
          knowledgePoints: q.knowledgePoints,
        };
      });
      const res = await createHomework({
        title: values.title,
        subject: values.subject,
        classId: values.classId,
        description: values.description,
        deadline: values.deadline
          ? values.deadline.format('YYYY-MM-DD HH:mm:ss')
          : undefined,
        questions,
      });
      message.success(`作业已保存为草稿，id=${res.id}`);
      navigate('/teacher/homeworks');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Card title="创建作业">
      <Form
        form={form}
        layout="vertical"
        onFinish={onFinish}
        initialValues={{
          questions: [
            {
              questionNo: 1,
              questionType: 'single_choice',
              score: 5,
            },
          ],
        }}
      >
        <Form.Item name="title" label="作业标题" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Space style={{ width: '100%' }} size="large" wrap>
          <Form.Item name="subject" label="科目" rules={[{ required: true, message: '请选择科目' }]}>
            <Select
              style={{ width: 180 }}
              placeholder="选择科目"
              showSearch
              optionFilterProp="label"
              options={subjects.map((s) => ({ value: s.name, label: s.name }))}
            />
          </Form.Item>
          <Form.Item name="classId" label="班级" rules={[{ required: true }]}>
            <Select
              style={{ width: 200 }}
              options={classes.map((c) => ({ value: c.id, label: c.className }))}
              placeholder="选择班级"
            />
          </Form.Item>
          <Form.Item name="deadline" label="截止时间">
            <DatePicker showTime />
          </Form.Item>
        </Space>
        <Form.Item name="description" label="作业说明">
          <Input.TextArea rows={2} />
        </Form.Item>

        <Divider>题目</Divider>
        <Form.List name="questions">
          {(fields, { add, remove }) => (
            <>
              {fields.map((field, index) => (
                <Card
                  key={field.key}
                  size="small"
                  style={{ marginBottom: 16 }}
                  title={`题目 ${index + 1}`}
                  extra={
                    fields.length > 1 ? (
                      <MinusCircleOutlined onClick={() => remove(field.name)} />
                    ) : null
                  }
                >
                  <Space wrap>
                    <Form.Item
                      {...field}
                      name={[field.name, 'questionNo']}
                      label="题号"
                      rules={[{ required: true }]}
                    >
                      <InputNumber min={1} />
                    </Form.Item>
                    <Form.Item
                      {...field}
                      name={[field.name, 'questionType']}
                      label="题型"
                      rules={[{ required: true }]}
                    >
                      <Select style={{ width: 120 }} options={questionTypes} />
                    </Form.Item>
                    <Form.Item
                      {...field}
                      name={[field.name, 'score']}
                      label="分值"
                      rules={[{ required: true }]}
                    >
                      <InputNumber min={0} />
                    </Form.Item>
                  </Space>
                  <Form.Item
                    {...field}
                    name={[field.name, 'questionContent']}
                    label="题干"
                    rules={[{ required: true }]}
                  >
                    <Input.TextArea rows={2} />
                  </Form.Item>
                  <Form.Item noStyle shouldUpdate>
                    {() => {
                      const t = form.getFieldValue(['questions', field.name, 'questionType']);
                      if (t !== 'single_choice') return null;
                      return (
                        <Space wrap>
                          {(['A', 'B', 'C', 'D'] as const).map((k) => {
                            const { key: listKey, ...restField } = field;
                            return (
                            <Form.Item
                              key={`${listKey}-opt-${k}`}
                              {...restField}
                              name={[field.name, `option${k}`]}
                              label={`选项 ${k}`}
                            >
                              <Input style={{ width: 140 }} />
                            </Form.Item>
                            );
                          })}
                        </Space>
                      );
                    }}
                  </Form.Item>
                  <Form.Item {...field} name={[field.name, 'standardAnswer']} label="标准答案">
                    <Input placeholder="选择题为 A/B/C/D；判断题 true/false" />
                  </Form.Item>
                  <Form.Item {...field} name={[field.name, 'answerAnalysis']} label="解析">
                    <Input.TextArea rows={2} />
                  </Form.Item>
                  <Form.Item {...field} name={[field.name, 'knowledgePoints']} label="知识点">
                    <Input />
                  </Form.Item>
                </Card>
              ))}
              <Button
                type="dashed"
                onClick={() =>
                  add({
                    questionNo: fields.length + 1,
                    questionType: 'fill_blank',
                    score: 5,
                  })
                }
                block
                icon={<PlusOutlined />}
              >
                添加题目
              </Button>
            </>
          )}
        </Form.List>

        <Form.Item style={{ marginTop: 24 }}>
          <Space>
            <Button type="primary" htmlType="submit" loading={submitting}>
              保存草稿
            </Button>
            <Button onClick={() => navigate('/teacher/homeworks')}>取消</Button>
          </Space>
        </Form.Item>
      </Form>
    </Card>
  );
}