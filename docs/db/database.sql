-- EduGraderAI MVP 数据库初始化脚本
-- MySQL 8.x，字符集 utf8mb4
-- 用法示例:
--   mysql -u root -p < database.sql
-- 或在客户端中执行本文件全文

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

DROP DATABASE IF EXISTS edugraderai;
CREATE DATABASE edugraderai
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE edugraderai;

-- ---------------------------------------------------------------------------
-- 1. 用户表
-- ---------------------------------------------------------------------------
CREATE TABLE users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    username VARCHAR(50) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    real_name VARCHAR(50) DEFAULT NULL,
    role VARCHAR(20) NOT NULL COMMENT 'teacher | student | admin',
    avatar VARCHAR(255) DEFAULT NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_users_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- 2. 班级表
-- ---------------------------------------------------------------------------
CREATE TABLE classes (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    class_name VARCHAR(100) NOT NULL,
    grade VARCHAR(20) DEFAULT NULL,
    teacher_id BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_classes_teacher_id (teacher_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- 3. 班级学生关系表
-- ---------------------------------------------------------------------------
CREATE TABLE class_students (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    class_id BIGINT UNSIGNED NOT NULL,
    student_id BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_class_student (class_id, student_id),
    KEY idx_class_students_class_id (class_id),
    KEY idx_class_students_student_id (student_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- 4. 课程定义（小学常规科目）
-- ---------------------------------------------------------------------------
CREATE TABLE subjects (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    code VARCHAR(30) DEFAULT NULL COMMENT '科目编码，如 chinese',
    name VARCHAR(50) NOT NULL COMMENT '科目名称',
    sort_order INT NOT NULL DEFAULT 0,
    is_active TINYINT(1) NOT NULL DEFAULT 1,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_subjects_name (name),
    KEY idx_subjects_active_sort (is_active, sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- 5. 作业表
-- ---------------------------------------------------------------------------
CREATE TABLE homeworks (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    title VARCHAR(255) NOT NULL,
    subject VARCHAR(50) DEFAULT NULL,
    description TEXT,
    teacher_id BIGINT UNSIGNED NOT NULL,
    class_id BIGINT UNSIGNED NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT 'draft|published|closed|archived',
    deadline DATETIME(3) DEFAULT NULL,
    published_at DATETIME(3) DEFAULT NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_homeworks_teacher_id (teacher_id),
    KEY idx_homeworks_class_id (class_id),
    KEY idx_homeworks_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- 5. 作业题目表
-- ---------------------------------------------------------------------------
CREATE TABLE homework_questions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    homework_id BIGINT UNSIGNED NOT NULL,
    question_no INT NOT NULL,
    question_type VARCHAR(30) NOT NULL COMMENT 'single_choice|multiple_choice|true_false|fill_blank|short_answer|essay|proof',
    question_content TEXT NOT NULL,
    options_json JSON DEFAULT NULL,
    standard_answer TEXT,
    answer_analysis TEXT,
    grading_rubric TEXT,
    score DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    knowledge_points VARCHAR(255) DEFAULT NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_homework_question_no (homework_id, question_no),
    KEY idx_homework_questions_homework_id (homework_id),
    KEY idx_homework_questions_type (question_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- 6. 学生作业提交表
-- ---------------------------------------------------------------------------
CREATE TABLE homework_submissions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    homework_id BIGINT UNSIGNED NOT NULL,
    student_id BIGINT UNSIGNED NOT NULL,
    submit_time DATETIME(3) DEFAULT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'submitted' COMMENT 'submitted|grading|ai_graded|need_review|reviewed|published|returned',
    total_score DECIMAL(6,2) DEFAULT NULL,
    avg_confidence DECIMAL(5,2) DEFAULT NULL,
    need_review_count INT NOT NULL DEFAULT 0,
    source_file_id BIGINT UNSIGNED DEFAULT NULL COMMENT 'upload-by-image: files.id',
    teacher_reviewed TINYINT(1) NOT NULL DEFAULT 0,
    reviewed_at DATETIME(3) DEFAULT NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_homework_student (homework_id, student_id),
    KEY idx_submissions_homework_id (homework_id),
    KEY idx_submissions_student_id (student_id),
    KEY idx_submissions_status (status),
    KEY idx_submissions_source_file (source_file_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- 7. 单题作答与批改结果表
-- ---------------------------------------------------------------------------
CREATE TABLE submission_answers (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    submission_id BIGINT UNSIGNED NOT NULL,
    question_id BIGINT UNSIGNED NOT NULL,
    student_answer TEXT,
    ai_score DECIMAL(5,2) DEFAULT NULL,
    teacher_score DECIMAL(5,2) DEFAULT NULL,
    final_score DECIMAL(5,2) DEFAULT NULL,
    ai_comment TEXT,
    teacher_comment TEXT,
    final_comment TEXT,
    confidence DECIMAL(5,2) DEFAULT NULL,
    is_correct TINYINT(1) DEFAULT NULL,
    review_status VARCHAR(30) NOT NULL DEFAULT 'need_review' COMMENT 'auto_pass|need_review|teacher_confirmed|teacher_modified',
    error_type VARCHAR(100) DEFAULT NULL,
    knowledge_points VARCHAR(255) DEFAULT NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_submission_question (submission_id, question_id),
    KEY idx_answers_submission_id (submission_id),
    KEY idx_answers_question_id (question_id),
    KEY idx_answers_review_status (review_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- 8. 学生订正记录表
-- ---------------------------------------------------------------------------
CREATE TABLE correction_records (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    answer_id BIGINT UNSIGNED NOT NULL,
    student_id BIGINT UNSIGNED NOT NULL,
    attempt_no INT NOT NULL DEFAULT 1,
    old_answer TEXT,
    corrected_answer TEXT NOT NULL,
    corrected_score DECIMAL(5,2) DEFAULT NULL,
    is_correct TINYINT(1) DEFAULT NULL,
    ai_feedback TEXT,
    teacher_feedback TEXT,
    status VARCHAR(30) NOT NULL DEFAULT 'submitted' COMMENT 'submitted|ai_checked|teacher_reviewed',
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_corrections_answer_id (answer_id),
    KEY idx_corrections_student_id (student_id),
    KEY idx_corrections_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- 9. AI 批改日志表
-- ---------------------------------------------------------------------------
CREATE TABLE ai_grading_logs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    submission_id BIGINT UNSIGNED DEFAULT NULL,
    answer_id BIGINT UNSIGNED DEFAULT NULL,
    question_id BIGINT UNSIGNED DEFAULT NULL,
    model_name VARCHAR(100) DEFAULT NULL,
    prompt_text TEXT,
    ai_response LONGTEXT,
    confidence DECIMAL(5,2) DEFAULT NULL,
    latency_ms INT DEFAULT NULL,
    prompt_tokens INT DEFAULT NULL,
    completion_tokens INT DEFAULT NULL,
    total_tokens INT DEFAULT NULL,
    success TINYINT(1) NOT NULL DEFAULT 1,
    error_message TEXT,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_ai_logs_submission_id (submission_id),
    KEY idx_ai_logs_answer_id (answer_id),
    KEY idx_ai_logs_question_id (question_id),
    KEY idx_ai_logs_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- 10. 文件表（含千问 OCR 扩展字段，P1 可用）
-- ---------------------------------------------------------------------------
CREATE TABLE files (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    owner_id BIGINT UNSIGNED NOT NULL,
    related_type VARCHAR(50) DEFAULT NULL COMMENT 'homework|submission|answer|correction',
    related_id BIGINT UNSIGNED DEFAULT NULL,
    file_url VARCHAR(500) NOT NULL,
    file_name VARCHAR(255) DEFAULT NULL,
    file_type VARCHAR(50) DEFAULT NULL,
    file_size BIGINT DEFAULT NULL,
    ocr_text LONGTEXT,
    ocr_status VARCHAR(20) DEFAULT 'pending' COMMENT 'pending|processing|success|failed',
    ocr_provider VARCHAR(50) DEFAULT 'qwen',
    ocr_confidence DECIMAL(5,2) DEFAULT NULL,
    ocr_result_json LONGTEXT,
    ocr_error_message TEXT,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_files_owner_id (owner_id),
    KEY idx_files_related (related_type, related_id),
    KEY idx_files_ocr_status (ocr_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

SET FOREIGN_KEY_CHECKS = 1;

-- ===========================================================================
-- Demo 种子数据（见 07_Demo数据与测试用例.txt）
-- 密码：当前后端 MVP 为明文比对，password_hash 直接存 123456
-- ===========================================================================

-- 教师账号三条：teacher001=管理员（多「教师管理」菜单），teacher002/003=普通教师
INSERT INTO users (id, username, password_hash, real_name, role) VALUES
(1, 'teacher001', '123456', '王老师', 'admin'),
(5, 'teacher002', '123456', '李老师', 'teacher'),
(6, 'teacher003', '123456', '张老师', 'teacher'),
-- 学生 12 人（每班 3~5 人，密码均为 123456）
(2, 'student001', '123456', '李明', 'student'),
(3, 'student002', '123456', '张华', 'student'),
(4, 'student003', '123456', '陈雨', 'student'),
(7, 'student004', '123456', '赵敏', 'student'),
(8, 'student005', '123456', '刘洋', 'student'),
(9, 'student006', '123456', '周婷', 'student'),
(10, 'student007', '123456', '吴磊', 'student'),
(11, 'student008', '123456', '郑欣', 'student'),
(12, 'student009', '123456', '孙浩', 'student'),
(13, 'student010', '123456', '钱佳', 'student'),
(14, 'student011', '123456', '冯宇', 'student'),
(15, 'student012', '123456', '蒋琳', 'student');

-- 三个年级各一个班（teacher001 任教）
INSERT INTO classes (id, class_name, grade, teacher_id) VALUES
(1, '五年级一班', '五年级', 1),
(2, '四年级一班', '四年级', 1),
(3, '六年级二班', '六年级', 1);

-- 五年级一班 5 人 | 四年级一班 4 人 | 六年级二班 3 人
INSERT INTO class_students (class_id, student_id) VALUES
(1, 2),
(1, 3),
(1, 4),
(1, 7),
(1, 8),
(2, 9),
(2, 10),
(2, 11),
(2, 12),
(3, 13),
(3, 14),
(3, 15);

INSERT INTO subjects (id, code, name, sort_order, is_active) VALUES
(1, 'chinese', '语文', 1, 1),
(2, 'math', '数学', 2, 1),
(3, 'english', '英语', 3, 1),
(4, 'morality', '道德与法治', 4, 1),
(5, 'science', '科学', 5, 1),
(6, 'pe', '体育', 6, 1),
(7, 'music', '音乐', 7, 1),
(8, 'art', '美术', 8, 1),
(9, 'it', '信息技术', 9, 1),
(10, 'labor', '劳动', 10, 1),
(11, 'comprehensive', '综合实践', 11, 1);

INSERT INTO homeworks (id, title, subject, description, teacher_id, class_id, status, deadline, published_at) VALUES (
  1,
  '数学第六章练习',
  '数学',
  '请认真完成以下题目，简答题需要写出关键步骤。',
  1,
  1,
  'published',
  '2026-06-30 22:00:00',
  '2026-06-01 10:00:00'
);

INSERT INTO homework_questions (
  id, homework_id, question_no, question_type, question_content,
  options_json, standard_answer, answer_analysis, grading_rubric, score, knowledge_points
) VALUES
(
  1, 1, 1, 'single_choice', '2 + 2 = ?',
  CAST('{"A":"3","B":"4","C":"5","D":"6"}' AS JSON),
  'B', '2 + 2 = 4。', NULL, 5.00, '整数加法'
),
(
  2, 1, 2, 'true_false', '15 - 7 = 9，这个说法是否正确？',
  NULL, 'false', '15 - 7 = 8，所以该说法错误。', NULL, 5.00, '整数减法'
),
(
  3, 1, 3, 'fill_blank', '36 ÷ 6 = ____。',
  NULL, '6', '36除以6等于6。', NULL, 5.00, '整数除法'
),
(
  4, 1, 4, 'fill_blank', '一个长方形的长是8厘米，宽是3厘米，它的面积是____平方厘米。',
  NULL, '24', '长方形面积 = 长 × 宽 = 8 × 3 = 24平方厘米。', NULL, 5.00, '长方形面积'
),
(
  5, 1, 5, 'short_answer',
  '小明有12个苹果，送给同学5个后，又买了8个。请问小明现在有多少个苹果？请写出计算过程。',
  NULL,
  '12 - 5 + 8 = 15，所以小明现在有15个苹果。',
  '12 - 5 + 8 = 15，所以小明现在有15个苹果。',
  '1. 能正确列出 12 - 5 + 8，得6分。2. 计算结果为15，得3分。3. 答语完整，得1分。',
  10.00, '加减混合运算'
);

-- 第二套试卷（题库 Demo）：2 道题
INSERT INTO homeworks (id, title, subject, description, teacher_id, class_id, status, deadline, published_at) VALUES (
  2,
  '语文阅读小测',
  '语文',
  '阅读短文后完成下列题目。',
  1,
  1,
  'published',
  '2026-07-15 22:00:00',
  '2026-06-15 10:00:00'
);

INSERT INTO homework_questions (
  id, homework_id, question_no, question_type, question_content,
  options_json, standard_answer, answer_analysis, grading_rubric, score, knowledge_points
) VALUES
(
  6, 2, 1, 'single_choice',
  '下列词语中，与「高兴」意思最接近的是？',
  CAST('{"A":"难过","B":"愉快","C":"生气","D":"害怕"}' AS JSON),
  'B', '「愉快」与「高兴」意思相近。', NULL, 5.00, '词语理解'
),
(
  7, 2, 2, 'short_answer',
  '请用一句话说明为什么要养成每天阅读的习惯。',
  NULL,
  '每天阅读可以增长知识、开阔眼界，并提高理解与表达能力。',
  '每天阅读可以增长知识、开阔眼界，并提高理解与表达能力。',
  '能写出阅读的好处（知识、习惯、表达等）即可给分，表述通顺得满分。',
  10.00, '阅读习惯'
);