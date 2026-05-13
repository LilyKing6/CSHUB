# CSHub 文档教程分享平台

## 项目介绍

这是一个功能完整的文档教程分享网站，采用前后端分离架构。

### 技术栈

- **后端**: Go + Gin
- **前端**: Vue 3 + Element Plus
- **数据库**: MySQL
- **部署**: 普通服务器

### 功能特性

1. **用户系统**
   - 用户名/邮箱 + 密码注册登录
   - 找回密码功能
   - 个人资料管理

2. **文章系统**
   - Markdown 文章编辑
   - 分类/标签管理
   - 草稿/发布功能
   - 目录导航

3. **评论系统**
   - 文章评论及回复
   - 划线评论（知乎风格）

4. **搜索**
   - 全文搜索

5. **管理后台**
   - 丰富的系统设置
   - 用户/文章/评论管理

---

## 快速启动

### 1. 环境要求

- Go 1.21+
- Node.js 18+
- MySQL 5.7+

### 2. 后端启动

```bash
cd backend

# 配置数据库连接（可选，环境变量）
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=yourpassword
export DB_NAME=cshub
export JWT_SECRET=your-secret-key

# 启动服务
go run cmd/main.go
```

服务将在 http://localhost:8080 启动

默认管理员账号（首次启动自动创建，请及时修改密码）:
- 用户名: admin
- 邮箱: admin@cshub.com
- 密码: 请查看 `internal/service/user.go` 中的 `InitAdmin` 调用

### 3. 前端启动

```bash
cd frontend

# 安装依赖
npm install

# 开发模式
npm run dev

# 生产构建
npm run build
```

前端将在 http://localhost:5173 启动

### 4. Nginx 配置（生产环境）

```nginx
server {
    listen 80;
    server_name your-domain.com;

    # 前端静态文件
    location / {
        root /var/www/cshub/frontend/dist;
        try_files $uri $uri/ /index.html;
    }

    # API 代理
    location /api {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    # 上传文件
    location /uploads {
        proxy_pass http://127.0.0.1:8080;
    }
}
```

---

## 项目结构

```
CSHub/
├── backend/
│   ├── cmd/
│   │   └── main.go           # 入口文件
│   └── internal/
│       ├── config/            # 配置
│       ├── handler/           # HTTP处理器
│       ├── middleware/        # 中间件
│       ├── model/            # 数据模型
│       ├── repository/       # 数据库操作
│       ├── service/          # 业务逻辑
│       └── utils/            # 工具函数
│
└── frontend/
    ├── src/
    │   ├── api/              # API接口
    │   ├── components/       # 公共组件
    │   ├── composables/      # 组合式函数
    │   ├── layouts/          # 布局
    │   ├── router/           # 路由
    │   ├── stores/           # 状态管理
    │   ├── utils/            # 工具函数
    │   └── views/            # 页面视图
│
└── uploads/                  # 上传文件目录（运行时生成）
```

---

## API 接口文档

### 公开接口

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/auth/register | 用户注册 |
| POST | /api/auth/login | 用户登录 |
| POST | /api/auth/password/reset | 找回密码 |
| POST | /api/auth/password/reset/confirm | 重置密码 |
| GET | /api/articles | 文章列表 |
| GET | /api/articles/:slug | 文章详情 |
| GET | /api/articles/featured | 推荐文章 |
| GET | /api/categories | 分类列表 |
| GET | /api/tags | 标签列表 |
| GET | /api/search | 搜索 |
| GET | /api/settings/site | 站点信息 |

### 需要认证的接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/user/profile | 获取个人资料 |
| PUT | /api/user/profile | 更新个人资料 |
| PUT | /api/user/password | 修改密码 |
| POST | /api/articles | 创建文章 |
| PUT | /api/articles/:id | 更新文章 |
| DELETE | /api/articles/:id | 删除文章 |
| POST | /api/comments | 发表评论 |
| POST | /api/highlight-comments | 划线评论 |
| POST | /api/upload/image | 上传图片 |

### 管理后台接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/admin/users | 用户列表 |
| DELETE | /api/admin/users/:id | 删除用户 |
| GET | /api/admin/articles | 文章列表(管理) |
| POST | /api/admin/categories | 创建分类 |
| POST | /api/admin/tags | 创建标签 |
| GET | /api/admin/comments | 评论列表 |
| GET | /api/admin/settings | 所有设置 |
| POST | /api/admin/settings | 保存设置 |

---

## 配置说明

### 环境变量

| 变量 | 默认值 | 描述 |
|------|--------|------|
| SERVER_PORT | 8080 | 服务端口 |
| GIN_MODE | debug | 运行模式 |
| DB_HOST | localhost | 数据库地址 |
| DB_PORT | 3306 | 数据库端口 |
| DB_USER | root | 数据库用户名 |
| DB_PASSWORD | root | 数据库密码（生产环境请务必修改） |
| DB_NAME | cshub | 数据库名称 |
| DB_CHARSET | utf8mb4 | 字符集 |
| JWT_SECRET | - | JWT密钥（生产环境请务必设置） |
| UPLOAD_DIR | ./uploads | 上传文件目录 |

---

## 许可证

MIT License
