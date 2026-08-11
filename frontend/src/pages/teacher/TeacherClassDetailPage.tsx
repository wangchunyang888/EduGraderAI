import { useEffect, useState } from 'react';
import { Card, Table, Button, Typography } from 'antd';
import { useNavigate, useParams } from 'react-router-dom';
import { listClassStudents, listClasses } from '../../api/teacher';

export default function TeacherClassDetailPage() {
  const { id } = useParams();
  const classId = Number(id);
  const navigate = useNavigate();
  const [className, setClassName] = useState('');
  const [loading, setLoading] = useState(true);
  const [students, setStudents] = useState<Awaited<ReturnType<typeof listClassStudents>>>([]);

  useEffect(() => {
    if (!classId) return;
    Promise.all([listClasses(), listClassStudents(classId)])
      .then(([classes, sts]) => {
        const c = classes.find((x) => x.id === classId);
        setClassName(c?.className || `班级 ${classId}`);
        setStudents(sts);
      })
      .finally(() => setLoading(false));
  }, [classId]);

  return (
    <Card
      title={`学生名单 · ${className}`}
      extra={<Button onClick={() => navigate('/teacher/classes')}>返回班级列表</Button>}
    >
      <Typography.Paragraph type="secondary">
        MVP 中学生账号由初始化数据维护，此处仅查看名单。
      </Typography.Paragraph>
      <Table
        loading={loading}
        rowKey="id"
        dataSource={students}
        pagination={false}
        columns={[
          { title: '姓名', dataIndex: 'realName' },
          { title: '登录账号', dataIndex: 'username' },
        ]}
      />
    </Card>
  );
}