### **全自动化 AI 内容生成与发布平台：系统构建说明**

### **1. 系统概述与顶层架构**

该系统是一个多租户、基于 Web 的自动化内容处理平台。用户可以通过图形化界面，以分步向导的形式创建和管理内容处理任务。每个任务都将按照用户配置的周期，自动执行“信息获取、筛选、处理、生成、发布”的完整流水线。

架构原则与设计哲学
后端：稳健、高效、可扩展。采用Go语言，充分利用其高并发性能处理I/O密集型任务（如API请求、信息抓取）。后端服务采用模块化设计，将API、业务逻辑、数据访问和任务调度明确分离，确保代码的清晰度和可维护性。
前端：简洁、商务、体验至上。遵循“少即是多”的设计原则，采用Element Plus组件库构建具有一致性、专业性的商务界面。通过合理的布局、充足的留白、清晰的视觉层级和柔和的动效，为用户提供流畅、直观、无干扰的操作体验。
数据驱动：所有任务配置、执行状态和结果均持久化存储，为未来的数据分析和功能迭代提供基础。
安全第一：从用户认证、API防护到数据存储，全程贯彻安全设计理念。

**顶层架构**：

模块	技术/框架	选型理由
后端	Go 1.2x, Gin, GORM	高性能、高并发特性完美契合任务调度与执行的需求。Gin框架轻量且高效，GORM简化了数据库交互。
前端	Vue 3, Vite, Element Plus, Pinia	Vue 3的组合式API提升了代码组织能力。Vite提供极速的开发体验。Element Plus提供了一套高质量的、符合商务审美的UI组件。Pinia是官方推荐的状态管理器，轻量且直观。
数据库	MySQL 8.0+	成熟稳定，社区支持广泛，拥有成熟的备份、恢复和高可用方案。对JSON数据类型的良好支持也满足了存储复杂配置的需求。
任务调度	gocron/gocron	Go生态中功能强大且流行的库，支持Cron表达式和动态任务管理，与本项目需求高度契合。
部署	Docker, Docker Compose	实现开发、测试、生产环境的一致性，简化部署和运维流程。



---

### **2. 技术栈选型**

*   **后端**: Go 1.2x
    *   Web 框架: `Gin` 或 `Echo` (轻量级、高性能)
    *   数据库 ORM: `GORM` (简化数据库操作)
    *   任务调度: `gocron/gocron` (功能强大，支持 Cron 表达式)
    *   PDF 生成: `jung-kurt/gofpdf`
*   **前端**:
    *   框架: `Vue.js 3` (Composition API) 或 `React.js`
    *   UI 库: `Element Plus` (for Vue) 或 `Ant Design` (for React)，以快速构建商务简洁风格的界面。
    *   状态管理: `Pinia` (for Vue) 或 `Redux Toolkit` (for React)
*   **数据库**: `PostgreSQL 15+`
*   **部署**: `Docker` & `Docker Compose` (便于环境隔离和一键部署)

---

### **3. 后端系统设计 (Go)**

后端是系统的核心，分为 API 服务和任务调度器两部分。

#### **3.1 数据库 Schema 设计**

```sql
-- 用户表: 存储用户信息
CREATE TABLE `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  `username` VARCHAR(255) NOT NULL UNIQUE,
  `password_hash` VARCHAR(255) NOT NULL,
  `created_at` DATETIME(6) DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` DATETIME(6) DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 任务主表: 存储任务的核心元信息
CREATE TABLE `tasks` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `name` VARCHAR(255) NOT NULL,
  `description` TEXT,
  `schedule_type` ENUM('simple', 'cron') NOT NULL DEFAULT 'simple',
  `cron_expression` VARCHAR(255),
  `is_active` BOOLEAN DEFAULT TRUE,
  `created_at` DATETIME(6) DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` DATETIME(6) DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 任务配置表: 一对一关联任务主表，存储详细的五步配置
