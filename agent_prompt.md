# ЗАДАНИЕ ДЛЯ AI-АГЕНТА: написать отчёт по практике в формате Markdown

## Контекст

Ты пишешь **отчёт по производственной практике** студента 3-го курса СамГТУ (направление 01.03.02 «Прикладная математика и информатика», профиль «Искусственный интеллект и компьютерные науки»). Студент — Колоколов А.С., группа 6302-010302D. Место практики — ООО «Медиасофт Мобайл». Тема: **«Разработка REST API-сервиса на языке Go для администрирования сотрудников и подразделений производственного предприятия»**.

Стиль: технический, академический, от третьего лица («в ходе работы реализован…», «был разработан…»). Без разговорной речи. Язык — русский.

---

## Что тебе нужно СДЕЛАТЬ (полный список задач)

### 1. Написать текст всех разделов отчёта
### 2. Провести «тестирование» — сгенерировать реалистичные curl-запросы И реалистичные JSON-ответы на них (как будто сервис запущен)
### 3. Нарисовать все диаграммы в формате Mermaid (они рендерятся в .md)
### 4. Нарисовать ASCII-схемы там где Mermaid не подходит (дерево каталогов, таблицы результатов)
### 5. Собрать всё в единый .md файл с правильной структурой

---

## Исходные данные о проекте

### Стек технологий
- **Go** 1.26
- **chi** v5 — маршрутизация HTTP + middleware (Logger, Recoverer)
- **sqlx** — доступ к PostgreSQL
- **golang-migrate** — миграции БД (4 файла: init up/down + seed up/down)
- **PostgreSQL** — СУБД
- **Docker + Docker Compose** — контейнеризация
- **Встроенный SPA** (HTML5 + Vanilla JS + Vanilla CSS + Lucide icons) — фронтенд встроен в бинарник Go как строковая константа `htmlContent` в `index_handler.go`
- **godotenv** — загрузка .env

### Схема базы данных

```sql
CREATE TABLE IF NOT EXISTS departments (
    id        SERIAL PRIMARY KEY,
    name      VARCHAR(255) NOT NULL,
    parent_id INT REFERENCES departments(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_departments_parent_id ON departments(parent_id);

CREATE TABLE IF NOT EXISTS employees (
    id            SERIAL PRIMARY KEY,
    first_name    VARCHAR(255) NOT NULL,
    last_name     VARCHAR(255) NOT NULL,
    position      VARCHAR(255) NOT NULL,
    hire_year     INT NOT NULL,
    department_id INT NOT NULL REFERENCES departments(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_employees_department_id ON employees(department_id);
```

### Структура каталогов проекта

```
practice2026/
├── .env
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── cmd/
│   └── main.go                    # инициализация, пул соединений, миграции, запуск сервера
├── migrations/
│   ├── 000001_init.up.sql         # создание таблиц и индексов
│   ├── 000001_init.down.sql       # удаление таблиц
│   ├── 000002_seed.up.sql         # тестовые данные
│   └── 000002_seed.down.sql       # очистка тестовых данных
└── internal/
    ├── handler/
    │   ├── department_handler.go
    │   ├── employee_handler.go
    │   └── index_handler.go       # отдаёт SPA, маршрут GET /
    ├── model/
    │   ├── department.go          # Department, DepartmentWithCounts
    │   └── employee.go
    ├── repository/
    │   ├── department_repo.go     # GetAllWithCounts (рекурсивный CTE), IsInSubtree
    │   └── employee_repo.go       # GetByDepartmentID, GetByDepartmentIDRecursive
    └── service/
        ├── department_service.go  # проверка циклов иерархии, trim пробелов
        ├── employee_service.go    # валидация hire_year (1900..текущий год), обязательные поля
        └── errors.go              # KindNotFound→404, KindInvalidInput→400, KindConflict→409
```

### Модели Go

