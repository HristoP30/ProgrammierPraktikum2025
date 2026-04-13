-- A1
CREATE TABLE students (
    name TEXT,
    age INT,
    course_id INT
);

INSERT INTO students (name, age, course_id) VALUES
('Alice', 22, 1),
('Bob', 20, 2),
('Charlie', 25, 1),
('David', 23, 3),
('Emma', 21, 2),
('Frank', 24, 3),
('Grace', 22, 1),
('Hannah', 19, 2),
('Ian', 26, 1),
('Jessica', 20, 3);


CREATE TABLE courses (
    id INTEGER PRIMARY KEY,
    name TEXT,
    teacher TEXT,
    semester INT
);

INSERT INTO courses (name, teacher, semester) VALUES
('Mathematics', 'Dr. Smith', 1),
('Computer Science', 'Prof. Johnson', 2),
('Literature', 'Dr. Brown', 1),
('History', 'Prof. Davis', 2),
('Physics', 'Dr. Wilson', 1),
('Biology', 'Prof. Martinez', 2),
('Chemistry', 'Dr. Lee', 1),
('Art', 'Prof. Clark', 2),
('Music', 'Prof. Adams', 1),
('Physical Education', 'Coach Taylor', 2);

-- A2
SELECT students.name AS student_name, courses.name AS course_name
FROM students
INNER JOIN courses ON students.course_id = courses.id;

-- A3
SELECT students.name AS student_name
FROM students
INNER JOIN courses ON students.course_id = courses.id
WHERE courses.teacher = 'Dr. Smith';

-- A4
SELECT courses.name AS course_name, students.name AS student_name
FROM courses
LEFT JOIN students ON courses.id = students.course_id;

-- A5
SELECT courses.name AS course_name, courses.teacher, students.name AS student_name
FROM courses
LEFT JOIN students ON courses.id = students.course_id;

-- A6
SELECT courses.name AS course_name, students.name AS student_name
FROM students
LEFT JOIN courses ON courses.id = students.course_id
ORDER BY course_name ASC;

-- A7
SELECT courses.name AS course_name, students.name AS student_name
FROM courses
LEFT JOIN students ON courses.id = students.course_id
WHERE courses.semester = 1
ORDER BY course_name ASC;

-- A8
SELECT students.name AS person
FROM students
UNION
SELECT courses.teacher AS person
FROM courses;

-- A9
SELECT students.course_id AS course_id
FROM students
UNION
SELECT courses.id AS course_id
FROM courses;

-- A10
SELECT students.name AS person
FROM students
UNION ALL
SELECT courses.teacher AS person
FROM courses
ORDER BY person ASC;

-- A11
SELECT students.age AS num
FROM students
UNION ALL
SELECT courses.semester AS num
FROM courses
ORDER BY num ASC;

-- A12
SELECT students.name AS student_name, courses.name AS course_name
FROM students
LEFT JOIN courses ON students.course_id = courses.id
UNION
SELECT students.name AS student_name, courses.name AS course_name
FROM courses
LEFT JOIN students ON students.course_id = courses.id
ORDER BY course_name ASC;

-- A13
SELECT students.name AS student_name, courses.teacher
FROM students
LEFT JOIN courses ON 1 = 1
UNION
SELECT students.name AS student_name, courses.teacher
FROM courses
LEFT JOIN students ON 1 = 1;