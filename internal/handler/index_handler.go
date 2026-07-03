package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type IndexHandler struct{}

func NewIndexHandler() *IndexHandler {
	return &IndexHandler{}
}

func (h *IndexHandler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.ServeIndex)
}

func (h *IndexHandler) ServeIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(htmlContent))
}

const htmlContent = `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Система администрирования предприятия | Технологическая практика</title>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600;700&family=Outfit:wght@400;500;600;700&display=swap" rel="stylesheet">
    <style>
        :root {
            --bg-main: #0B0F19;
            --bg-card: #1E293B;
            --bg-card-hover: #2E3E56;
            --primary: #6366F1;
            --primary-gradient: linear-gradient(135deg, #6366F1 0%, #8B5CF6 100%);
            --accent: #10B981;
            --text-main: #F1F5F9;
            --text-muted: #94A3B8;
            --border-color: #334155;
            --shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3), 0 8px 10px -6px rgba(0, 0, 0, 0.3);
        }

        * {
            box-sizing: border-box;
            margin: 0;
            padding: 0;
        }

        body {
            font-family: 'Inter', sans-serif;
            background-color: var(--bg-main);
            color: var(--text-main);
            min-height: 100vh;
            display: flex;
            flex-direction: column;
            overflow-x: hidden;
        }

        h1, h2, h3, .brand-title {
            font-family: 'Outfit', sans-serif;
        }

        header {
            background: linear-gradient(180deg, rgba(30, 41, 59, 0.8) 0%, rgba(15, 23, 42, 0) 100%);
            backdrop-filter: blur(10px);
            border-bottom: 1px solid var(--border-color);
            padding: 1.5rem 2rem;
            position: sticky;
            top: 0;
            z-index: 10;
        }

        .header-container {
            max-width: 1400px;
            margin: 0 auto;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }

        .brand-logo {
            display: flex;
            align-items: center;
            gap: 0.75rem;
        }

        .logo-icon {
            width: 40px;
            height: 40px;
            background: var(--primary-gradient);
            border-radius: 12px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-weight: 700;
            color: white;
            box-shadow: 0 0 15px rgba(99, 102, 241, 0.4);
            font-size: 1.25rem;
        }

        .brand-title {
            font-size: 1.5rem;
            font-weight: 700;
            background: var(--primary-gradient);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
        }

        .student-badge {
            background: rgba(99, 102, 241, 0.15);
            border: 1px solid rgba(99, 102, 241, 0.3);
            padding: 0.5rem 1rem;
            border-radius: 9999px;
            font-size: 0.875rem;
            color: #C7D2FE;
            display: flex;
            align-items: center;
            gap: 0.5rem;
        }

        .badge-dot {
            width: 8px;
            height: 8px;
            background-color: var(--accent);
            border-radius: 50%;
            display: inline-block;
            box-shadow: 0 0 8px var(--accent);
        }

        main {
            max-width: 1400px;
            width: 100%;
            margin: 2rem auto;
            padding: 0 2rem;
            flex-grow: 1;
            display: grid;
            grid-template-columns: 350px 1fr;
            gap: 2rem;
        }

        @media (max-width: 900px) {
            main {
                grid-template-columns: 1fr;
            }
        }

        .card {
            background-color: var(--bg-card);
            border: 1px solid var(--border-color);
            border-radius: 16px;
            padding: 1.5rem;
            box-shadow: var(--shadow);
            transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
        }

        .card-header {
            margin-bottom: 1.25rem;
            border-bottom: 1px solid var(--border-color);
            padding-bottom: 0.75rem;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }

        .card-title {
            font-size: 1.25rem;
            font-weight: 600;
            color: var(--text-main);
        }

        .meta-info {
            display: flex;
            flex-direction: column;
            gap: 0.75rem;
            margin-bottom: 1.5rem;
            padding: 1rem;
            background: rgba(30, 41, 59, 0.4);
            border-radius: 12px;
            border: 1px solid rgba(255, 255, 255, 0.05);
        }

        .meta-item {
            font-size: 0.875rem;
            display: flex;
            justify-content: space-between;
        }

        .meta-label {
            color: var(--text-muted);
        }

        .meta-val {
            font-weight: 500;
            color: var(--text-main);
        }

        /* Department Tree Styling */
        .tree-container {
            overflow-y: auto;
            max-height: 500px;
            padding-right: 0.5rem;
        }

        .tree-node {
            margin-left: 1.25rem;
            position: relative;
        }

        .tree-node::before {
            content: '';
            position: absolute;
            left: -10px;
            top: 12px;
            width: 10px;
            height: 1px;
            background-color: var(--border-color);
        }

        .tree-node::after {
            content: '';
            position: absolute;
            left: -10px;
            top: 0;
            width: 1px;
            height: 100%;
            background-color: var(--border-color);
        }

        .tree-node:last-child::after {
            height: 12px;
        }

        .tree-root > .tree-node {
            margin-left: 0;
        }

        .tree-root > .tree-node::before,
        .tree-root > .tree-node::after {
            display: none;
        }

        .node-content {
            display: flex;
            align-items: center;
            justify-content: space-between;
            padding: 0.6rem 0.8rem;
            border-radius: 8px;
            cursor: pointer;
            transition: all 0.2s ease;
            user-select: none;
            margin-bottom: 0.25rem;
            border: 1px solid transparent;
        }

        .node-content:hover {
            background-color: rgba(99, 102, 241, 0.1);
            border-color: rgba(99, 102, 241, 0.2);
        }

        .node-content.active {
            background: var(--primary-gradient);
            box-shadow: 0 4px 12px rgba(99, 102, 241, 0.2);
        }

        .node-title-group {
            display: flex;
            align-items: center;
            gap: 0.5rem;
        }

        .node-arrow {
            width: 16px;
            height: 16px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 0.75rem;
            color: var(--text-muted);
            transition: transform 0.2s ease;
        }

        .node-content.active .node-arrow,
        .node-content.active .node-text,
        .node-content.active .node-count {
            color: white;
        }

        .node-arrow.expanded {
            transform: rotate(90deg);
        }

        .node-text {
            font-size: 0.9rem;
            font-weight: 500;
            color: var(--text-main);
        }

        .node-count {
            font-size: 0.75rem;
            color: var(--text-muted);
            background: rgba(255, 255, 255, 0.05);
            padding: 0.15rem 0.5rem;
            border-radius: 999px;
            border: 1px solid rgba(255, 255, 255, 0.1);
        }

        .node-content.active .node-count {
            background: rgba(255, 255, 255, 0.2);
            border-color: transparent;
        }

        /* Detail Panel Styling */
        .detail-panel {
            display: flex;
            flex-direction: column;
            gap: 2rem;
        }

        .empty-state {
            display: flex;
            flex-direction: column;
            align-items: center;
            justify-content: center;
            height: 100%;
            padding: 4rem 2rem;
            color: var(--text-muted);
            text-align: center;
        }

        .empty-icon {
            font-size: 3rem;
            margin-bottom: 1.5rem;
            background: var(--primary-gradient);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            animation: float 3s ease-in-out infinite;
        }

        @keyframes float {
            0%, 100% { transform: translateY(0); }
            50% { transform: translateY(-10px); }
        }

        .dept-title-large {
            font-size: 1.75rem;
            font-weight: 700;
            margin-bottom: 0.5rem;
            color: var(--text-main);
        }

        .detail-stats {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 1.5rem;
            margin-bottom: 2rem;
        }

        .stat-card {
            background: rgba(30, 41, 59, 0.4);
            border: 1px solid var(--border-color);
            border-radius: 12px;
            padding: 1.25rem;
            display: flex;
            flex-direction: column;
            gap: 0.5rem;
        }

        .stat-num {
            font-size: 2rem;
            font-weight: 700;
            color: var(--primary);
        }

        .stat-label {
            font-size: 0.875rem;
            color: var(--text-muted);
        }

        /* Table Styling */
        .table-wrapper {
            width: 100%;
            overflow-x: auto;
            border-radius: 12px;
            border: 1px solid var(--border-color);
        }

        table {
            width: 100%;
            border-collapse: collapse;
            text-align: left;
            font-size: 0.925rem;
        }

        th {
            background-color: rgba(30, 41, 59, 0.8);
            color: var(--text-muted);
            font-weight: 600;
            padding: 1rem;
            border-bottom: 1px solid var(--border-color);
            text-transform: uppercase;
            font-size: 0.75rem;
            letter-spacing: 0.05em;
        }

        td {
            padding: 1rem;
            border-bottom: 1px solid var(--border-color);
            color: var(--text-main);
        }

        tr:last-child td {
            border-bottom: none;
        }

        tr {
            transition: background-color 0.2s ease;
        }

        tr:hover td {
            background-color: rgba(255, 255, 255, 0.02);
        }

        .emp-badge {
            display: inline-block;
            background: rgba(16, 185, 129, 0.1);
            color: var(--accent);
            border: 1px solid rgba(16, 185, 129, 0.2);
            padding: 0.15rem 0.5rem;
            border-radius: 6px;
            font-size: 0.8rem;
            font-weight: 500;
        }

        /* Toggle Button Group */
        .toggle-group {
            display: flex;
            background: rgba(30, 41, 59, 0.6);
            padding: 0.25rem;
            border-radius: 8px;
            border: 1px solid var(--border-color);
            margin-bottom: 1.5rem;
            align-self: flex-start;
        }

        .toggle-btn {
            background: transparent;
            border: none;
            color: var(--text-muted);
            padding: 0.5rem 1rem;
            border-radius: 6px;
            cursor: pointer;
            font-size: 0.85rem;
            font-weight: 500;
            transition: all 0.2s ease;
        }

        .toggle-btn.active {
            background: var(--bg-card);
            color: var(--primary);
            box-shadow: 0 2px 6px rgba(0, 0, 0, 0.15);
        }

        /* API Docs */
        .api-section {
            grid-column: 1 / -1;
            margin-top: 2rem;
        }

        .api-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
            gap: 1.25rem;
            margin-top: 1.25rem;
        }

        .api-item {
            background: rgba(30, 41, 59, 0.3);
            border: 1px solid var(--border-color);
            border-radius: 12px;
            padding: 1rem;
            display: flex;
            flex-direction: column;
            gap: 0.5rem;
        }

        .api-meta {
            display: flex;
            gap: 0.75rem;
            align-items: center;
        }

        .api-method {
            padding: 0.25rem 0.6rem;
            border-radius: 6px;
            font-size: 0.75rem;
            font-weight: 700;
            color: white;
            text-transform: uppercase;
        }

        .api-method.get { background-color: #2563EB; }
        .api-method.post { background-color: #059669; }
        .api-method.put { background-color: #D97706; }
        .api-method.delete { background-color: #DC2626; }

        .api-path {
            font-family: monospace;
            font-size: 0.9rem;
            font-weight: 600;
            color: var(--text-main);
        }

        .api-desc {
            font-size: 0.825rem;
            color: var(--text-muted);
        }

        footer {
            border-top: 1px solid var(--border-color);
            padding: 1.5rem;
            text-align: center;
            color: var(--text-muted);
            font-size: 0.85rem;
            background-color: rgba(15, 23, 42, 0.6);
            margin-top: 4rem;
        }

        /* Scrollbar customization */
        ::-webkit-scrollbar {
            width: 6px;
            height: 6px;
        }
        ::-webkit-scrollbar-track {
            background: transparent;
        }
        ::-webkit-scrollbar-thumb {
            background: var(--border-color);
            border-radius: 3px;
        }
        ::-webkit-scrollbar-thumb:hover {
            background: var(--text-muted);
        }
    </style>
</head>
<body>
    <header>
        <div class="header-container">
            <div class="brand-logo">
                <div class="logo-icon">Go</div>
                <div>
                    <h1 class="brand-title">Enterprise Service</h1>
                    <p style="font-size: 0.75rem; color: var(--text-muted);">Система управления структурой</p>
                </div>
            </div>
            <div class="student-badge">
                <span class="badge-dot"></span>
                <span>Колоколов А.С. | 6302-010302D</span>
            </div>
        </div>
    </header>

    <main>
        <!-- Left Sidebar: Info and Tree -->
        <div style="display: flex; flex-direction: column; gap: 1.5rem;">
            <div class="card">
                <div class="card-header">
                    <h2 class="card-title">О проекте</h2>
                </div>
                <div class="meta-info">
                    <div class="meta-item">
                        <span class="meta-label">Практика:</span>
                        <span class="meta-val" style="text-align: right;">Технологическая</span>
                    </div>
                    <div class="meta-item">
                        <span class="meta-label">Организация:</span>
                        <span class="meta-val">ООО «Медиасофт Мобайл»</span>
                    </div>
                    <div class="meta-item">
                        <span class="meta-label">СУБД:</span>
                        <span class="meta-val">PostgreSQL</span>
                    </div>
                    <div class="meta-item">
                        <span class="meta-label">Язык:</span>
                        <span class="meta-val">Go (Golang)</span>
                    </div>
                </div>
            </div>

            <div class="card" style="flex-grow: 1;">
                <div class="card-header">
                    <h2 class="card-title">Иерархия подразделений</h2>
                </div>
                <div class="tree-container">
                    <div id="dept-tree" class="tree-root">
                        <div style="padding: 1rem; text-align: center; color: var(--text-muted); font-size: 0.9rem;">
                            Загрузка дерева...
                        </div>
                    </div>
                </div>
            </div>
        </div>

        <!-- Right Side: Details & Employees -->
        <div id="detail-card" class="card">
            <div class="empty-state">
                <div class="empty-icon">🏢</div>
                <h3>Подразделение не выбрано</h3>
                <p style="margin-top: 0.5rem; max-width: 400px;">Выберите подразделение из иерархического дерева слева, чтобы просмотреть его характеристики и список сотрудников.</p>
            </div>
        </div>

        <!-- API Docs section -->
        <div class="card api-section">
            <div class="card-header">
                <h2 class="card-title">Документация REST API (Спецификация маршрутов)</h2>
            </div>
            <div class="api-grid">
                <div class="api-item">
                    <div class="api-meta">
                        <span class="api-method get">GET</span>
                        <span class="api-path">/departments</span>
                    </div>
                    <div class="api-desc">Получить полный плоский список подразделений с вычисленными счетчиками сотрудников (count_direct и count_total).</div>
                </div>
                <div class="api-item">
                    <div class="api-meta">
                        <span class="api-method post">POST</span>
                        <span class="api-path">/departments</span>
                    </div>
                    <div class="api-desc">Создать новое подразделение. Принимает JSON с полями "name" и "parent_id" (опционально).</div>
                </div>
                <div class="api-item">
                    <div class="api-meta">
                        <span class="api-method get">GET</span>
                        <span class="api-path">/departments/{id}</span>
                    </div>
                    <div class="api-desc">Получить подробную информацию о подразделении по его идентификатору ID.</div>
                </div>
                <div class="api-item">
                    <div class="api-meta">
                        <span class="api-method put">PUT</span>
                        <span class="api-path">/departments/{id}</span>
                    </div>
                    <div class="api-desc">Изменить подразделение (название name и родителя parent_id). Исключает циклы в дереве.</div>
                </div>
                <div class="api-item">
                    <div class="api-meta">
                        <span class="api-method delete">DELETE</span>
                        <span class="api-path">/departments/{id}</span>
                    </div>
                    <div class="api-desc">Удалить подразделение и все его дочерние узлы и сотрудников (каскадно).</div>
                </div>
                <div class="api-item">
                    <div class="api-meta">
                        <span class="api-method post">POST</span>
                        <span class="api-path">/employees</span>
                    </div>
                    <div class="api-desc">Добавить нового сотрудника. Принимает JSON: "first_name", "last_name", "position", "hire_year", "department_id".</div>
                </div>
                <div class="api-item">
                    <div class="api-meta">
                        <span class="api-method get">GET</span>
                        <span class="api-path">/departments/{id}/employees</span>
                    </div>
                    <div class="api-desc">Получить сотрудников, которые работают непосредственно в указанном подразделении.</div>
                </div>
                <div class="api-item">
                    <div class="api-meta">
                        <span class="api-method get">GET</span>
                        <span class="api-path">/departments/{id}/employees/all</span>
                    </div>
                    <div class="api-desc">Получить сотрудников подразделения и всех его дочерних подразделений (рекурсивный обход WITH RECURSIVE).</div>
                </div>
                <div class="api-item">
                    <div class="api-meta">
                        <span class="api-method put">PUT</span>
                        <span class="api-path">/employees/{id}</span>
                    </div>
                    <div class="api-desc">Обновить информацию о сотруднике по ID (имя, фамилия, должность, год приема, отдел).</div>
                </div>
                <div class="api-item">
                    <div class="api-meta">
                        <span class="api-method delete">DELETE</span>
                        <span class="api-path">/employees/{id}</span>
                    </div>
                    <div class="api-desc">Удалить запись о сотруднике из базы данных.</div>
                </div>
            </div>
        </div>
    </main>

    <footer>
        <p>&copy; 2026 А.С. Колоколов. Самарский национальный исследовательский университет имени академика С.П. Королева.</p>
        <p style="font-size: 0.75rem; margin-top: 0.5rem; color: #64748B;">Разработано в рамках прохождения производственной технологической практики.</p>
    </footer>

    <script>
        let departments = [];
        let activeDeptId = null;
        let viewMode = 'all'; // 'direct' or 'all'

        // Fetch departments on load
        window.addEventListener('DOMContentLoaded', () => {
            fetchDepartments();
        });

        function fetchDepartments() {
            fetch('/departments')
                .then(res => {
                    if (!res.ok) throw new Error("HTTP error " + res.status);
                    return res.json();
                })
                .then(data => {
                    departments = data;
                    renderTree();
                })
                .catch(err => {
                    console.error("Error loading departments:", err);
                    document.getElementById('dept-tree').innerHTML = 
                        '<div style="color: #EF4444; padding: 1rem; text-align: center;">Ошибка при загрузке структуры данных. Проверьте запуск сервера и БД.</div>';
                });
        }

        function buildTree(list) {
            const tempMap = {};
            const roots = [];

            list.forEach(node => {
                tempMap[node.id] = { ...node, children: [] };
            });

            list.forEach(node => {
                const parentId = node.parent_id;
                if (parentId && tempMap[parentId]) {
                    tempMap[parentId].children.push(tempMap[node.id]);
                } else {
                    roots.push(tempMap[node.id]);
                }
            });

            return roots;
        }

        function renderTree() {
            const treeData = buildTree(departments);
            const container = document.getElementById('dept-tree');
            container.innerHTML = '';
            
            if (treeData.length === 0) {
                container.innerHTML = '<div style="color: var(--text-muted); text-align: center; padding: 1rem;">Подразделения не найдены.</div>';
                return;
            }

            treeData.forEach(rootNode => {
                container.appendChild(createTreeNodeElement(rootNode));
            });
        }

        function createTreeNodeElement(node) {
            const nodeEl = document.createElement('div');
            nodeEl.className = 'tree-node';

            const contentEl = document.createElement('div');
            contentEl.className = 'node-content';
            if (node.id === activeDeptId) {
                contentEl.classList.add('active');
            }

            const titleGroup = document.createElement('div');
            titleGroup.className = 'node-title-group';

            const arrow = document.createElement('span');
            arrow.className = 'node-arrow';
            if (node.children && node.children.length > 0) {
                arrow.innerHTML = '▶';
                arrow.classList.add('expanded');
            } else {
                arrow.innerHTML = '•';
                arrow.style.opacity = '0.5';
            }

            const text = document.createElement('span');
            text.className = 'node-text';
            text.textContent = node.name;

            titleGroup.appendChild(arrow);
            titleGroup.appendChild(text);

            const count = document.createElement('span');
            count.className = 'node-count';
            count.textContent = node.count_total;

            contentEl.appendChild(titleGroup);
            contentEl.appendChild(count);
            nodeEl.appendChild(contentEl);

            const childrenContainer = document.createElement('div');
            childrenContainer.className = 'node-children';
            childrenContainer.style.display = 'block';

            if (node.children && node.children.length > 0) {
                node.children.forEach(child => {
                    childrenContainer.appendChild(createTreeNodeElement(child));
                });
            }
            nodeEl.appendChild(childrenContainer);

            // Click node behavior
            contentEl.addEventListener('click', (e) => {
                e.stopPropagation();
                
                // Toggle children if clicking arrow icon area
                if (e.target === arrow && node.children.length > 0) {
                    if (childrenContainer.style.display === 'block') {
                        childrenContainer.style.display = 'none';
                        arrow.innerHTML = '▶';
                        arrow.classList.remove('expanded');
                    } else {
                        childrenContainer.style.display = 'block';
                        arrow.innerHTML = '▼';
                        arrow.classList.add('expanded');
                    }
                    return;
                }

                // Normal select node
                document.querySelectorAll('.node-content').forEach(el => el.classList.remove('active'));
                contentEl.classList.add('active');
                activeDeptId = node.id;
                showDepartmentDetails(node);
            });

            // Set arrow state on initial load
            if (node.children && node.children.length > 0) {
                arrow.innerHTML = '▼';
            }

            return nodeEl;
        }

        function showDepartmentDetails(node) {
            const panel = document.getElementById('detail-card');
            
            panel.innerHTML = '<div>' +
                '    <h2 class="dept-title-large" id="dept-name-title">' + node.name + '</h2>' +
                '    <p style="color: var(--text-muted); font-size: 0.875rem;">Идентификатор подразделения (ID): ' + node.id + '</p>' +
                '</div>' +
                '<div class="detail-stats" style="margin-top: 1.5rem;">' +
                '    <div class="stat-card">' +
                '        <span class="stat-num">' + node.count_direct + '</span>' +
                '        <span class="stat-label">Сотрудники подразделения (прямые)</span>' +
                '    </div>' +
                '    <div class="stat-card">' +
                '        <span class="stat-num">' + node.count_total + '</span>' +
                '        <span class="stat-label">Всего сотрудников (с учетом дочерних)</span>' +
                '    </div>' +
                '</div>' +
                '<div style="border-top: 1px solid var(--border-color); padding-top: 1.5rem;">' +
                '    <h3 style="font-size: 1.1rem; margin-bottom: 1rem; font-weight: 600;">Состав сотрудников</h3>' +
                '    <div class="toggle-group">' +
                '        <button class="toggle-btn ' + (viewMode === 'all' ? 'active' : '') + '" onclick="changeViewMode(\'all\')">Все с подчиненными отделениями</button>' +
                '        <button class="toggle-btn ' + (viewMode === 'direct' ? 'active' : '') + '" onclick="changeViewMode(\'direct\')">Только прямые сотрудники</button>' +
                '    </div>' +
                '    <div class="table-wrapper">' +
                '        <table id="employees-table">' +
                '            <thead>' +
                '                <tr>' +
                '                    <th>ID</th>' +
                '                    <th>Имя и Фамилия</th>' +
                '                    <th>Должность</th>' +
                '                    <th>Год приема</th>' +
                '                </tr>' +
                '            </thead>' +
                '            <tbody id="employees-list">' +
                '                <tr>' +
                '                    <td colspan="4" style="text-align: center; color: var(--text-muted); padding: 2rem;">Загрузка списка сотрудников...</td>' +
                '                </tr>' +
                '            </tbody>' +
                '        </table>' +
                '    </div>' +
                '</div>';

            fetchEmployees();
        }

        function changeViewMode(mode) {
            viewMode = mode;
            // Update active states
            const buttons = document.querySelectorAll('.toggle-btn');
            if (buttons.length >= 2) {
                buttons[0].className = 'toggle-btn ' + (mode === 'all' ? 'active' : '');
                buttons[1].className = 'toggle-btn ' + (mode === 'direct' ? 'active' : '');
            }
            fetchEmployees();
        }

        function fetchEmployees() {
            if (!activeDeptId) return;
            const endpoint = viewMode === 'all' 
                ? '/departments/' + activeDeptId + '/employees/all' 
                : '/departments/' + activeDeptId + '/employees';
                
            const listContainer = document.getElementById('employees-list');
            
            fetch(endpoint)
                .then(res => {
                    if (!res.ok) throw new Error("HTTP error " + res.status);
                    return res.json();
                })
                .then(data => {
                    listContainer.innerHTML = '';
                    if (!data || data.length === 0) {
                        listContainer.innerHTML = 
                            '<tr>' +
                            '    <td colspan="4" style="text-align: center; color: var(--text-muted); padding: 2rem;">Нет сотрудников в этом подразделении.</td>' +
                            '</tr>';
                        return;
                    }

                    data.forEach(emp => {
                        const tr = document.createElement('tr');
                        tr.innerHTML = 
                            '<td style="color: var(--text-muted); font-weight: 500;">' + emp.id + '</td>' +
                            '<td style="font-weight: 600;">' + emp.first_name + ' ' + emp.last_name + '</td>' +
                            '<td><span class="emp-badge">' + emp.position + '</span></td>' +
                            '<td>' + emp.hire_year + ' г.</td>';
                        listContainer.appendChild(tr);
                    });
                })
                .catch(err => {
                    console.error("Error loading employees:", err);
                    listContainer.innerHTML = 
                        '<tr>' +
                        '    <td colspan="4" style="text-align: center; color: #EF4444; padding: 2rem;">Ошибка загрузки списка сотрудников.</td>' +
                        '</tr>';
                });
        }
    </script>
</body>
</html>
`