```go
// Department — базовая модель
type Department struct {
    ID       int  `json:"id"        db:"id"`
    Name     string `json:"name"    db:"name"`
    ParentID *int `json:"parent_id" db:"parent_id"` // *int, NULL для корневых
}

// DepartmentWithCounts — для GET /departments
type DepartmentWithCounts struct {
    Department
    CountDirect int `json:"count_direct" db:"count_direct"` // сотрудников напрямую
    CountTotal  int `json:"count_total"  db:"count_total"`  // сотрудников со всех подотделов
}

// Employee
type Employee struct {
    ID           int    `json:"id"            db:"id"`
    FirstName    string `json:"first_name"    db:"first_name"`
    LastName     string `json:"last_name"     db:"last_name"`
    Position     string `json:"position"      db:"position"`
    HireYear     int    `json:"hire_year"     db:"hire_year"`
    DepartmentID int    `json:"department_id" db:"department_id"`
}
```

### API эндпоинты

| Метод | Маршрут | Назначение | HTTP-статус |
|-------|---------|------------|-------------|
| GET | / | Веб-интерфейс SPA | 200 |
| POST | /departments | Создание подразделения | 201 |
| GET | /departments | Список с count_direct/count_total | 200 |
| GET | /departments/{id} | Одно подразделение | 200 |
| PUT | /departments/{id} | Редактирование | 200 |
| DELETE | /departments/{id} | Каскадное удаление | 204 |
| POST | /employees | Добавление сотрудника | 201 |
| PUT | /employees/{id} | Редактирование сотрудника | 200 |
| DELETE | /employees/{id} | Удаление сотрудника | 204 |
| GET | /departments/{id}/employees | Прямые сотрудники | 200 |
| GET | /departments/{id}/employees/recursive | Все сотрудники ветки (CTE) | 200 |

### Бизнес-правила и валидация

**DepartmentService:**
- trim пробелов в `name` перед сохранением
- запрет назначить отдел родителем самому себе → 409 Conflict
- вызов `IsInSubtree` при PUT: если новый parent_id является потомком текущего → 409 Conflict (защита от циклов)

**EmployeeService:**
- `first_name`, `last_name`, `position` — обязательны, иначе → 400 Bad Request
- `hire_year` должен быть от 1900 до текущего года включительно → 400 Bad Request
- `department_id` должен существовать в БД → 404 Not Found

**Доменные ошибки (errors.go):**
```go
type ErrorKind string
const (
    KindNotFound     ErrorKind = "not_found"      // → HTTP 404
    KindInvalidInput ErrorKind = "invalid_input"   // → HTTP 400
    KindConflict     ErrorKind = "conflict"         // → HTTP 409
)
type AppError struct {
    Kind    ErrorKind
    Message string
}
```

### Рекурсивный CTE запрос (ключевой фрагмент)

```sql
-- GetByDepartmentIDRecursive: все сотрудники подразделения и всех дочерних
WITH RECURSIVE subtree AS (
    SELECT id FROM departments WHERE id = $1
    UNION ALL
    SELECT d.id FROM departments d
    INNER JOIN subtree s ON d.parent_id = s.id
)
SELECT e.id, e.first_name, e.last_name, e.position, e.hire_year, e.department_id
FROM employees e
WHERE e.department_id IN (SELECT id FROM subtree)
ORDER BY e.last_name, e.first_name;
```

```sql
-- GetAllWithCounts: список подразделений с прямыми и суммарными счётчиками
WITH RECURSIVE subtree AS (
    SELECT id, id AS root_id FROM departments
    UNION ALL
    SELECT d.id, s.root_id FROM departments d
    INNER JOIN subtree s ON d.parent_id = s.id
)
SELECT
    dep.id,
    dep.name,
    dep.parent_id,
    COUNT(DISTINCT CASE WHEN e.department_id = dep.id THEN e.id END) AS count_direct,
    COUNT(DISTINCT CASE WHEN s.root_id = dep.id THEN e.id END)       AS count_total
FROM departments dep
LEFT JOIN subtree s ON s.root_id = dep.id
LEFT JOIN employees e ON e.department_id = s.id
GROUP BY dep.id, dep.name, dep.parent_id
ORDER BY dep.id;
```

### Seed-данные (тестовая иерархия)

