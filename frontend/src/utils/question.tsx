import { Radio, Input, Space } from 'antd';
import type { HomeworkQuestion } from '../types';

export function questionTypeLabel(type: string) {
  const map: Record<string, string> = {
    single_choice: '单选题',
    multiple_choice: '多选题',
    true_false: '判断题',
    fill_blank: '填空题',
    short_answer: '简答题',
    essay: '作文',
    proof: '证明题',
  };
  return map[type] || type;
}

interface AnswerEditorProps {
  question: HomeworkQuestion;
  value: string;
  onChange: (v: string) => void;
  disabled?: boolean;
}

export function AnswerEditor({ question, value, onChange, disabled }: AnswerEditorProps) {
  const opts = question.optionsJson;
  if (question.questionType === 'single_choice' && opts) {
    return (
      <Radio.Group value={value} onChange={(e) => onChange(e.target.value)} disabled={disabled}>
        <Space direction="vertical">
          {Object.entries(opts).map(([k, v]) => (
            <Radio key={k} value={k}>
              {k}. {v}
            </Radio>
          ))}
        </Space>
      </Radio.Group>
    );
  }
  if (question.questionType === 'true_false') {
    return (
      <Radio.Group value={value} onChange={(e) => onChange(e.target.value)} disabled={disabled}>
        <Radio value="true">正确</Radio>
        <Radio value="false">错误</Radio>
      </Radio.Group>
    );
  }
  if (question.questionType === 'short_answer' || question.questionType === 'essay') {
    return (
      <Input.TextArea
        rows={4}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        disabled={disabled}
        placeholder="请输入答案"
      />
    );
  }
  return (
    <Input
      value={value}
      onChange={(e) => onChange(e.target.value)}
      disabled={disabled}
      placeholder="请输入答案"
    />
  );
}

export function studentStatusTag(status: string) {
  const map: Record<string, { color: string; text: string }> = {
    todo: { color: 'blue', text: '待完成' },
    grading: { color: 'processing', text: '批改中' },
    graded: { color: 'orange', text: '已批改' },
    need_correction: { color: 'red', text: '待订正' },
    done: { color: 'green', text: '已完成' },
  };
  return map[status] || { color: 'default', text: status };
}