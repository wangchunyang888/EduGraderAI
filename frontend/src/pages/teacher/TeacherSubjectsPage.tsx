import { useEffect, useState } from 'react';
import { Card, Table } from 'antd';
import { listSubjects } from '../../api/teacher';

export default function TeacherSubjectsPage() {
  const [loading, setLoading] = useState(true);
  const [items, setItems] = useState<Awaited<ReturnType<typeof listSubjects>>>([]);

  useEffect(() => {
    listSubjects()
      .then(setItems)
      .finally(() => setLoading(false));
  }, []);

  return (
    <Card title="课程定义">
      <p style={{ color: '#666', marginBottom: 16 }}>
        小学常规科目字典，创建作业时从下列科目中选择。由系统初始化维护。
      </p>
      <Table
        loading={loading}
        rowKey="id"
        dataSource={items}
        pagination={false}
        columns={[
          { title: '序号', dataIndex: 'sortOrder', width: 80 },
          { title: '科目名称', dataIndex: 'name' },
          { title: '编码', dataIndex: 'code', width: 140 },
        ]}
      />
    </Card>
  );
}