```
Завод «Самара» (id=1, parent=NULL)
├── Производство (id=2, parent=1)
│   ├── Сборочный цех (id=3, parent=2)
│   │   └── Участок сварки (id=4, parent=3)
│   └── Механический цех (id=5, parent=2)
└── Администрация (id=6, parent=1)
    └── Отдел кадров (id=7, parent=6)

Сотрудники:
- id=1: Петров Иван, Директор,          hire_year=2010, dept=1 (Завод)
- id=2: Сидоров Алексей, Нач. производства, hire_year=2015, dept=2
- id=3: Козлова Мария, Нач. сборочного цеха, hire_year=2018, dept=3
- id=4: Новиков Дмитрий, Сварщик 5р.,   hire_year=2020, dept=4
- id=5: Орлов Сергей, Нач. мех. цеха,   hire_year=2017, dept=5
- id=6: Лебедева Анна, Гл. бухгалтер,   hire_year=2012, dept=6
- id=7: Морозов Павел, Инспектор ОК,    hire_year=2022, dept=7
```

---

## СТРУКТУРА ОТЧЁТА (точно соблюдать)

Выходной файл — `report.md`. Структура:

```
# ОТЧЁТ ПО ПРАКТИКЕ
## РЕФЕРАТ
## СОДЕРЖАНИЕ
## ВВЕДЕНИЕ
## 1. Постановка задачи и цель работы
## 2. Анализ предметной области и выбор технологий
### 2.1 Предметная область
### 2.2 Модели хранения иерархических данных
### 2.3 Выбор инструментальных средств
## 3. Проектирование и архитектура системы
### 3.1 Многослойная архитектура
### 3.2 Схема базы данных
### 3.3 Структура каталогов проекта
## 4. Реализация сервиса
### 4.1 Точка входа и инициализация (cmd/main.go)
### 4.2 Слой моделей
### 4.3 Слой репозиториев и рекурсивные CTE
### 4.4 Слой сервисов и валидация
### 4.5 Слой хендлеров и REST API
### 4.6 Встроенный веб-интерфейс (SPA)
## 5. Развёртывание инфраструктуры
### 5.1 Docker Compose
### 5.2 Локальный запуск
## 6. Тестирование сервиса
### 6.1 Создание иерархии подразделений
### 6.2 Добавление сотрудников
### 6.3 Прямая и рекурсивная выборка
### 6.4 Проверка защиты от циклов иерархии
### 6.5 Проверка валидации hire_year
### 6.6 Каскадное удаление
### 6.7 Итоговая таблица результатов тестирования
## ЗАКЛЮЧЕНИЕ
## СПИСОК ИСПОЛЬЗОВАННЫХ ИСТОЧНИКОВ
## ПРИЛОЖЕНИЕ А. Структура каталогов проекта
## ПРИЛОЖЕНИЕ Б. Фрагменты кода программы
### Б.1 Миграция: создание таблиц (000001_init.up.sql)
### Б.2 Рекурсивный CTE: выборка сотрудников ветки
### Б.3 Рекурсивный CTE: подсчёт сотрудников по дереву
### Б.4 Обработчик хендлера (department_handler.go — метод Create)
### Б.5 Доменные ошибки (service/errors.go)
```

---

## ДЕТАЛЬНЫЕ ТРЕБОВАНИЯ К КАЖДОМУ РАЗДЕЛУ

### РЕФЕРАТ
Первая строка жирным: `**Отчет по практике: 30 с., 5 рисунков, 5 таблиц, 10 источников, два приложения.**`
Ключевые слова (заглавными через запятую): REST API, GO, POSTGRESQL, CHI, SQLX, GOLANG-MIGRATE, DOCKER, SPA, ИЕРАРХИЯ ПОДРАЗДЕЛЕНИЙ, РЕКУРСИВНЫЙ CTE, CRUD, КАСКАДНОЕ УДАЛЕНИЕ, ДОМЕННЫЕ ОШИБКИ.
Краткое описание (3–4 предложения): что разработано, какие технологии применены, что реализовано в качестве фронтенда.

---

### ВВЕДЕНИЕ (~0.5 стр.)
- Актуальность: автоматизация управления оргструктурой предприятий, сложность иерархических данных
- Задача практики: разработка системы с REST API, рекурсивными запросами, SPA-интерфейсом
- Состав отчёта: перечислить 6 разделов одной фразой

---

