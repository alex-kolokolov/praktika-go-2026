-- Скрипт для полной очистки базы данных и заполнения реалистичными русскими именами и подразделениями
-- Запуск этого скрипта гарантирует сброс автоинкрементных счетчиков (ID) в 1

-- 1. Очистка всех таблиц
TRUNCATE TABLE departments RESTART IDENTITY CASCADE;

-- 2. Заполнение структуры подразделений (дерева)
-- Корневое подразделение (id = 1)
INSERT INTO departments (name, parent_id)
VALUES ('Завод «Самара»', NULL);

-- Второй уровень подчинения (id = 2, 3)
INSERT INTO departments (name, parent_id)
VALUES ('Производство', 1);

INSERT INTO departments (name, parent_id)
VALUES ('Администрация', 1);

-- Третий уровень подчинения (id = 4, 5, 6)
INSERT INTO departments (name, parent_id)
VALUES ('Сборочный цех', 2);

INSERT INTO departments (name, parent_id)
VALUES ('Механический цех', 2);

INSERT INTO departments (name, parent_id)
VALUES ('Отдел кадров', 3);

-- Четвертый уровень подчинения (id = 7)
INSERT INTO departments (name, parent_id)
VALUES ('Участок сварки', 4);

-- 3. Заполнение кадрового состава (сотрудников)
-- Привязка к подразделениям через точные ID
INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
VALUES ('Иван', 'Петров', 'Директор', 2010, 1); -- Завод

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
VALUES ('Алексей', 'Сидоров', 'Начальник производства', 2015, 2); -- Производство

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
VALUES ('Анна', 'Лебедева', 'Главный бухгалтер', 2012, 3); -- Администрация

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
VALUES ('Мария', 'Козлова', 'Начальник сборочного цеха', 2018, 4); -- Сборочный цех

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
VALUES ('Сергей', 'Орлов', 'Начальник механического цеха', 2017, 5); -- Механический цех

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
VALUES ('Павел', 'Морозов', 'Инспектор ОК', 2022, 6); -- Отдел кадров

INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
VALUES ('Дмитрий', 'Новиков', 'Сварщик 5-го разряда', 2020, 7); -- Участок сварки
