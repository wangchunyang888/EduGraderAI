import { useEffect, useState } from 'react';
import { Card, Table, Tag } from 'antd';
import { listCorrections } from '../../api/student';

export default function StudentCorrectionsPage() {
  const [loading, setLoading] = useState(true);
  const [items, setItems] = useState<Awaited<ReturnType<typeof listCorrections>>>([]);

  useEffect(() => {
    listCorrections()
      .then(setItems)
      .finally(() => setLoading(false));
  }, []);

  return (
    <Card title="订正记录">
      <Table
        loading={loading}
        rowKey="correctionId"
        dataSource={items}
        pagination={false}
        columns={[
          { title: '作业', dataIndex: 'homeworkTitle' },
          { title: '题号', dataIndex: 'questionNo', width: 70 },
          { title: '第几次', dataIndex: 'attemptNo', width: 80 },
          { title: '订正答案', dataIndex: 'correctedAnswer', ellipsis: true },
          {
            title: '结果',
            width: 90,
            render: (_, r) =>
              r.isCorrect == null ? (
                <Tag>待判</Tag>
              ) : r.isCorrect ? (
                <Tag color="green">正确</Tag>
              ) : (
                <Tag color="red">仍错</Tag>
              ),
          },
          { title: 'AI 反馈', dataIndex: 'aiFeedback', ellipsis: true },
          { title: '时间', dataIndex: 'createdAt', width: 170 },
        ]}
      />
    </Card>
  );
}