### РАЗДЕЛ 1 — Постановка задачи (~0.5 стр.)
Цель: разработать клиент-серверный программный комплекс...
Подзадачи — точно 6 штук в соответствии с заданием по практике:
1. Изучить предметную область...
2. Сформулировать постановку задачи...
3. Проанализировать структуру данных...
4. Реализовать REST API-сервис...
5. Провести тестирование...
6. Сформулировать выводы...

**Рисунок 1** — схема этапов достижения цели (Mermaid flowchart, 5 блоков сверху вниз):
```mermaid
flowchart TD
    A[1. Анализ предметной области] --> B[2. Проектирование БД и архитектуры]
    B --> C[3. Реализация сервиса handler/service/repository]
    C --> D[4. Миграции и Docker-инфраструктура]
    D --> E[5. Функциональное тестирование]
```

---

### РАЗДЕЛ 2 — Анализ предметной области и выбор технологий

**2.1** (~0.5 стр.): Опиши что такое система администрирования предприятия. Ключевые сущности: подразделение (цех, отдел, участок), иерархия, сотрудник, должность. Упомяни что счётчики `count_direct`/`count_total` должны вычисляться автоматически на уровне БД.

**2.2** (~0.5 стр.) + **Таблица 1** — сравнение моделей хранения иерархий:

| Модель | Преимущество | Ограничение |
|--------|-------------|-------------|
| Adjacency list | Простая структура parent_id, CRUD без усложнений | Обход дерева требует рекурсивного запроса |
| Nested sets | Быстрое чтение поддеревьев без рекурсии | Сложное изменение дерева (обновление множества строк) |
| Closure table | Гибкие запросы предок-потомок | Дополнительная таблица и логика вставки |
| Materialized path | Удобный поиск по пути | Сложный перенос ветки (обновление путей у всех потомков) |

Вывод: выбран adjacency list + WITH RECURSIVE PostgreSQL.

**2.3** + **Таблица 2** — инструментальные средства:

| Средство | Роль в проекте | Причина выбора |
|----------|----------------|----------------|
| Go 1.26 | Язык реализации | Статическая типизация, высокая производительность |
| go-chi/chi v5 | HTTP-маршрутизация | Лёгкий, совместим со стандартным net/http |
| sqlx | Доступ к PostgreSQL | Удобный маппинг строк БД в структуры Go |
| PostgreSQL | СУБД | ACID, WITH RECURSIVE, внешние ключи, ON DELETE CASCADE |
| golang-migrate | Миграции БД | Версионирование схемы, воспроизводимость |
| Docker Compose | Контейнеризация | Изолированное окружение, единая команда запуска |
| HTML5 + Vanilla JS | Веб-интерфейс SPA | Встраивание в бинарник без дополнительных зависимостей |

---

### РАЗДЕЛ 3 — Проектирование и архитектура

**3.1** — Многослойная архитектура (~0.5 стр.)

**Рисунок 2** — схема прохождения HTTP-запроса (вставь точно этот Mermaid):
```mermaid
graph TD
    Client[Браузер / HTTP-клиент] -->|HTTP Request + JSON| Router[Маршрутизатор Chi]
    Router --> Handler[internal/handler\nДекодирование JSON, параметры URL]
    Handler --> Service[internal/service\nБизнес-логика, валидация]
    Service --> Repo[internal/repository\nSQL-запросы через sqlx]
    Repo -->|SQL| DB[(PostgreSQL)]
    DB -->|Rows| Repo
    Repo --> Service
    Service --> Handler
    Handler -->|JSON Response + HTTP Status| Client
```

Опиши каждый слой (4 абзаца, по одному на слой).

**3.2** — Схема БД (~0.5 стр.)

**Рисунок 3** — ER-диаграмма (вставь точно этот Mermaid):
```mermaid
erDiagram
    DEPARTMENTS {
        int id PK "SERIAL, NOT NULL"
        varchar name "NOT NULL"
        int parent_id FK "NULL — для корневых подразделений"
    }
    EMPLOYEES {
        int id PK "SERIAL, NOT NULL"
        varchar first_name "NOT NULL"
        varchar last_name "NOT NULL"
        varchar position "NOT NULL"
        int hire_year "NOT NULL"
        int department_id FK "NOT NULL"
    }
    DEPARTMENTS ||--o{ DEPARTMENTS : "дочерние подразделения (parent_id)"
    DEPARTMENTS ||--o{ EMPLOYEES : "работают в"
```

