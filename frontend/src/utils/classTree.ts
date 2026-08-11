/** 从完整班级名解析短名，如「五年级一班」→「(1)班」 */
export function shortClassLabel(className: string, grade?: string): string {
  const m = className.match(/([一二三四五六七八九十\d]+)班$/);
  if (m) {
    const n = m[1];
    const num = chineseOrDigitToNumber(n);
    return num != null ? `(${num})班` : `(${n})班`;
  }
  if (grade && className.startsWith(grade)) {
    const rest = className.slice(grade.length).trim();
    if (rest) return rest.startsWith('(') ? rest : `(${rest})`;
  }
  return className;
}

function chineseOrDigitToNumber(s: string): number | null {
  if (/^\d+$/.test(s)) return parseInt(s, 10);
  const map: Record<string, number> = {
    一: 1,
    二: 2,
    三: 3,
    四: 4,
    五: 5,
    六: 6,
    七: 7,
    八: 8,
    九: 9,
    十: 10,
  };
  if (s.length === 1 && map[s]) return map[s];
  if (s === '十') return 10;
  return null;
}

const GRADE_ORDER = ['一年级', '二年级', '三年级', '四年级', '五年级', '六年级', '七年级', '八年级', '九年级'];

export function sortGrades(grades: string[]) {
  return [...grades].sort((a, b) => {
    const ia = GRADE_ORDER.indexOf(a);
    const ib = GRADE_ORDER.indexOf(b);
    if (ia === -1 && ib === -1) return a.localeCompare(b, 'zh-CN');
    if (ia === -1) return 1;
    if (ib === -1) return -1;
    return ia - ib;
  });
}