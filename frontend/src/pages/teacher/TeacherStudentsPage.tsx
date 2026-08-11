import { useEffect, useState, useCallback, useMemo } from 'react';
import { Card, Tree, Input, Table, Space, Typography, Spin } from 'antd';
import type { DataNode } from 'antd/es/tree';
import { TeamOutlined, SearchOutlined } from '@ant-design/icons';
import { listClasses, listStudents } from '../../api/teacher';
import { shortClassLabel, sortGrades } from '../../utils/classTree';

const KEY_ALL = 'all';

type Filter =
  | { type: 'all' }
  | { type: 'grade'; grade: string }
  | { type: 'class'; classId: number; className: string };

export default function TeacherStudentsPage() {
  const [classesLoading, setClassesLoading] = useState(true);
  const [classes, setClasses] = useState<Awaited<ReturnType<typeof listClasses>>>([]);
  const [filter, setFilter] = useState<Filter>({ type: 'all' });
  const [selectedTreeKey, setSelectedTreeKey] = useState<string>(KEY_ALL);
  const [keyword, setKeyword] = useState('');
  const [searchInput, setSearchInput] = useState('');
  const [studentsLoading, setStudentsLoading] = useState(false);
  const [students, setStudents] = useState<Awaited<ReturnType<typeof listStudents>>['items']>([]);

  useEffect(() => {
    listClasses()
      .then(setClasses)
      .finally(() => setClassesLoading(false));
  }, []);

  const loadStudents = useCallback(() => {
    setStudentsLoading(true);
    const params: { classId?: number; grade?: string; keyword?: string } = {
      keyword: keyword || undefined,
    };
    if (filter.type === 'class') params.classId = filter.classId;
    else if (filter.type === 'grade') params.grade = filter.grade;
    listStudents(params)
      .then((res) => setStudents(res.items))
      .finally(() => setStudentsLoading(false));
  }, [filter, keyword]);

  useEffect(() => {
    if (!classesLoading) loadStudents();
  }, [classesLoading, loadStudents]);

  const totalStudents = classes.reduce((s, c) => s + c.studentCount, 0);

  const treeData: DataNode[] = useMemo(() => {
    const byGrade = new Map<string, typeof classes>();
    for (const c of classes) {
      const g = c.grade || '未分年级';
      if (!byGrade.has(g)) byGrade.set(g, []);
      byGrade.get(g)!.push(c);
    }
    const grades = sortGrades([...byGrade.keys()]);

    return [
      {
        key: KEY_ALL,
        title: `全部（${totalStudents} 人）`,
        icon: <TeamOutlined />,
      },
      ...grades.map((grade) => {
        const list = byGrade.get(grade) || [];
        const gradeCount = list.reduce((s, c) => s + c.studentCount, 0);
        return {
          key: `grade:${grade}`,
          title: `${grade}（${gradeCount} 人）`,
          icon: <TeamOutlined />,
          children: list.map((c) => ({
            key: `class:${c.id}`,
            title: `${shortClassLabel(c.className, c.grade)}（${c.studentCount}）`,
            icon: <TeamOutlined />,
          })),
        };
      }),
    ];
  }, [classes, totalStudents]);

  const onTreeSelect = (keys: React.Key[]) => {
    const k = keys[0] as string;
    if (!k) return;
    setSelectedTreeKey(k);
    if (k === KEY_ALL) {
      setFilter({ type: 'all' });
      return;
    }
    if (k.startsWith('grade:')) {
      setFilter({ type: 'grade', grade: k.slice('grade:'.length) });
      return;
    }
    if (k.startsWith('class:')) {
      const classId = Number(k.slice('class:'.length));
      const cl = classes.find((c) => c.id === classId);
      setFilter({
        type: 'class',
        classId,
        className: cl?.className ?? '班级',
      });
    }
  };

  const onSearch = () => setKeyword(searchInput.trim());

  const selectedTitle = useMemo(() => {
    if (filter.type === 'all') return '全部学生';
    if (filter.type === 'grade') return `${filter.grade} · 全部班级`;
    return filter.className;
  }, [filter]);

  return (
    <Card title="学生管理" styles={{ body: { padding: 0 } }}>
      <div style={{ display: 'flex', minHeight: 520 }}>
        <div
          style={{
            width: 280,
            borderRight: '1px solid #f0f0f0',
            padding: 16,
            background: '#fafafa',
          }}
        >
          <Typography.Text strong style={{ display: 'block', marginBottom: 12 }}>
            年级 / 班级
          </Typography.Text>
          {classesLoading ? (
            <Spin />
          ) : (
            <Tree
              showIcon
              defaultExpandAll
              selectedKeys={[selectedTreeKey]}
              treeData={treeData}
              onSelect={onTreeSelect}
            />
          )}
        </div>

        <div style={{ flex: 1, padding: 16 }}>
          <Space direction="vertical" size="middle" style={{ width: '100%' }}>
            <Space wrap>
              <Typography.Text strong>{selectedTitle}</Typography.Text>
              <Input
                allowClear
                placeholder="按姓名、学号（登录账号）或用户 ID 查询"
                style={{ width: 320 }}
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
                onPressEnter={onSearch}
                suffix={
                  <SearchOutlined style={{ cursor: 'pointer', color: '#1677ff' }} onClick={onSearch} />
                }
              />
              <Typography.Link onClick={onSearch}>查询</Typography.Link>
            </Space>

            <Table
              rowKey={(r) => `${r.classId}-${r.id}`}
              loading={studentsLoading}
              dataSource={students}
              pagination={{ pageSize: 10, showTotal: (t) => `共 ${t} 条` }}
              columns={[
                { title: '学号', dataIndex: 'studentNo', width: 120 },
                { title: '姓名', dataIndex: 'realName', width: 100 },
                { title: '登录账号', dataIndex: 'username', width: 120 },
                { title: '用户 ID', dataIndex: 'id', width: 80 },
                { title: '班级', dataIndex: 'className' },
                { title: '年级', dataIndex: 'grade', width: 90 },
              ]}
            />
          </Space>
        </div>
      </div>
    </Card>
  );
}