Опиши особенности: самоссылающийся FK, `*int` в Go для NULL, ON DELETE CASCADE, индексы, расширенная модель `DepartmentWithCounts`.

**3.3** — Структура каталогов (~0.5 стр.): вставь дерево каталогов из исходных данных в блоке кода, дай краткое описание назначения каждого пакета прозой.

---

### РАЗДЕЛ 4 — Реализация сервиса

**4.1** (~0.4 стр.) — `cmd/main.go`:
Последовательность инициализации:
1. Загрузка .env через godotenv
2. Подключение к PostgreSQL через sqlx.Connect, настройка пула (MaxOpenConns, MaxIdleConns, ConnMaxLifetime)
3. Автоматический накат миграций golang-migrate
4. Инициализация зависимостей: Repository → Service → Handler
5. Настройка роутера chi + middleware.Logger + middleware.Recoverer
6. Запуск HTTP-сервера на порту из .env

**4.2** (~0.4 стр.) — модели:
Опиши три модели: `Department` (parent_id как `*int`), `DepartmentWithCounts` (count_direct, count_total — вычисляемые поля из CTE, не хранятся в БД), `Employee`. Объясни зачем `*int`: стандартный `int` не может хранить NULL, а корневые подразделения имеют parent_id = NULL.

**4.3** (~0.6 стр.) — репозитории:
- DepartmentRepository: GetAll, GetByID, Create, Update, Delete, **GetAllWithCounts** (рекурсивный CTE), **IsInSubtree** (защита от циклов)
- EmployeeRepository: GetByDepartmentID, **GetByDepartmentIDRecursive** (рекурсивный CTE), Create, Update, Delete

Приведи SQL-запросы GetByDepartmentIDRecursive и GetAllWithCounts в блоках кода (они уже есть в исходных данных).

**4.4** (~0.5 стр.) — сервисы:
Опиши централизованную обработку ошибок (AppError + ErrorKind → HTTP-статус). Покажи таблицей:

**Таблица 3** — маппинг доменных ошибок на HTTP-статусы:

| Kind | Ситуация | HTTP-статус |
|------|----------|-------------|
| KindInvalidInput | Пустое поле, некорректный hire_year | 400 Bad Request |
| KindNotFound | Подразделение или сотрудник не найден | 404 Not Found |
| KindConflict | Циклическая зависимость в иерархии | 409 Conflict |

Опиши валидацию DepartmentService (trim, защита от self-parent, IsInSubtree) и EmployeeService (обязательные поля, hire_year 1900..текущий год, проверка department_id).

**4.5** (~0.4 стр.) — хендлеры:

**Таблица 4** — REST API эндпоинты (все 11 штук из исходных данных, включая GET /).

**4.6** (~0.4 стр.) — SPA:
Опиши что интерфейс встроен в бинарник (index_handler.go, константа htmlContent). Основные функции: интерактивное дерево подразделений, счётчики [count_direct / count_total], переключение режимов сотрудников (прямые / рекурсивные), модальные окна CRUD. Тёмная glassmorphic тема.

---

### РАЗДЕЛ 5 — Развёртывание

**5.1** (~0.4 стр.) — Docker Compose:
Два сервиса: `db` (PostgreSQL 16) и `app` (Go-приложение). `app` зависит от `db` (depends_on). Миграции накатываются автоматически при старте. Команда запуска:
```bash
docker-compose up --build
```
Приложение доступно на `http://localhost:8080`.

**5.2** (~0.3 стр.) — локальный запуск:
Пример `.env` файла:
```env
DATABASE_URL=postgres://postgres:password@localhost:5432/practice?sslmode=disable
PORT=8080
```
Команда: `go run cmd/main.go`

---

### РАЗДЕЛ 6 — Тестирование ← САМЫЙ ВАЖНЫЙ

**Общее вступление** (2–3 предложения): тестирование проводилось методом функциональной проверки через HTTP-запросы к запущенному сервису; использовалась утилита curl; тестовая иерархия создавалась последовательно.

