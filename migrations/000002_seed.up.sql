-- Заполнение базы данных реалистичной структурой российского производственного предприятия
INSERT INTO departments (name, parent_id)
VALUES ('Завод «Самара»', NULL);

INSERT INTO departments (name, parent_id)
SELECT 'Производство', id FROM departments WHERE name = 'Завод «Самара»';

INSERT INTO departments (name, parent_id)
SELECT 'Администрация', id FROM departments WHERE name = 'Завод «Самара»';

INSERT INTO departments (name, parent_id)
SELECT 'Сборочный цех', id FROM departments WHERE name = 'Производство';

INSERT INTO departments (name, parent_id)
SELECT 'Механический цех', id FROM departments WHERE name = 'Производство';

INSERT INTO departments (name, parent_id)
SELECT 'Участок сварки', id FROM departments WHERE name = 'Сборочный цех';

INSERT INTO departments (name, parent_id)
SELECT 'Отдел кадров', id FROM departments WHERE name = 'Администрация';

-- Заполнение кадрового состава
INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
SELECT 'Иван', 'Петров', 'Директор', 2010, id FROM departments WHERE name = 'Завод «Самара»';

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
SELECT 'Алексей', 'Сидоров', 'Нач. производства', 2015, id FROM departments WHERE name = 'Производство';

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
SELECT 'Мария', 'Козлова', 'Нач. сборочного цеха', 2018, id FROM departments WHERE name = 'Сборочный цех';

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
SELECT 'Дмитрий', 'Новиков', 'Сварщик 5р.', 2020, id FROM departments WHERE name = 'Участок сварки';

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
SELECT 'Сергей', 'Орлов', 'Нач. мех. цеха', 2017, id FROM departments WHERE name = 'Механический цех';

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
SELECT 'Анна', 'Лебедева', 'Гл. бухгалтер', 2012, id FROM departments WHERE name = 'Администрация';

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
SELECT 'Павел', 'Морозов', 'Инспектор ОК', 2022, id FROM departments WHERE name = 'Отдел кадров';
