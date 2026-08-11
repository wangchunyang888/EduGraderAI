import { RightOutlined } from '@ant-design/icons';

const STEPS = ['教师布置', 'AI 批改', '教师复核', '发布成绩', '学生订正'];

export function HeaderWorkflow() {
  return (
    <div
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 12,
        flexWrap: 'wrap',
        justifyContent: 'flex-end',
      }}
    >
      <div
        style={{
          textAlign: 'right',
          flexShrink: 0,
          paddingRight: 4,
          borderRight: '1px solid rgba(255,255,255,0.2)',
          marginRight: 4,
        }}
      >
        <div
          style={{
            color: 'rgba(255,255,255,0.55)',
            fontSize: 11,
            letterSpacing: '0.08em',
            lineHeight: 1.3,
          }}
        >
          流程提示
        </div>
        <div
          style={{
            color: 'rgba(255,255,255,0.92)',
            fontSize: 13,
            fontWeight: 600,
            lineHeight: 1.35,
            whiteSpace: 'nowrap',
          }}
        >
          作业批改闭环
        </div>
      </div>

      {STEPS.map((label, i) => (
        <div key={label} style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <div
            style={{
              width: 72,
              height: 72,
              borderRadius: '50%',
              border: '2px solid rgba(255,255,255,0.65)',
              background: 'rgba(255,255,255,0.08)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              textAlign: 'center',
              color: '#fff',
              fontSize: 13,
              fontWeight: 500,
              lineHeight: 1.25,
              padding: 6,
              boxSizing: 'border-box',
            }}
          >
            {label}
          </div>
          {i < STEPS.length - 1 && (
            <RightOutlined style={{ color: 'rgba(255,255,255,0.75)', fontSize: 14 }} />
          )}
        </div>
      ))}
    </div>
  );
}