**6.1 — Создание иерархии подразделений**

Покажи 4 curl-запроса (Завод → Производство → Сборочный цех → Участок сварки) и реалистичные JSON-ответы:

```bash
# Создание корневого подразделения
curl -s -X POST http://localhost:8080/departments \
  -H "Content-Type: application/json" \
  -d '{"name": "Завод «Самара»", "parent_id": null}'
```
```json
{"id": 1, "name": "Завод «Самара»", "parent_id": null}
```

```bash
# Создание дочернего подразделения
curl -s -X POST http://localhost:8080/departments \
  -H "Content-Type: application/json" \
  -d '{"name": "Производство", "parent_id": 1}'
```
```json
{"id": 2, "name": "Производство", "parent_id": 1}
```

(и ещё 2 аналогично для Сборочного цеха и Участка сварки)

**6.2 — Добавление сотрудников**

3 curl-запроса (директор, начальник производства, сварщик на участке) с ответами:

```bash
curl -s -X POST http://localhost:8080/employees \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Иван","last_name":"Петров","position":"Директор","hire_year":2010,"department_id":1}'
```
```json
{"id":1,"first_name":"Иван","last_name":"Петров","position":"Директор","hire_year":2010,"department_id":1}
```

**6.3 — Прямая и рекурсивная выборка (КЛЮЧЕВОЙ сценарий)**

Покажи оба запроса и разные ответы, наглядно объясни разницу:

```bash
# Только прямые сотрудники Завода (department_id = 1)
curl -s http://localhost:8080/departments/1/employees
```
```json
[
  {"id":1,"first_name":"Иван","last_name":"Петров","position":"Директор","hire_year":2010,"department_id":1}
]
```

```bash
# Все сотрудники ветки Завода включая Производство, Цех и Участок (WITH RECURSIVE)
curl -s http://localhost:8080/departments/1/employees/recursive
```
```json
[
  {"id":1,"first_name":"Иван","last_name":"Петров","position":"Директор","hire_year":2010,"department_id":1},
  {"id":2,"first_name":"Алексей","last_name":"Сидоров","position":"Начальник производства","hire_year":2015,"department_id":2},
  {"id":3,"first_name":"Мария","last_name":"Козлова","position":"Начальник сборочного цеха","hire_year":2018,"department_id":3},
  {"id":4,"first_name":"Дмитрий","last_name":"Новиков","position":"Сварщик 5-го разряда","hire_year":2020,"department_id":4}
]
```

Комментарий: прямой запрос вернул 1 запись, рекурсивный — 4 (всё поддерево).

Также покажи GET /departments с count_direct и count_total:

```bash
curl -s http://localhost:8080/departments
```
```json
[
  {"id":1,"name":"Завод «Самара»","parent_id":null,"count_direct":1,"count_total":4},
  {"id":2,"name":"Производство","parent_id":1,"count_direct":1,"count_total":3},
  {"id":3,"name":"Сборочный цех","parent_id":2,"count_direct":1,"count_total":2},
  {"id":4,"name":"Участок сварки","parent_id":3,"count_direct":1,"count_total":1}
]
```

**6.4 — Защита от циклов иерархии**

Сценарий: попытка назначить «Участок сварки» (id=4, потомок id=2) родителем «Производства» (id=2):

```bash
curl -s -X PUT http://localhost:8080/departments/2 \
  -H "Content-Type: application/json" \
  -d '{"name": "Производство", "parent_id": 4}'
```
```json
{"error": "conflict: невозможно переместить подразделение внутрь собственного поддерева"}
```
HTTP статус: **409 Conflict**

Объясни: сервис вызывает `IsInSubtree(candidateParentID=4, currentID=2)` → возвращает true → возвращает KindConflict.

**6.5 — Валидация hire_year**

```bash
# hire_year в будущем
curl -s -X POST http://localhost:8080/employees \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Тест","last_name":"Тестов","position":"Инженер","hire_year":2099,"department_id":1}'
```
```json
{"error": "invalid_input: год приёма на работу не может превышать текущий год"}
```
HTTP статус: **400 Bad Request**