CREATE TABLE `task_configurations` (
  `task_id` BIGINT UNSIGNED NOT NULL PRIMARY KEY,
  `rss_sources` JSON, -- 存储 ["url1", "url2"]
  `filter_llm_prompt` TEXT,
  `filter_keywords` JSON, -- 存储 ["kw1", "kw2"]
  `filter_time_range_hours` INT UNSIGNED,
  `process_llm_prompt` TEXT,
  `output_language` VARCHAR(50),
  `style_keywords` JSON,
  `output_format` ENUM('markdown_folder', 'pdf') NOT NULL DEFAULT 'markdown_folder',
  `publish_email_to` JSON,
  `publish_webhook_url` VARCHAR(2048),
  `publish_platform_config` JSON,
  FOREIGN KEY (`task_id`) REFERENCES `tasks`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 任务执行日志表: 记录每一次任务的执行情况
CREATE TABLE `task_runs` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  `task_id` BIGINT UNSIGNED NOT NULL,
  `status` ENUM('running', 'success', 'failed') NOT NULL,
  `log_message` MEDIUMTEXT,
  `started_at` DATETIME(6),
  `finished_at` DATETIME(6),
  FOREIGN KEY (`task_id`) REFERENCES `tasks`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 创建索引以优化查询性能
CREATE INDEX idx_tasks_user_id ON tasks(user_id);
CREATE INDEX idx_task_runs_task_id ON task_runs(task_id);
```

#### **3.2 API 设计**

提供 RESTful API 供前端调用。

*   `POST /api/auth/register` - 用户注册
*   `POST /api/auth/login` - 用户登录
*   `GET /api/tasks` - 获取当前用户的所有任务 (支持分页)
*   `POST /api/tasks` - 创建一个新任务 (接收所有步骤的配置)
*   `GET /api/tasks/{id}` - 获取特定任务的详细配置
*   `PUT /api/tasks/{id}` - 更新一个现有任务
*   `DELETE /api/tasks/{id}` - 删除一个任务
*   `GET /api/tasks/{id}/runs` - 获取任务的执行历史

#### **3.3 核心模块**

1.  **用户认证模块**: 使用 JWT (JSON Web Tokens) 进行无状态认证。
2.  **任务管理模块**: 实现对任务的增删改查 API。
3.  **调度器模块**:
    *   系统启动时，加载所有 `is_active=true` 的任务。
    *   使用 `gocron` 为每个任务注册一个调度作业。
    *   当任务被更新或禁用时，动态地更新或移除调度器中的作业。
4.  **任务执行器模块**: 这是实际执行流水线的模块，被调度器触发。
    *   它将根据 `task_id` 从数据库加载完整的任务配置。
    *   **串行执行**你定义的五个步骤，并记录详细日志。

---

### **4. 前端系统设计**

前端提供一个清晰、流畅的用户体验来管理复杂的任务配置。

#### **4.1 页面规划**

1.  **登录/注册页**: 简洁的表单页面。
2.  **主控台 (Dashboard)**:
    *   **任务列表页**: 系统的默认页面。使用分页表格展示用户创建的所有任务，包含任务名称、状态、下次执行时间、操作按钮（编辑、删除、查看日志）。
    *   **新建任务按钮**: 跳转到任务创建流程。

3.  **新建/编辑任务页 (核心页面)**:
    *   采用**分步式向导 (Wizard)** 界面，顶部有步骤条（Step 1 -> Step 2 -> ...），清晰地指示当前进度。
    *   每一步都是一个独立的表单，用户填写完毕后点击“下一步”。
    *   所有步骤的数据都保存在前端状态管理器中，直到最后一步才提交给后端。

#### **4.2 分步向导 (Wizard) 流程详解**

*   **第一步: 基本信息**
    *   **表单项**:
        *   任务名称 (文本输入框)
        *   任务描述 (多行文本域)
        *   重复周期 (单选按钮组: "每天一次", "每周一次", "每月一次" | "自定义 Cron 表达式")。选择后者时，出现一个 Cron 表达式输入框。
    *   **操作**: "下一步" 按钮。

*   **第二步: 信息获取 (Data Acquisition)**
    *   **表单项**:
        *   一个动态列表，用户可以添加或删除 RSS Feed URL 输入框。支持配置多个源。
    *   **操作**: "上一步", "下一步" 按钮。

*   **第三步: 内容筛选 (Content Filtering)**
    *   **表单项**:
        *   内容筛选提示词 (LLM Prompt) (多行文本域，可提供默认模板)
        *   过滤关键字 (标签输入框，可输入多个关键字)
        *   过滤时间范围 (下拉选择框: "过去24小时", "过去3天", "过去一周")
    *   **操作**: "上一步", "下一步" 按钮。

*   **第四步: 内容处理 (Content Processing)**
    *   **表单项**:
        *   内容生成提示词 (LLM Prompt) (多行文本域)
        *   输出语言 (下拉选择框: "中文", "英文")
        *   风格关键字 (标签输入框，如 "专业", "通俗易懂")
        *   输出格式 (单选按钮: "Markdown 文件夹", "PDF 文件")
    *   **操作**: "上一步", "下一步" 按钮。

*   **第五步: 内容发布**
    *   **表单项**:
        *   发送到邮箱 (动态列表，可添加多个邮箱地址)
        *   Webhook 通知 (URL 输入框)
        *   (占位) 发布的平台 (未来扩展区域)
    *   **操作**: "上一步", "**保存任务**" 按钮。点击保存后，将所有步骤的数据整合为一个 JSON 对象，通过 API 发送给后端。

---

### **5. 开发与实施路线图**

1.  **阶段一：后端基础与核心逻辑**
    *   完成数据库 Schema 设计，并使用 GORM 创建模型。
    *   实现用户注册、登录和 JWT 认证。
    *   实现任务的增删改查 API，**但不实现调度逻辑**。
    *   编写一个**可独立运行**的 `Task Runner` 服务，该服务接收一个任务 ID 作为参数，并完整执行一次“获取->筛选->处理->生成->发布”的流程。这是为了优先验证核心业务逻辑。

2.  **阶段二：前端界面开发**
    *   搭建前端项目框架。
    *   开发登录/注册页面。
    *   开发主控台的任务列表和分页功能。
    *   **重点开发**分步式任务创建/编辑向导页面，并与后端的任务 API 对接。

3.  **阶段三：前后端联调与调度器集成**
    *   将阶段一中开发的 `Task Runner` 服务与 `gocron` 调度器集成。
    *   实现系统启动时加载任务、API 更新任务时动态调整调度的逻辑。
    *   实现任务执行日志的记录和查询 API。
    *   前端开发任务执行日志的展示页面。

4.  **阶段四：部署与优化**
    *   编写 Dockerfile 和 docker-compose.yml。
    *   在服务器上部署应用。
    *   进行系统测试，优化性能，处理边界情况（如 RSS 无法访问、LLM API 超时等）。
    *   添加必要的监控和告警。

这份构建说明为你提供了一个从架构、技术选型到具体模块设计、再到实施步骤的完整蓝图。它融合了你对后台自动化流程和前台精细化管理的所有需求，具备高可行性和扩展性。