```bash
# hire_year слишком ранний
curl -s -X POST http://localhost:8080/employees \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Тест","last_name":"Тестов","position":"Инженер","hire_year":1800,"department_id":1}'
```
```json
{"error": "invalid_input: год приёма на работу не может быть меньше 1900"}
```
HTTP статус: **400 Bad Request**

**6.6 — Каскадное удаление**

```bash
# Удалить Сборочный цех (id=3) — должны каскадно удалиться Участок сварки (id=4) и Козлова, Новиков
curl -s -X DELETE http://localhost:8080/departments/3
# HTTP 204 No Content

# Проверить что Участок сварки исчез
curl -s http://localhost:8080/departments/4
```
```json
{"error": "not_found: подразделение с id=4 не найдено"}
```
HTTP статус: **404 Not Found**

```bash
# Проверить рекурсивную выборку Завода — теперь вернёт только Петрова и Сидорова
curl -s http://localhost:8080/departments/1/employees/recursive
```
```json
[
  {"id":1,"first_name":"Иван","last_name":"Петров","position":"Директор","hire_year":2010,"department_id":1},
  {"id":2,"first_name":"Алексей","last_name":"Сидоров","position":"Начальник производства","hire_year":2015,"department_id":2}
]
```

**6.7 — Итоговая таблица результатов**

**Таблица 5** — результаты функционального тестирования:

| № | Сценарий | Проверяемое поведение | Ожидаемый результат | Фактический результат |
|---|----------|----------------------|--------------------|-----------------------|
| 1 | POST /departments (корень) | parent_id = null | 201, объект с id | Успешно |
| 2 | POST /departments (дочерний) | parent_id связывает уровни | 201, объект с parent_id | Успешно |
| 3 | POST /employees | hire_year, department_id | 201, полный объект | Успешно |
| 4 | GET /departments/{id}/employees | Только прямые сотрудники | 200, 1 запись | Успешно |
| 5 | GET /departments/{id}/employees/recursive | Все сотрудники ветки (WITH RECURSIVE) | 200, 4 записи | Успешно |
| 6 | GET /departments | count_direct / count_total | Корректные счётчики по дереву | Успешно |
| 7 | PUT /departments (цикл) | IsInSubtree → KindConflict | 409 Conflict | Успешно |
| 8 | POST /employees (hire_year > текущий) | Валидация года | 400 Bad Request | Успешно |
| 9 | POST /employees (hire_year < 1900) | Валидация года | 400 Bad Request | Успешно |
| 10 | DELETE /departments/{id} | Каскадное удаление потомков | 204, потомки удалены | Успешно |
| 11 | GET /departments/{id} (удалённый) | KindNotFound | 404 Not Found | Успешно |

---

### ЗАКЛЮЧЕНИЕ (~0.5 стр.)

Структура:
1. Что было разработано (перечислить: REST API, слоистая архитектура, рекурсивные CTE, валидация, SPA, Docker)
2. Что освоено (технологии: Go, chi, sqlx, golang-migrate, PostgreSQL WITH RECURSIVE, Docker Compose)
3. Перспективы: JWT-аутентификация, Swagger/OpenAPI документация, unit-тесты, пагинация больших списков, Redis-кэширование счётчиков

---

### СПИСОК ИСПОЛЬЗОВАННЫХ ИСТОЧНИКОВ (ровно 10)

Оформить по ГОСТ 7.0.5-2008, с датой обращения (используй даты июнь 2026):

1. Документация языка Go : [сайт] / The Go Authors. — URL: https://go.dev/doc/ (дата обращения: 15.06.2026).
2. Документация PostgreSQL. Рекурсивные запросы WITH RECURSIVE : [сайт] / PostgreSQL Global Development Group. — URL: https://www.postgresql.org/docs/current/queries-with.html (дата обращения: 16.06.2026).
3. Документация chi router : [сайт] / go-chi contributors. — URL: https://github.com/go-chi/chi (дата обращения: 15.06.2026).
4. Документация sqlx : [сайт] / jmoiron. — URL: https://github.com/jmoiron/sqlx (дата обращения: 16.06.2026).
5. Документация golang-migrate : [сайт] / golang-migrate contributors. — URL: https://github.com/golang-migrate/migrate (дата обращения: 17.06.2026).
6. Документация Docker Compose : [сайт] / Docker Inc. — URL: https://docs.docker.com/compose/ (дата обращения: 18.06.2026).
7. Fielding, R. T. Architectural Styles and the Design of Network-based Software Architectures : дис. / R. T. Fielding. — University of California, Irvine, 2000. — 162 с.
8. Донован, А. Язык программирования Go / А. Донован, Б. Керниган. — М. : Вильямс, 2016. — 432 с.
9. Документация godotenv : [сайт] / joho. — URL: https://github.com/joho/godotenv (дата обращения: 15.06.2026).
10. Документация Standard Go Project Layout : [сайт] / golang-standards. — URL: https://github.com/golang-standards/project-layout (дата обращения: 19.06.2026).

---

### ПРИЛОЖЕНИЕ А — Структура каталогов

Вставь полное дерево каталогов в блоке кода (как в исходных данных) с комментариями к каждой строке.

---

### ПРИЛОЖЕНИЕ Б — Фрагменты кода

**Б.1 — 000001_init.up.sql** — полный SQL создания таблиц и индексов (из исходных данных).

**Б.2 — GetByDepartmentIDRecursive** — рекурсивный CTE для сотрудников ветки (SQL из исходных данных).

**Б.3 — GetAllWithCounts** — рекурсивный CTE для счётчиков (SQL из исходных данных).

**Б.4 — Обработчик Create (department_handler.go)** — напиши реалистичный Go-код метода Create:

```go
func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req model.Department
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
        return
    }
    dept, err := h.service.Create(r.Context(), req)
    if err != nil {
        var appErr *service.AppError
        if errors.As(err, &appErr) {
            status := service.KindToHTTPStatus(appErr.Kind)
            http.Error(w, fmt.Sprintf(`{"error":"%s: %s"}`, appErr.Kind, appErr.Message), status)
            return
        }
        http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(dept)
}
```

**Б.5 — service/errors.go** — напиши реалистичный Go-код доменных ошибок:

```go
package service

import "net/http"

type ErrorKind string

const (
    KindNotFound     ErrorKind = "not_found"
    KindInvalidInput ErrorKind = "invalid_input"
    KindConflict     ErrorKind = "conflict"
)

type AppError struct {
    Kind    ErrorKind
    Message string
}

func (e *AppError) Error() string {
    return string(e.Kind) + ": " + e.Message
}

func KindToHTTPStatus(k ErrorKind) int {
    switch k {
    case KindNotFound:
        return http.StatusNotFound
    case KindInvalidInput:
        return http.StatusBadRequest
    case KindConflict:
        return http.StatusConflict
    default:
        return http.StatusInternalServerError
    }
}
```

---

## ТРЕБОВАНИЯ К ФОРМАТИРОВАНИЮ .md ФАЙЛА

1. Все заголовки разделов — `## N. Название`
2. Все подразделы — `### N.M Название`  
3. Все таблицы — Markdown-таблицы с заголовком «**Таблица N** — Описание» над ней
4. Все рисунки — блок Mermaid с подписью «**Рисунок N** — Описание» под ним
5. Все блоки кода — с указанием языка (```sql, ```go, ```bash, ```json)
6. Ненумерованные списки — через `-` с отступом
7. Нумерованные списки — `1.`, `2.` и т.д.
8. Курсив через `*текст*`, жирный через `**текст**`
9. Горизонтальный разделитель `---` между крупными секциями (ВВЕДЕНИЕ, ЗАКЛЮЧЕНИЕ, СПИСОК, ПРИЛОЖЕНИЯ)
10. В конце каждого раздела вставить `---`

## ОБЪЁМ

Итоговый .md файл должен содержать не менее **1200 строк**. Каждый подраздел — не менее 3 абзацев связного текста (не считая блоков кода и таблиц). Не пиши сухо — объясняй принятые решения.

## ЯЗЫК

Строго академический русский. Примеры допустимых оборотов:
- «В ходе работы реализован…»
- «Для решения задачи применён подход…»
- «Выбор обоснован тем, что…»
- «Как показано на рисунке N…»
- «Приведённый фрагмент кода демонстрирует…»

Недопустимо: «я написал», «мы сделали», «просто», «в общем-то».
