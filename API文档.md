# WeKnora 完整 API 文档

## 目录

- [1. 概述](#1-概述)
- [2. 认证与授权](#2-认证与授权)
- [3. 统一响应格式](#3-统一响应格式)
- [4. 错误码体系](#4-错误码体系)
- [5. API 接口列表](#5-api-接口列表)
  - [5.1 认证模块 (Auth)](#51-认证模块-auth)
  - [5.2 租户管理 (Tenant)](#52-租户管理-tenant)
  - [5.3 租户成员管理 (Tenant Member)](#53-租户成员管理-tenant-member)
  - [5.4 租户邀请管理 (Tenant Invitation)](#54-租户邀请管理-tenant-invitation)
  - [5.5 审计日志 (Audit Log)](#55-审计日志-audit-log)
  - [5.6 知识库管理 (Knowledge Base)](#56-知识库管理-knowledge-base)
  - [5.7 知识管理 (Knowledge)](#57-知识管理-knowledge)
  - [5.8 分块管理 (Chunk)](#58-分块管理-chunk)
  - [5.9 会话管理 (Session)](#59-会话管理-session)
  - [5.10 聊天问答 (Chat)](#510-聊天问答-chat)
  - [5.11 消息管理 (Message)](#511-消息管理-message)
  - [5.12 模型管理 (Model)](#512-模型管理-model)
  - [5.13 智能体管理 (Agent)](#513-智能体管理-agent)
  - [5.14 FAQ 管理](#514-faq-管理)
  - [5.15 标签管理 (Tag)](#515-标签管理-tag)
  - [5.16 MCP 服务管理](#516-mcp-服务管理)
  - [5.17 网络搜索 (Web Search)](#517-网络搜索-web-search)
  - [5.18 向量存储 (Vector Store)](#518-向量存储-vector-store)
  - [5.19 组织管理 (Organization)](#519-组织管理-organization)
  - [5.20 数据源管理 (Data Source)](#520-数据源管理-data-source)
  - [5.21 Wiki 页面管理](#521-wiki-页面管理)
  - [5.22 IM 渠道管理](#522-im-渠道管理)
  - [5.23 Embed 渠道管理](#523-embed-渠道管理)
  - [5.24 系统管理 (System)](#524-系统管理-system)
  - [5.25 初始化管理 (Initialization)](#525-初始化管理-initialization)
  - [5.26 评估 (Evaluation)](#526-评估-evaluation)
  - [5.27 技能管理 (Skill)](#527-技能管理-skill)
  - [5.28 用户收藏 (User Favorite)](#528-用户收藏-user-favorite)
  - [5.29 文件服务 (File)](#529-文件服务-file)
  - [5.30 WeKnoraCloud](#530-weknoracloud)
- [6. 通用数据模型](#6-通用数据模型)

---

## 1. 概述

WeKnora 是一个企业级知识管理与智能问答平台，提供知识库管理、文档解析、向量检索、智能体对话等能力。

**基础信息：**

| 项目 | 说明 |
|------|------|
| 基础 URL | `http://<host>:<port>/api/v1` |
| 协议 | HTTP/HTTPS |
| 数据格式 | JSON |
| 认证方式 | Bearer Token (JWT) / API Key |
| SSE 流式 | 聊天接口使用 Server-Sent Events |

---

## 2. 认证与授权

### 2.1 认证方式

系统支持两种认证方式：

**Bearer Token (JWT)：**
```
Authorization: Bearer <access_token>
```

**API Key：**
```
Authorization: Bearer <api_key>
```

### 2.2 RBAC 角色体系

| 角色 | 级别 | 说明 |
|------|------|------|
| SystemAdmin | 系统级 | 系统管理员，可管理全局设置 |
| Owner | 租户级 | 租户所有者，可管理成员和删除租户 |
| Admin | 租户级 | 管理员，可管理模型、MCP 服务等 |
| Contributor | 租户级 | 贡献者，可创建知识库、智能体等 |
| Viewer | 租户级 | 查看者，只读访问，可进行聊天 |

### 2.3 权限守卫类型

- **角色守卫**: Viewer / Contributor / Admin / Owner / SystemAdmin
- **所有权守卫**: OwnedKBOrAdmin / OwnedAgentOrAdmin / OwnedChunkKBOrAdmin / OwnedWikiKBOrAdmin

---

## 3. 统一响应格式

### 3.1 成功响应

```json
{
  "success": true,
  "data": { ... },
  "message": "操作成功"
}
```

### 3.2 分页响应

```json
{
  "success": true,
  "data": [ ... ],
  "total": 100,
  "page": 1,
  "page_size": 20
}
```

### 3.3 错误响应

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "参数校验失败",
    "details": "字段 xxx 不能为空"
  }
}
```

---

## 4. 错误码体系

### 4.1 HTTP 状态码

| 状态码 | 说明 |
|--------|------|
| 200 | 请求成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 401 | 未认证 / Token 无效 |
| 403 | 无权限 (RBAC 限制) |
| 404 | 资源不存在 |
| 409 | 资源冲突（如重复文件） |
| 500 | 服务器内部错误 |
| 503 | 服务不可用 |

### 4.2 业务错误码

| 错误码 | 说明 |
|--------|------|
| `duplicate_file` | 重复文件 |
| `duplicate_url` | 重复 URL |
| `VALIDATION_ERROR` | 参数校验失败 |
| `UNAUTHORIZED` | 未认证 |
| `FORBIDDEN` | 无权限 |
| `NOT_FOUND` | 资源未找到 |
| `INTERNAL_ERROR` | 内部错误 |

---

## 5. API 接口列表

### 5.1 认证模块 (Auth)

#### 5.1.1 用户注册

- **URL**: `POST /api/v1/auth/register`
- **权限**: 公开接口（需注册模式开启）
- **说明**: 新用户注册账号

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| username | string | 是 | 用户名 |
| email | string | 是 | 邮箱地址 |
| password | string | 是 | 密码 |

**请求示例：**

```json
{
  "username": "zhangsan",
  "email": "zhangsan@example.com",
  "password": "SecurePass123!"
}
```

**响应示例：**

```json
{
  "success": true,
  "message": "注册成功",
  "user": {
    "id": "uuid-xxx",
    "username": "zhangsan",
    "email": "zhangsan@example.com"
  }
}
```

---

#### 5.1.2 邀请链接注册

- **URL**: `POST /api/v1/auth/register-by-invite`
- **权限**: 公开接口
- **说明**: 通过邀请链接注册并加入租户

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| token | string | 是 | 邀请令牌 |
| username | string | 是 | 用户名 |
| password | string | 是 | 密码 |

---

#### 5.1.3 查看邀请信息

- **URL**: `POST /api/v1/auth/invitations/lookup`
- **权限**: 公开接口
- **说明**: 查看邀请令牌对应的邀请详情

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| token | string | 是 | 邀请令牌 |

---

#### 5.1.4 用户登录

- **URL**: `POST /api/v1/auth/login`
- **权限**: 公开接口
- **说明**: 用户登录获取 JWT 令牌

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| email | string | 是 | 邮箱地址 |
| password | string | 是 | 密码 |

**请求示例：**

```json
{
  "email": "zhangsan@example.com",
  "password": "SecurePass123!"
}
```

**响应示例：**

```json
{
  "success": true,
  "message": "登录成功",
  "user": {
    "id": "uuid-xxx",
    "username": "zhangsan",
    "email": "zhangsan@example.com"
  },
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "memberships": [
    {
      "tenant_id": 1,
      "tenant_name": "默认租户",
      "role": "owner"
    }
  ]
}
```

---

#### 5.1.5 Lite 版自动初始化

- **URL**: `POST /api/v1/auth/auto-setup`
- **权限**: 公开接口
- **说明**: Lite 版首次启动时自动创建管理员账号

**请求参数**: 无

**响应**: 同登录接口

---

#### 5.1.6 获取认证配置

- **URL**: `GET /api/v1/auth/config`
- **权限**: 公开接口
- **说明**: 获取当前系统的认证配置信息

**请求参数**: 无

**响应示例：**

```json
{
  "success": true,
  "registration_mode": "open"
}
```

---

#### 5.1.7 切换租户

- **URL**: `POST /api/v1/auth/switch-tenant`
- **权限**: 需认证
- **说明**: 用户切换到指定租户

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| tenant_id | uint64 | 是 | 目标租户 ID |
| refresh_token | string | 是 | 刷新令牌 |

**响应**: 同登录接口

---

#### 5.1.8 OIDC 配置

- **URL**: `GET /api/v1/auth/oidc/config`
- **权限**: 公开接口
- **说明**: 获取 OIDC 认证配置

**响应示例：**

```json
{
  "success": true,
  "enabled": true,
  "provider_display_name": "企业 SSO"
}
```

---

#### 5.1.9 OIDC 授权 URL

- **URL**: `GET /api/v1/auth/oidc/url`
- **权限**: 公开接口
- **说明**: 获取 OIDC 授权登录 URL

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| redirect_uri | string | 否 | 回调地址 |

---

#### 5.1.10 OIDC 回调

- **URL**: `GET /api/v1/auth/oidc/callback`
- **权限**: 公开接口
- **说明**: OIDC 认证回调处理

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| code | string | 是 | 授权码 |
| state | string | 是 | 状态参数 |
| error | string | 否 | 错误信息 |

**响应**: 302 重定向

---

#### 5.1.11 验证令牌

- **URL**: `GET /api/v1/auth/validate`
- **权限**: 需认证
- **说明**: 验证当前令牌是否有效

**响应示例：**

```json
{
  "success": true,
  "message": "令牌有效",
  "user": {
    "id": "uuid-xxx",
    "username": "zhangsan"
  }
}
```

---

#### 5.1.12 刷新令牌

- **URL**: `POST /api/v1/auth/refresh`
- **权限**: 公开接口
- **说明**: 使用刷新令牌获取新的访问令牌

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| refreshToken | string | 是 | 刷新令牌 |

**响应示例：**

```json
{
  "success": true,
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

---

#### 5.1.13 用户登出

- **URL**: `POST /api/v1/auth/logout`
- **权限**: 需认证
- **说明**: 用户登出，使当前令牌失效

**响应示例：**

```json
{
  "success": true,
  "message": "登出成功"
}
```

---

#### 5.1.14 获取当前用户信息

- **URL**: `GET /api/v1/auth/me`
- **权限**: 需认证
- **说明**: 获取当前登录用户的信息

**响应示例：**

```json
{
  "success": true,
  "data": {
    "user": {
      "id": "uuid-xxx",
      "username": "zhangsan",
      "email": "zhangsan@example.com"
    },
    "tenant": {
      "id": 1,
      "name": "默认租户"
    },
    "memberships": [
      {
        "tenant_id": 1,
        "role": "owner"
      }
    ]
  }
}
```

---

#### 5.1.15 更新偏好设置

- **URL**: `PUT /api/v1/auth/me/preferences`
- **权限**: 需认证
- **说明**: 更新当前用户的偏好设置

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| enable_memory | bool | 否 | 是否启用记忆功能 |
| last_active_tenant_id | uint64 | 否 | 最后活跃租户 ID |

---

#### 5.1.16 修改密码

- **URL**: `POST /api/v1/auth/change-password`
- **权限**: 需认证
- **说明**: 修改当前用户密码

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| old_password | string | 是 | 旧密码 |
| new_password | string | 是 | 新密码 |

---

### 5.2 租户管理 (Tenant)

#### 5.2.1 列出所有租户

- **URL**: `GET /api/v1/tenants/all`
- **权限**: SystemAdmin
- **说明**: 列出系统中的所有租户

---

#### 5.2.2 搜索租户

- **URL**: `GET /api/v1/tenants/search`
- **权限**: SystemAdmin
- **说明**: 搜索租户

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| keyword | string | 否 | 搜索关键词 |

---

#### 5.2.3 创建租户

- **URL**: `POST /api/v1/tenants`
- **权限**: 需认证
- **说明**: 创建新租户

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 是 | 租户名称 |
| description | string | 否 | 租户描述 |

**请求示例：**

```json
{
  "name": "研发团队",
  "description": "研发团队的知识空间"
}
```

**响应示例：**

```json
{
  "success": true,
  "data": {
    "id": 1,
    "name": "研发团队",
    "description": "研发团队的知识空间",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### 5.2.4 列出我的租户

- **URL**: `GET /api/v1/tenants`
- **权限**: 需认证
- **说明**: 列出当前用户所属的所有租户

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "name": "默认租户",
      "description": "",
      "role": "owner"
    }
  ]
}
```

---

#### 5.2.5 获取租户 KV 配置

- **URL**: `GET /api/v1/tenants/kv/:key`
- **权限**: Viewer
- **说明**: 获取指定键的配置值

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| key | string | 配置键名 |

---

#### 5.2.6 更新租户 KV 配置

- **URL**: `PUT /api/v1/tenants/kv/:key`
- **权限**: Admin
- **说明**: 更新指定键的配置值

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| key | string | 配置键名 |

**请求参数 (Body)**: 对应键的值

---

#### 5.2.7 获取租户详情

- **URL**: `GET /api/v1/tenants/:id`
- **权限**: Viewer
- **说明**: 获取指定租户的详细信息

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

**响应示例：**

```json
{
  "success": true,
  "data": {
    "id": 1,
    "name": "默认租户",
    "description": "",
    "api_key": "sk-xxx...",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### 5.2.8 更新租户

- **URL**: `PUT /api/v1/tenants/:id`
- **权限**: Owner
- **说明**: 更新租户信息

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 否 | 租户名称 |
| description | string | 否 | 租户描述 |

---

#### 5.2.9 删除租户

- **URL**: `DELETE /api/v1/tenants/:id`
- **权限**: Owner
- **说明**: 删除指定租户

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

---

#### 5.2.10 重置 API Key

- **URL**: `POST /api/v1/tenants/:id/api-key`
- **权限**: Owner
- **说明**: 重置租户的 API Key

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

**响应示例：**

```json
{
  "success": true,
  "data": {
    "api_key": "sk-new-api-key-xxx"
  }
}
```

---

### 5.3 租户成员管理 (Tenant Member)

#### 5.3.1 列出租户成员

- **URL**: `GET /api/v1/tenants/:id/members`
- **权限**: Viewer
- **说明**: 列出指定租户的所有成员

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "user_id": "uuid-xxx",
      "username": "zhangsan",
      "email": "zhangsan@example.com",
      "role": "owner",
      "joined_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

---

#### 5.3.2 添加租户成员

- **URL**: `POST /api/v1/tenants/:id/members`
- **权限**: Owner
- **说明**: 添加新成员到租户

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| email | string | 是 | 成员邮箱 |
| role | string | 是 | 角色：viewer / contributor / admin |

---

#### 5.3.3 更新成员角色

- **URL**: `PUT /api/v1/tenants/:id/members/:user_id`
- **权限**: Owner
- **说明**: 更新指定成员的角色

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |
| user_id | string | 用户 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| role | string | 是 | 新角色 |

---

#### 5.3.4 移除租户成员

- **URL**: `DELETE /api/v1/tenants/:id/members/:user_id`
- **权限**: Owner
- **说明**: 从租户中移除指定成员

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |
| user_id | string | 用户 ID |

---

#### 5.3.5 离开租户

- **URL**: `POST /api/v1/tenants/:id/leave`
- **权限**: Viewer
- **说明**: 当前用户离开指定租户

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

---

### 5.4 租户邀请管理 (Tenant Invitation)

#### 5.4.1 列出租户邀请

- **URL**: `GET /api/v1/tenants/:id/invitations`
- **权限**: Viewer
- **说明**: 列出指定租户的所有邀请

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

---

#### 5.4.2 创建邀请

- **URL**: `POST /api/v1/tenants/:id/invitations`
- **权限**: Owner
- **说明**: 创建新的邀请

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| email | string | 是 | 被邀请人邮箱 |
| role | string | 是 | 邀请角色 |
| message | string | 否 | 邀请消息 |

---

#### 5.4.3 撤销邀请

- **URL**: `DELETE /api/v1/tenants/:id/invitations/:inv_id`
- **权限**: Owner
- **说明**: 撤销指定邀请

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |
| inv_id | string | 邀请 ID |

---

#### 5.4.4 创建分享链接

- **URL**: `POST /api/v1/tenants/:id/invite-links`
- **权限**: Owner
- **说明**: 创建可分享的邀请链接

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

---

#### 5.4.5 我的邀请列表

- **URL**: `GET /api/v1/me/invitations`
- **权限**: 需认证
- **说明**: 获取当前用户收到的邀请列表

---

#### 5.4.6 待处理邀请数

- **URL**: `GET /api/v1/me/invitations/pending-count`
- **权限**: 需认证
- **说明**: 获取当前用户待处理的邀请数量

**响应示例：**

```json
{
  "success": true,
  "data": {
    "count": 3
  }
}
```

---

#### 5.4.7 接受邀请

- **URL**: `POST /api/v1/me/invitations/:inv_id/accept`
- **权限**: 需认证
- **说明**: 接受指定邀请

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| inv_id | string | 邀请 ID |

---

#### 5.4.8 拒绝邀请

- **URL**: `POST /api/v1/me/invitations/:inv_id/decline`
- **权限**: 需认证
- **说明**: 拒绝指定邀请

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| inv_id | string | 邀请 ID |

---

### 5.5 审计日志 (Audit Log)

#### 5.5.1 租户审计日志

- **URL**: `GET /api/v1/tenants/:id/audit-log`
- **权限**: Admin
- **说明**: 获取指定租户的审计日志

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | uint64 | 租户 ID |

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
|--------|------|------|--------|------|
| page | int | 否 | 1 | 页码 |
| page_size | int | 否 | 20 | 每页数量 |
| action | string | 否 | - | 操作类型筛选 |
| user_id | string | 否 | - | 操作用户 ID |

---

### 5.6 知识库管理 (Knowledge Base)

#### 5.6.1 创建知识库

- **URL**: `POST /api/v1/knowledge-bases`
- **权限**: Contributor
- **说明**: 创建新的知识库

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
|--------|------|------|--------|------|
| name | string | 是 | - | 知识库名称 |
| description | string | 否 | "" | 知识库描述 |
| type | string | 否 | "document" | 类型：document / wiki |
| config | object | 否 | {} | 配置对象 |
| config.embedding_model_id | string | 否 | - | Embedding 模型 ID |
| config.vector_store_id | string | 否 | - | 向量存储 ID |
| config.chunking_config | object | 否 | - | 分块配置 |

**请求示例：**

```json
{
  "name": "产品文档知识库",
  "description": "存放产品相关文档",
  "type": "document",
  "config": {
    "embedding_model_id": "model-xxx",
    "vector_store_id": "store-xxx"
  }
}
```

**响应示例：**

```json
{
  "success": true,
  "data": {
    "id": "kb-xxx",
    "name": "产品文档知识库",
    "description": "存放产品相关文档",
    "type": "document",
    "tenant_id": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### 5.6.2 知识库列表

- **URL**: `GET /api/v1/knowledge-bases`
- **权限**: Viewer
- **说明**: 获取当前租户的知识库列表

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| agent_id | string | 否 | 按关联智能体筛选 |
| creator | string | 否 | 筛选创建者：mine / others |

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "id": "kb-xxx",
      "name": "产品文档知识库",
      "description": "存放产品相关文档",
      "type": "document",
      "knowledge_count": 15,
      "chunk_count": 320,
      "is_pinned": false,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 1
}
```

---

#### 5.6.3 知识库详情

- **URL**: `GET /api/v1/knowledge-bases/:id`
- **权限**: Viewer + KB 访问权限
- **说明**: 获取指定知识库的详细信息

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| agent_id | string | 否 | 关联的智能体 ID |

---

#### 5.6.4 更新知识库

- **URL**: `PUT /api/v1/knowledge-bases/:id`
- **权限**: OwnedKBOrAdmin
- **说明**: 更新知识库信息

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 否 | 知识库名称 |
| description | string | 否 | 知识库描述 |
| config | object | 否 | 配置对象 |

---

#### 5.6.5 删除知识库

- **URL**: `DELETE /api/v1/knowledge-bases/:id`
- **权限**: OwnedKBOrAdmin
- **说明**: 删除指定知识库

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

---

#### 5.6.6 置顶/取消置顶

- **URL**: `PUT /api/v1/knowledge-bases/:id/pin`
- **权限**: Viewer
- **说明**: 切换知识库的置顶状态

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

---

#### 5.6.7 混合搜索

- **URL**: `GET /api/v1/knowledge-bases/:id/hybrid-search`
- **权限**: Viewer
- **说明**: 在知识库中执行混合检索（向量 + 关键词）

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| query_text | string | 是 | 搜索查询文本 |

---

#### 5.6.8 复制知识库

- **URL**: `POST /api/v1/knowledge-bases/copy`
- **权限**: Contributor
- **说明**: 异步复制知识库

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| source_id | string | 是 | 源知识库 ID |
| target_id | string | 否 | 目标知识库 ID（为空则新建） |
| task_id | string | 否 | 任务 ID（用于幂等） |

**响应示例：**

```json
{
  "success": true,
  "data": {
    "task_id": "task-xxx"
  }
}
```

---

#### 5.6.9 复制进度

- **URL**: `GET /api/v1/knowledge-bases/copy/progress/:task_id`
- **权限**: Viewer
- **说明**: 查询知识库复制的异步任务进度

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| task_id | string | 任务 ID |

---

#### 5.6.10 可移动目标列表

- **URL**: `GET /api/v1/knowledge-bases/:id/move-targets`
- **权限**: Viewer
- **说明**: 获取知识移动的可选目标知识库

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

---

#### 5.6.11 分享知识库到组织

- **URL**: `POST /api/v1/knowledge-bases/:id/shares`
- **权限**: OwnedKBOrAdmin
- **说明**: 将知识库分享到指定组织

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| organization_id | string | 是 | 组织 ID |
| permission | string | 否 | 权限级别 |

---

#### 5.6.12 列出知识库分享

- **URL**: `GET /api/v1/knowledge-bases/:id/shares`
- **权限**: Viewer
- **说明**: 列出知识库的所有分享记录

---

#### 5.6.13 更新分享权限

- **URL**: `PUT /api/v1/knowledge-bases/:id/shares/:share_id`
- **权限**: OwnedKBOrAdmin
- **说明**: 更新分享的权限设置

---

#### 5.6.14 移除分享

- **URL**: `DELETE /api/v1/knowledge-bases/:id/shares/:share_id`
- **权限**: OwnedKBOrAdmin
- **说明**: 移除知识库的分享

---

### 5.7 知识管理 (Knowledge)

#### 5.7.1 从文件创建知识

- **URL**: `POST /api/v1/knowledge-bases/:id/knowledge/file`
- **权限**: OwnedKBOrAdmin
- **说明**: 上传文件创建知识文档

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

**请求参数 (FormData)：**

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
|--------|------|------|--------|------|
| file | file | 是 | - | 上传的文件 |
| fileName | string | 否 | 原始文件名 | 自定义文件名 |
| metadata | string | 否 | - | 元数据 JSON 字符串 |
| enable_multimodel | bool | 否 | false | 是否启用多模态解析 |
| process_config | string | 否 | - | 处理配置 JSON |
| tag_id | string | 否 | - | 标签 ID |
| channel | string | 否 | - | 上传渠道 |

**响应示例：**

```json
{
  "success": true,
  "data": {
    "id": "knowledge-xxx",
    "file_name": "产品文档.pdf",
    "file_type": "pdf",
    "parse_status": "pending",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### 5.7.2 从 URL 创建知识

- **URL**: `POST /api/v1/knowledge-bases/:id/knowledge/url`
- **权限**: OwnedKBOrAdmin
- **说明**: 通过 URL 导入知识文档

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| url | string | 是 | 文档 URL |
| file_name | string | 否 | 自定义文件名 |
| file_type | string | 否 | 文件类型 |
| enable_multimodel | bool | 否 | 是否启用多模态解析 |
| title | string | 否 | 文档标题 |
| tag_id | string | 否 | 标签 ID |
| channel | string | 否 | 渠道标识 |
| process_config | object | 否 | 处理配置 |

---

#### 5.7.3 手工创建知识

- **URL**: `POST /api/v1/knowledge-bases/:id/knowledge/manual`
- **权限**: OwnedKBOrAdmin
- **说明**: 手工输入创建知识

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| content | string | 是 | 知识内容 |
| title | string | 否 | 标题 |
| metadata | object | 否 | 元数据 |

---

#### 5.7.4 知识列表

- **URL**: `GET /api/v1/knowledge-bases/:id/knowledge`
- **权限**: Viewer
- **说明**: 获取知识库中的知识文档列表

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
|--------|------|------|--------|------|
| page | int | 否 | 1 | 页码 |
| page_size | int | 否 | 20 | 每页数量 |
| tag_id | string | 否 | - | 标签筛选 |
| keyword | string | 否 | - | 关键词搜索 |
| file_type | string | 否 | - | 文件类型筛选 |
| parse_status | string | 否 | - | 解析状态筛选 |
| source | string | 否 | - | 来源筛选 |
| start_time | string | 否 | - | 开始时间 (RFC3339) |
| end_time | string | 否 | - | 结束时间 (RFC3339) |

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "id": "knowledge-xxx",
      "file_name": "产品文档.pdf",
      "file_type": "pdf",
      "file_size": 1048576,
      "parse_status": "completed",
      "chunk_count": 45,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20
}
```

---

#### 5.7.5 清空知识库内容

- **URL**: `DELETE /api/v1/knowledge-bases/:id/knowledge`
- **权限**: Admin
- **说明**: 清空知识库中的所有知识文档

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

---

#### 5.7.6 批量获取知识

- **URL**: `GET /api/v1/knowledge/batch`
- **权限**: Viewer
- **说明**: 批量获取多个知识文档信息

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ids | string[] | 是 | 知识 ID 列表 |
| kb_id | string | 否 | 知识库 ID |
| agent_id | string | 否 | 智能体 ID |

---

#### 5.7.7 知识详情

- **URL**: `GET /api/v1/knowledge/:id`
- **权限**: Viewer
- **说明**: 获取指定知识文档的详情

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识 ID |

---

#### 5.7.8 解析阶段/Span 树

- **URL**: `GET /api/v1/knowledge/:id/spans`
- **权限**: Viewer
- **说明**: 获取知识文档的解析阶段树

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识 ID |

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| attempt | int | 否 | 解析尝试次数 |

---

#### 5.7.9 删除知识

- **URL**: `DELETE /api/v1/knowledge/:id`
- **权限**: OwnedKBOrAdmin
- **说明**: 异步删除指定知识文档

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识 ID |

**响应示例：**

```json
{
  "success": true,
  "data": {
    "task_id": "task-xxx"
  }
}
```

---

#### 5.7.10 更新知识

- **URL**: `PUT /api/v1/knowledge/:id`
- **权限**: OwnedKBOrAdmin
- **说明**: 更新知识文档信息

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识 ID |

---

#### 5.7.11 更新手工知识

- **URL**: `PUT /api/v1/knowledge/manual/:id`
- **权限**: OwnedKBOrAdmin
- **说明**: 更新手工创建的知识内容

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识 ID |

---

#### 5.7.12 重新解析

- **URL**: `POST /api/v1/knowledge/:id/reparse`
- **权限**: OwnedKBOrAdmin
- **说明**: 重新解析指定知识文档

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| process_config | object | 否 | 处理配置 |

---

#### 5.7.13 取消解析

- **URL**: `POST /api/v1/knowledge/:id/cancel-parse`
- **权限**: OwnedKBOrAdmin
- **说明**: 取消正在进行的解析任务

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识 ID |

---

#### 5.7.14 下载文件

- **URL**: `GET /api/v1/knowledge/:id/download`
- **权限**: Viewer
- **说明**: 下载知识文档的原始文件

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识 ID |

**响应**: 流式文件下载

---

#### 5.7.15 预览文件

- **URL**: `GET /api/v1/knowledge/:id/preview`
- **权限**: Viewer
- **说明**: 预览知识文档文件

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识 ID |

**响应**: 流式文件内容

---

#### 5.7.16 更新图像信息

- **URL**: `PUT /api/v1/knowledge/image/:id/:chunk_id`
- **权限**: OwnedKBOrAdmin
- **说明**: 更新知识中图像块的信息

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识 ID |
| chunk_id | string | 分块 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| image_info | object | 是 | 图像信息 |

---

#### 5.7.17 批量更新标签

- **URL**: `PUT /api/v1/knowledge/tags`
- **权限**: Contributor
- **说明**: 批量更新知识文档的标签

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| updates | object | 是 | 键值对：knowledge_id -> tag_id |
| kb_id | string | 否 | 知识库 ID |

---

#### 5.7.18 搜索知识文件

- **URL**: `GET /api/v1/knowledge/search`
- **权限**: Viewer
- **说明**: 搜索知识文件

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| keyword | string | 否 | 关键词 |
| query | string | 否 | 查询文本 |
| offset | int | 否 | 偏移量 |
| limit | int | 否 | 数量限制 |
| file_types | string | 否 | 文件类型过滤 |
| agent_id | string | 否 | 智能体 ID |

---

#### 5.7.19 批量删除知识

- **URL**: `POST /api/v1/knowledge/batch-delete`
- **权限**: Contributor
- **说明**: 异步批量删除知识文档

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| kb_id | string | 是 | 知识库 ID |
| ids | string[] | 是 | 知识 ID 列表 |

---

#### 5.7.20 移动知识

- **URL**: `POST /api/v1/knowledge/move`
- **权限**: Contributor
- **说明**: 异步将知识文档移动到其他知识库

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| knowledge_ids | string[] | 是 | 知识 ID 列表 |
| source_kb_id | string | 是 | 源知识库 ID |
| target_kb_id | string | 是 | 目标知识库 ID |
| mode | string | 否 | 移动模式 |

---

#### 5.7.21 移动进度

- **URL**: `GET /api/v1/knowledge/move/progress/:task_id`
- **权限**: Viewer
- **说明**: 查询知识移动任务的进度

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| task_id | string | 任务 ID |

---

### 5.8 分块管理 (Chunk)

#### 5.8.1 分块列表

- **URL**: `GET /api/v1/chunks/:knowledge_id`
- **权限**: Viewer
- **说明**: 获取指定知识文档的所有分块

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| knowledge_id | string | 知识 ID |

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
|--------|------|------|--------|------|
| page | int | 否 | 1 | 页码 |
| page_size | int | 否 | 20 | 每页数量 |
| chunk_type | string | 否 | - | 分块类型筛选 |

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "id": "chunk-xxx",
      "knowledge_id": "knowledge-xxx",
      "content": "这是分块内容...",
      "chunk_index": 0,
      "chunk_type": "text",
      "is_enabled": true,
      "start_at": 0,
      "end_at": 512,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 45,
  "page": 1,
  "page_size": 20
}
```

---

#### 5.8.2 获取分块

- **URL**: `GET /api/v1/chunks/by-id/:id`
- **权限**: Viewer
- **说明**: 获取指定分块的详情

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 分块 ID |

---

#### 5.8.3 删除分块

- **URL**: `DELETE /api/v1/chunks/:knowledge_id/:id`
- **权限**: OwnedChunkKBOrAdmin
- **说明**: 删除指定分块

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| knowledge_id | string | 知识 ID |
| id | string | 分块 ID |

---

#### 5.8.4 删除所有分块

- **URL**: `DELETE /api/v1/chunks/:knowledge_id`
- **权限**: OwnedChunkKBOrAdmin
- **说明**: 删除指定知识的所有分块

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| knowledge_id | string | 知识 ID |

---

#### 5.8.5 更新分块

- **URL**: `PUT /api/v1/chunks/:knowledge_id/:id`
- **权限**: OwnedChunkKBOrAdmin
- **说明**: 更新分块内容

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| knowledge_id | string | 知识 ID |
| id | string | 分块 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| content | string | 是 | 分块内容 |
| embedding | []float32 | 否 | 向量嵌入 |
| chunk_index | int | 否 | 分块序号 |
| is_enabled | bool | 否 | 是否启用 |
| start_at | int | 否 | 起始位置 |
| end_at | int | 否 | 结束位置 |
| image_info | object | 否 | 图像信息 |

---

#### 5.8.6 删除生成问题

- **URL**: `DELETE /api/v1/chunks/by-id/:id/questions`
- **权限**: OwnedChunkKBOrAdmin
- **说明**: 删除分块中生成的问题

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 分块 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| question_id | string | 是 | 问题 ID |

---

#### 5.8.7 分块预览

- **URL**: `POST /api/v1/chunker/preview`
- **权限**: Viewer
- **说明**: 预览分块效果（用于调试分块策略）

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| content | string | 是 | 待分块的文本内容 |
| config | object | 否 | 分块配置 |

---

### 5.9 会话管理 (Session)

#### 5.9.1 创建会话

- **URL**: `POST /api/v1/sessions`
- **权限**: Viewer
- **说明**: 创建新的对话会话

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| title | string | 否 | 会话标题 |
| description | string | 否 | 会话描述 |

**响应示例：**

```json
{
  "success": true,
  "data": {
    "id": "session-xxx",
    "title": "新会话",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### 5.9.2 批量删除会话

- **URL**: `DELETE /api/v1/sessions/batch`
- **权限**: Viewer
- **说明**: 批量删除会话

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ids | string[] | 否 | 指定会话 ID 列表 |
| delete_all | bool | 否 | 是否删除全部 |

---

#### 5.9.3 会话详情

- **URL**: `GET /api/v1/sessions/:id`
- **权限**: Viewer
- **说明**: 获取指定会话的详情

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 会话 ID |

---

#### 5.9.4 会话列表

- **URL**: `GET /api/v1/sessions`
- **权限**: Viewer
- **说明**: 获取当前用户的会话列表

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
|--------|------|------|--------|------|
| page | int | 否 | 1 | 页码 |
| page_size | int | 否 | 20 | 每页数量 |
| keyword | string | 否 | - | 关键词搜索 |
| source | string | 否 | - | 来源筛选 |
| agent_id | string | 否 | - | 智能体 ID |

---

#### 5.9.5 更新会话

- **URL**: `PUT /api/v1/sessions/:id`
- **权限**: Viewer
- **说明**: 更新会话信息

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 会话 ID |

---

#### 5.9.6 删除会话

- **URL**: `DELETE /api/v1/sessions/:id`
- **权限**: Viewer
- **说明**: 删除指定会话

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 会话 ID |

---

#### 5.9.7 清空消息

- **URL**: `DELETE /api/v1/sessions/:id/messages`
- **权限**: Viewer
- **说明**: 清空指定会话的所有消息

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 会话 ID |

---

#### 5.9.8 生成标题

- **URL**: `POST /api/v1/sessions/:session_id/generate_title`
- **权限**: Viewer
- **说明**: 使用 LLM 自动生成会话标题

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| session_id | string | 会话 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| messages | array | 是 | 消息列表 |

---

#### 5.9.9 停止生成

- **URL**: `POST /api/v1/sessions/:session_id/stop`
- **权限**: Viewer
- **说明**: 停止正在进行的回答生成

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| session_id | string | 会话 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| message_id | string | 是 | 消息 ID |

---

#### 5.9.10 置顶/取消置顶

- **URL**: `POST /api/v1/sessions/:session_id/pin` (置顶)
- **URL**: `DELETE /api/v1/sessions/:id/pin` (取消置顶)
- **权限**: Viewer

---

#### 5.9.11 继续流

- **URL**: `GET /api/v1/sessions/continue-stream/:session_id`
- **权限**: Viewer
- **说明**: 继续获取流式响应

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| session_id | string | 会话 ID |

---

### 5.10 聊天问答 (Chat)

#### 5.10.1 知识问答（SSE 流式）

- **URL**: `POST /api/v1/knowledge-chat/:session_id`
- **权限**: Viewer
- **说明**: 发送消息并获取基于知识库的回答，以 SSE 流式返回

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| session_id | string | 会话 ID |

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
|--------|------|------|--------|------|
| query | string | 是 | - | 用户问题 |
| knowledge_base_ids | string[] | 否 | [] | 知识库 ID 列表 |
| knowledge_ids | string[] | 否 | [] | 指定知识 ID 列表 |
| agent_enabled | bool | 否 | false | 是否启用智能体模式 |
| agent_id | string | 否 | - | 智能体 ID |
| web_search_enabled | bool | 否 | false | 是否启用网络搜索 |
| summary_model_id | string | 否 | - | 摘要模型 ID |
| mentioned_items | array | 否 | [] | @提及的知识库/文件 |
| enable_memory | bool | 否 | false | 是否启用记忆功能 |
| images | string[] | 否 | [] | 图片 URL 列表 |
| attachment_uploads | array | 否 | [] | 附件上传列表 |
| channel | string | 否 | - | 渠道标识 |

**请求示例：**

```json
{
  "query": "请介绍一下产品的核心功能",
  "knowledge_base_ids": ["kb-xxx"],
  "agent_id": "agent-xxx",
  "web_search_enabled": false
}
```

**SSE 响应事件类型：**

| 事件类型 | 说明 |
|---------|------|
| `answer` | 回答内容（流式片段） |
| `references` | 知识引用 |
| `thinking` | 智能体思考过程 |
| `tool_call` | 工具调用 |
| `tool_result` | 工具执行结果 |
| `reflection` | 智能体反思 |
| `session_title` | 自动生成的会话标题 |
| `agent_query` | 查询已接收 |
| `complete` | 回答完成 |
| `error` | 错误 |
| `tool_approval_required` | 需要用户审批工具调用 |
| `tool_approval_resolved` | 工具审批已解决 |

**SSE 响应格式：**

```
event: answer
data: {"id":"msg-xxx","response_type":"answer","content":"产品","done":false}

event: answer
data: {"id":"msg-xxx","response_type":"answer","content":"的核心功能","done":false}

event: references
data: {"id":"msg-xxx","response_type":"references","content":"","done":false,"knowledge_references":[...]}

event: complete
data: {"id":"msg-xxx","response_type":"complete","content":"","done":true,"usage":{"prompt_tokens":100,"completion_tokens":50,"total_tokens":150}}
```

---

#### 5.10.2 智能体问答（SSE 流式）

- **URL**: `POST /api/v1/agent-chat/:session_id`
- **权限**: Viewer
- **说明**: 与智能体进行多轮对话，支持工具调用、知识检索等

**路径参数和请求参数**: 同知识问答接口

---

#### 5.10.3 知识检索

- **URL**: `POST /api/v1/knowledge-search`
- **权限**: Viewer
- **说明**: 仅执行知识检索，不调用 LLM 生成回答

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| query | string | 是 | 搜索查询 |
| knowledge_base_id | string | 否 | 知识库 ID（单个） |
| knowledge_base_ids | string[] | 否 | 知识库 ID 列表 |
| knowledge_ids | string[] | 否 | 指定知识 ID 列表 |

**响应示例：**

```json
{
  "success": true,
  "data": {
    "results": [
      {
        "chunk_id": "chunk-xxx",
        "content": "匹配的文本内容...",
        "score": 0.85,
        "knowledge_id": "knowledge-xxx",
        "knowledge_base_id": "kb-xxx",
        "file_name": "产品文档.pdf"
      }
    ]
  }
}
```

---

### 5.11 消息管理 (Message)

#### 5.11.1 加载消息

- **URL**: `GET /api/v1/messages/:session_id/load`
- **权限**: Viewer
- **说明**: 加载指定会话的消息历史

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| session_id | string | 会话 ID |

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| limit | int | 否 | 消息数量限制 |
| before_time | string | 否 | 时间游标 (RFC3339) |

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "id": "msg-xxx",
      "session_id": "session-xxx",
      "role": "user",
      "content": "你好",
      "created_at": "2024-01-01T00:00:00Z"
    },
    {
      "id": "msg-yyy",
      "session_id": "session-xxx",
      "role": "assistant",
      "content": "你好！有什么可以帮你的？",
      "knowledge_references": [],
      "created_at": "2024-01-01T00:00:01Z"
    }
  ]
}
```

---

#### 5.11.2 删除消息

- **URL**: `DELETE /api/v1/messages/:session_id/:id`
- **权限**: Viewer
- **说明**: 删除指定消息

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| session_id | string | 会话 ID |
| id | string | 消息 ID |

---

#### 5.11.3 搜索消息

- **URL**: `POST /api/v1/messages/search`
- **权限**: Viewer
- **说明**: 搜索消息内容

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
|--------|------|------|--------|------|
| query | string | 是 | - | 搜索查询 |
| mode | string | 否 | "keyword" | 搜索模式：keyword / vector / hybrid |
| limit | int | 否 | 10 | 结果数量 |
| session_ids | string[] | 否 | - | 限定会话范围 |

---

#### 5.11.4 聊天统计

- **URL**: `GET /api/v1/messages/chat-history-stats`
- **权限**: Viewer
- **说明**: 获取聊天历史统计信息

---

### 5.12 模型管理 (Model)

#### 5.12.1 模型厂商列表

- **URL**: `GET /api/v1/models/providers`
- **权限**: Viewer
- **说明**: 获取支持的模型厂商列表

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "id": "openai",
      "name": "OpenAI",
      "types": ["chat", "embedding", "rerank"]
    },
    {
      "id": "ollama",
      "name": "Ollama",
      "types": ["chat", "embedding"]
    }
  ]
}
```

---

#### 5.12.2 创建模型

- **URL**: `POST /api/v1/models`
- **权限**: Admin
- **说明**: 创建新的模型配置

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 是 | 模型名称 |
| display_name | string | 否 | 显示名称 |
| type | string | 是 | 模型类型：chat / embedding / rerank / vlm / asr |
| source | string | 是 | 模型来源（厂商） |
| description | string | 否 | 描述 |
| parameters | object | 是 | 模型参数（含 API Key、endpoint 等） |

**请求示例：**

```json
{
  "name": "gpt-4o",
  "display_name": "GPT-4o",
  "type": "chat",
  "source": "openai",
  "description": "OpenAI GPT-4o 模型",
  "parameters": {
    "api_key": "sk-xxx",
    "endpoint": "https://api.openai.com/v1",
    "model_name": "gpt-4o"
  }
}
```

---

#### 5.12.3 模型列表

- **URL**: `GET /api/v1/models`
- **权限**: Viewer
- **说明**: 获取当前租户的所有模型

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "id": "model-xxx",
      "name": "gpt-4o",
      "display_name": "GPT-4o",
      "type": "chat",
      "source": "openai",
      "is_builtin": false,
      "status": "active",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

---

#### 5.12.4 模型详情

- **URL**: `GET /api/v1/models/:id`
- **权限**: Viewer
- **说明**: 获取指定模型的详情

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 模型 ID |

---

#### 5.12.5 更新模型

- **URL**: `PUT /api/v1/models/:id`
- **权限**: Admin
- **说明**: 更新模型配置

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 模型 ID |

---

#### 5.12.6 删除模型

- **URL**: `DELETE /api/v1/models/:id`
- **权限**: Admin
- **说明**: 删除指定模型

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 模型 ID |

---

#### 5.12.7 更新模型凭据

- **URL**: `PUT /api/v1/models/:id/credentials`
- **权限**: Admin
- **说明**: 更新模型的凭据字段（敏感信息加密存储）

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 模型 ID |

**请求参数 (Body)：** 凭据键值对

---

#### 5.12.8 删除模型凭据字段

- **URL**: `DELETE /api/v1/models/:id/credentials/:field`
- **权限**: Admin
- **说明**: 删除模型的指定凭据字段

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 模型 ID |
| field | string | 凭据字段名 |

---

### 5.13 智能体管理 (Agent)

#### 5.13.1 获取占位符定义

- **URL**: `GET /api/v1/agents/placeholders`
- **权限**: Viewer
- **说明**: 获取智能体提示词中可用的占位符定义

---

#### 5.13.2 获取类型预设

- **URL**: `GET /api/v1/agents/type-presets`
- **权限**: Viewer
- **说明**: 获取智能体类型预设（rag-qa / wiki-qa / hybrid-rag-wiki / data-analysis / custom）

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "type": "rag-qa",
      "name": "RAG 问答",
      "description": "基于向量检索的快速问答",
      "defaults": {
        "agent_mode": "quick-answer",
        "kb_selection_mode": "all"
      }
    }
  ]
}
```

---

#### 5.13.3 创建智能体

- **URL**: `POST /api/v1/agents`
- **权限**: Contributor
- **说明**: 创建新的智能体

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 是 | 智能体名称 |
| description | string | 否 | 描述 |
| avatar | string | 否 | 头像（emoji 或图标名） |
| config | object | 是 | 智能体配置（见下方） |

**config 字段说明：**

| 参数名 | 类型 | 默认值 | 说明 |
|--------|------|--------|------|
| agent_mode | string | "quick-answer" | 运行模式：quick-answer / smart-reasoning |
| agent_type | string | "custom" | 类型预设 |
| system_prompt | string | "" | 系统提示词 |
| model_id | string | - | 对话模型 ID |
| rerank_model_id | string | - | Rerank 模型 ID |
| temperature | float64 | 0.7 | 温度 (0-1) |
| max_completion_tokens | int | 2048 | 最大输出 token 数 |
| thinking | bool | null | 是否启用思考模式 |
| max_iterations | int | 10 | 最大迭代次数（agent 模式） |
| allowed_tools | string[] | [] | 允许的工具列表 |
| mcp_selection_mode | string | "none" | MCP 选择模式：all / selected / none |
| mcp_services | string[] | [] | 选择的 MCP 服务 ID |
| skills_selection_mode | string | "none" | 技能选择模式 |
| selected_skills | string[] | [] | 选择的技能名 |
| kb_selection_mode | string | "none" | 知识库选择模式：all / selected / none |
| knowledge_bases | string[] | [] | 关联的知识库 ID |
| retrieve_kb_only_when_mentioned | bool | false | 仅 @提及才检索知识库 |
| web_search_enabled | bool | false | 启用网络搜索 |
| web_search_max_results | int | 5 | 网络搜索最大结果数 |
| web_fetch_enabled | bool | false | 自动获取网页全文 |
| multi_turn_enabled | bool | false | 启用多轮对话 |
| history_turns | int | 5 | 历史轮次 |
| embedding_top_k | int | 10 | 向量检索 Top K |
| vector_threshold | float64 | 0.5 | 向量检索阈值 |
| rerank_top_k | int | 5 | Rerank Top K |
| rerank_threshold | float64 | 0 | Rerank 阈值 |
| enable_query_expansion | bool | false | 启用查询扩展 |
| enable_rewrite | bool | false | 启用查询改写 |
| fallback_strategy | string | "model" | 兜底策略：fixed / model |
| fallback_response | string | "" | 固定兜底回复 |
| image_upload_enabled | bool | false | 启用图片上传 |
| audio_upload_enabled | bool | false | 启用音频上传 |
| suggested_prompts | string[] | [] | 推荐问题列表 |

---

#### 5.13.4 智能体列表

- **URL**: `GET /api/v1/agents`
- **权限**: Viewer
- **说明**: 获取当前租户的所有智能体（含内建）

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "id": "builtin-quick-answer",
      "name": "快速问答",
      "description": "基于知识库的快速问答",
      "avatar": "🔍",
      "is_builtin": true,
      "config": {
        "agent_mode": "quick-answer"
      }
    },
    {
      "id": "agent-xxx",
      "name": "自定义助手",
      "description": "我的自定义智能体",
      "avatar": "🤖",
      "is_builtin": false,
      "created_by": "user-xxx",
      "creator_name": "zhangsan",
      "config": { ... }
    }
  ]
}
```

---

#### 5.13.5 智能体详情

- **URL**: `GET /api/v1/agents/:id`
- **权限**: Viewer
- **说明**: 获取指定智能体详情

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 智能体 ID |

---

#### 5.13.6 更新智能体

- **URL**: `PUT /api/v1/agents/:id`
- **权限**: OwnedAgentOrAdmin
- **说明**: 更新智能体配置

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 智能体 ID |

**请求参数 (Body)：** 同创建接口

---

#### 5.13.7 删除智能体

- **URL**: `DELETE /api/v1/agents/:id`
- **权限**: OwnedAgentOrAdmin
- **说明**: 删除指定智能体

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 智能体 ID |

---

#### 5.13.8 复制智能体

- **URL**: `POST /api/v1/agents/:id/copy`
- **权限**: Contributor
- **说明**: 复制指定智能体

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 智能体 ID |

---

#### 5.13.9 推荐问题

- **URL**: `GET /api/v1/agents/:id/suggested-questions`
- **权限**: Viewer
- **说明**: 获取智能体的推荐问题列表

---

#### 5.13.10 分享智能体到组织

- **URL**: `POST /api/v1/agents/:id/shares`
- **权限**: OwnedAgentOrAdmin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| organization_id | string | 是 | 组织 ID |

---

#### 5.13.11 列出智能体分享

- **URL**: `GET /api/v1/agents/:id/shares`
- **权限**: OwnedAgentOrAdmin

---

#### 5.13.12 移除智能体分享

- **URL**: `DELETE /api/v1/agents/:id/shares/:share_id`
- **权限**: OwnedAgentOrAdmin

---

### 5.14 FAQ 管理

#### 5.14.1 FAQ 条目列表

- **URL**: `GET /api/v1/knowledge-bases/:id/faq/entries`
- **权限**: Viewer
- **说明**: 获取知识库的 FAQ 条目列表

**路径参数：**

| 参数名 | 类型 | 说明 |
|--------|------|------|
| id | string | 知识库 ID |

---

#### 5.14.2 导出 FAQ

- **URL**: `GET /api/v1/knowledge-bases/:id/faq/entries/export`
- **权限**: Viewer

---

#### 5.14.3 FAQ 条目详情

- **URL**: `GET /api/v1/knowledge-bases/:id/faq/entries/:entry_id`
- **权限**: Viewer

---

#### 5.14.4 批量 Upsert FAQ

- **URL**: `POST /api/v1/knowledge-bases/:id/faq/entries`
- **权限**: OwnedKBOrAdmin
- **说明**: 批量创建或更新 FAQ 条目

---

#### 5.14.5 创建 FAQ

- **URL**: `POST /api/v1/knowledge-bases/:id/faq/entry`
- **权限**: OwnedKBOrAdmin
- **说明**: 创建单个 FAQ 条目

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| question | string | 是 | 问题 |
| answer | string | 是 | 回答 |
| similar_questions | string[] | 否 | 相似问题列表 |
| tag_id | string | 否 | 标签 ID |

---

#### 5.14.6 更新 FAQ

- **URL**: `PUT /api/v1/knowledge-bases/:id/faq/entries/:entry_id`
- **权限**: OwnedKBOrAdmin

---

#### 5.14.7 添加相似问题

- **URL**: `POST /api/v1/knowledge-bases/:id/faq/entries/:entry_id/similar-questions`
- **权限**: OwnedKBOrAdmin

---

#### 5.14.8 批量更新 FAQ 字段

- **URL**: `PUT /api/v1/knowledge-bases/:id/faq/entries/fields`
- **权限**: OwnedKBOrAdmin

---

#### 5.14.9 批量更新 FAQ 标签

- **URL**: `PUT /api/v1/knowledge-bases/:id/faq/entries/tags`
- **权限**: OwnedKBOrAdmin

---

#### 5.14.10 批量删除 FAQ

- **URL**: `DELETE /api/v1/knowledge-bases/:id/faq/entries`
- **权限**: OwnedKBOrAdmin

---

#### 5.14.11 搜索 FAQ

- **URL**: `POST /api/v1/knowledge-bases/:id/faq/search`
- **权限**: Viewer

---

#### 5.14.12 导入结果显示状态

- **URL**: `PUT /api/v1/knowledge-bases/:id/faq/import/last-result/display`
- **权限**: OwnedKBOrAdmin

---

#### 5.14.13 导入进度

- **URL**: `GET /api/v1/faq/import/progress/:task_id`
- **权限**: Viewer

---

### 5.15 标签管理 (Tag)

#### 5.15.1 标签列表

- **URL**: `GET /api/v1/knowledge-bases/:id/tags`
- **权限**: Viewer

#### 5.15.2 创建标签

- **URL**: `POST /api/v1/knowledge-bases/:id/tags`
- **权限**: OwnedKBOrAdmin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 是 | 标签名称 |
| color | string | 否 | 标签颜色 |

#### 5.15.3 更新标签

- **URL**: `PUT /api/v1/knowledge-bases/:id/tags/:tag_id`
- **权限**: OwnedKBOrAdmin

#### 5.15.4 删除标签

- **URL**: `DELETE /api/v1/knowledge-bases/:id/tags/:tag_id`
- **权限**: OwnedKBOrAdmin

---

### 5.16 MCP 服务管理

#### 5.16.1 创建 MCP 服务

- **URL**: `POST /api/v1/mcp-services`
- **权限**: Admin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 是 | 服务名称 |
| description | string | 否 | 服务描述 |
| transport_type | string | 是 | 传输类型：stdio / sse / streamable_http |
| endpoint | string | 否 | 服务端点 URL |
| command | string | 否 | 命令（stdio 类型） |
| args | string[] | 否 | 命令参数（stdio 类型） |
| env | object | 否 | 环境变量 |
| auto_approve | string | 否 | 自动审批策略：auto / always_ask |

#### 5.16.2 MCP 服务列表

- **URL**: `GET /api/v1/mcp-services`
- **权限**: Viewer

#### 5.16.3 MCP 服务详情

- **URL**: `GET /api/v1/mcp-services/:id`
- **权限**: Viewer

#### 5.16.4 更新 MCP 服务

- **URL**: `PUT /api/v1/mcp-services/:id`
- **权限**: Admin

#### 5.16.5 删除 MCP 服务

- **URL**: `DELETE /api/v1/mcp-services/:id`
- **权限**: Admin

#### 5.16.6 测试连接

- **URL**: `POST /api/v1/mcp-services/:id/test`
- **权限**: Admin

**响应示例：**

```json
{
  "success": true,
  "data": {
    "connected": true,
    "tools_count": 5,
    "resources_count": 2
  }
}
```

#### 5.16.7 获取工具列表

- **URL**: `GET /api/v1/mcp-services/:id/tools`
- **权限**: Viewer

**响应示例：**

```json
{
  "success": true,
  "data": [
    {
      "name": "search",
      "description": "搜索文档",
      "input_schema": {
        "type": "object",
        "properties": {
          "query": { "type": "string" }
        },
        "required": ["query"]
      }
    }
  ]
}
```

#### 5.16.8 获取资源列表

- **URL**: `GET /api/v1/mcp-services/:id/resources`
- **权限**: Viewer

#### 5.16.9 更新 MCP 凭据

- **URL**: `PUT /api/v1/mcp-services/:id/credentials`
- **权限**: Admin

#### 5.16.10 删除 MCP 凭据字段

- **URL**: `DELETE /api/v1/mcp-services/:id/credentials/:field`
- **权限**: Admin

#### 5.16.11 工具审批列表

- **URL**: `GET /api/v1/mcp-services/:id/tool-approvals`
- **权限**: Viewer

#### 5.16.12 设置审批策略

- **URL**: `PUT /api/v1/mcp-services/:id/tool-approvals/:tool_name`
- **权限**: Admin

#### 5.16.13 解决工具审批

- **URL**: `POST /api/v1/agent/tool-approvals/:pending_id`
- **权限**: Viewer

---

### 5.17 网络搜索 (Web Search)

#### 5.17.1 可用 Provider 类型

- **URL**: `GET /api/v1/web-search/providers`
- **权限**: Viewer

#### 5.17.2 Provider 类型列表

- **URL**: `GET /api/v1/web-search-providers/types`
- **权限**: Viewer

#### 5.17.3 测试凭据

- **URL**: `POST /api/v1/web-search-providers/test`
- **权限**: Admin

#### 5.17.4 创建 Provider

- **URL**: `POST /api/v1/web-search-providers`
- **权限**: Admin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 是 | 名称 |
| provider_type | string | 是 | Provider 类型 |
| is_default | bool | 否 | 是否默认 |
| config | object | 是 | 配置 |

#### 5.17.5 Provider 列表

- **URL**: `GET /api/v1/web-search-providers`
- **权限**: Viewer

#### 5.17.6 Provider 详情

- **URL**: `GET /api/v1/web-search-providers/:id`
- **权限**: Viewer

#### 5.17.7 更新 Provider

- **URL**: `PUT /api/v1/web-search-providers/:id`
- **权限**: Admin

#### 5.17.8 删除 Provider

- **URL**: `DELETE /api/v1/web-search-providers/:id`
- **权限**: Admin

#### 5.17.9 更新 Provider 凭据

- **URL**: `PUT /api/v1/web-search-providers/:id/credentials`
- **权限**: Admin

#### 5.17.10 删除 Provider 凭据字段

- **URL**: `DELETE /api/v1/web-search-providers/:id/credentials/:field`
- **权限**: Admin

#### 5.17.11 测试已有 Provider

- **URL**: `POST /api/v1/web-search-providers/:id/test`
- **权限**: Admin

---

### 5.18 向量存储 (Vector Store)

#### 5.18.1 引擎类型列表

- **URL**: `GET /api/v1/vector-stores/types`
- **权限**: Viewer

#### 5.18.2 测试凭据

- **URL**: `POST /api/v1/vector-stores/test`
- **权限**: Admin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| engine_type | string | 是 | 引擎类型 |
| connection_config | object | 是 | 连接配置 |

#### 5.18.3 创建存储

- **URL**: `POST /api/v1/vector-stores`
- **权限**: Admin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 是 | 名称 |
| engine_type | string | 是 | 引擎类型 |
| connection_config | object | 是 | 连接配置 |
| index_config | object | 否 | 索引配置 |

#### 5.18.4 存储列表

- **URL**: `GET /api/v1/vector-stores`
- **权限**: Viewer

#### 5.18.5 存储详情

- **URL**: `GET /api/v1/vector-stores/:id`
- **权限**: Viewer

#### 5.18.6 更新存储

- **URL**: `PUT /api/v1/vector-stores/:id`
- **权限**: Admin

#### 5.18.7 删除存储

- **URL**: `DELETE /api/v1/vector-stores/:id`
- **权限**: Admin

#### 5.18.8 测试已有存储

- **URL**: `POST /api/v1/vector-stores/:id/test`
- **权限**: Admin

---

### 5.19 组织管理 (Organization)

#### 5.19.1 创建组织

- **URL**: `POST /api/v1/organizations`
- **权限**: Admin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 是 | 组织名称 |
| description | string | 否 | 描述 |
| discoverable | bool | 否 | 是否可被发现 |

#### 5.19.2 我的组织列表

- **URL**: `GET /api/v1/organizations`
- **权限**: Viewer

#### 5.19.3 预览邀请码

- **URL**: `GET /api/v1/organizations/preview/:code`
- **权限**: Viewer

#### 5.19.4 邀请码加入

- **URL**: `POST /api/v1/organizations/join`
- **权限**: Admin

#### 5.19.5 提交加入申请

- **URL**: `POST /api/v1/organizations/join-request`
- **权限**: Admin

#### 5.19.6 搜索可发现组织

- **URL**: `GET /api/v1/organizations/search`
- **权限**: Viewer

#### 5.19.7 按 ID 加入

- **URL**: `POST /api/v1/organizations/join-by-id`
- **权限**: Admin

#### 5.19.8 组织详情

- **URL**: `GET /api/v1/organizations/:id`
- **权限**: Viewer

#### 5.19.9 更新组织

- **URL**: `PUT /api/v1/organizations/:id`
- **权限**: Admin

#### 5.19.10 删除组织

- **URL**: `DELETE /api/v1/organizations/:id`
- **权限**: Admin

#### 5.19.11 离开组织

- **URL**: `POST /api/v1/organizations/:id/leave`
- **权限**: Admin

#### 5.19.12 请求角色升级

- **URL**: `POST /api/v1/organizations/:id/request-upgrade`
- **权限**: Admin

#### 5.19.13 生成邀请码

- **URL**: `POST /api/v1/organizations/:id/invite-code`
- **权限**: Admin

#### 5.19.14 搜索租户邀请

- **URL**: `GET /api/v1/organizations/:id/search-tenants`
- **权限**: Admin

#### 5.19.15 直接邀请成员

- **URL**: `POST /api/v1/organizations/:id/invite`
- **权限**: Admin

#### 5.19.16 成员列表

- **URL**: `GET /api/v1/organizations/:id/members`
- **权限**: Viewer

#### 5.19.17 更新成员角色

- **URL**: `PUT /api/v1/organizations/:id/members/:tenant_id`
- **权限**: Admin

#### 5.19.18 移除成员

- **URL**: `DELETE /api/v1/organizations/:id/members/:tenant_id`
- **权限**: Admin

#### 5.19.19 加入请求列表

- **URL**: `GET /api/v1/organizations/:id/join-requests`
- **权限**: Admin

#### 5.19.20 审核请求

- **URL**: `PUT /api/v1/organizations/:id/join-requests/:request_id/review`
- **权限**: Admin

#### 5.19.21 组织 KB 分享列表

- **URL**: `GET /api/v1/organizations/:id/shares`
- **权限**: Viewer

#### 5.19.22 组织 Agent 分享列表

- **URL**: `GET /api/v1/organizations/:id/agent-shares`
- **权限**: Viewer

#### 5.19.23 组织共享 KB 列表

- **URL**: `GET /api/v1/organizations/:id/shared-knowledge-bases`
- **权限**: Viewer

#### 5.19.24 组织共享 Agent 列表

- **URL**: `GET /api/v1/organizations/:id/shared-agents`
- **权限**: Viewer

#### 5.19.25 我能看到的共享 KB

- **URL**: `GET /api/v1/shared-knowledge-bases`
- **权限**: Viewer

#### 5.19.26 我能看到的共享 Agent

- **URL**: `GET /api/v1/shared-agents`
- **权限**: Viewer

#### 5.19.27 禁用共享 Agent

- **URL**: `POST /api/v1/shared-agents/disabled`
- **权限**: Admin

---

### 5.20 数据源管理 (Data Source)

#### 5.20.1 可用连接器类型

- **URL**: `GET /api/v1/datasource/types`
- **权限**: Viewer

**响应示例：**

```json
{
  "success": true,
  "data": [
    {"id": "feishu", "name": "飞书", "description": "飞书文档同步"},
    {"id": "notion", "name": "Notion", "description": "Notion 数据库同步"},
    {"id": "confluence", "name": "Confluence", "description": "Confluence 空间同步"},
    {"id": "github", "name": "GitHub", "description": "GitHub 仓库同步"},
    {"id": "web_crawler", "name": "网页爬虫", "description": "网页内容抓取"},
    {"id": "rss", "name": "RSS", "description": "RSS 订阅源同步"}
  ]
}
```

#### 5.20.2 测试凭据

- **URL**: `POST /api/v1/datasource/validate-credentials`
- **权限**: Admin

#### 5.20.3 创建数据源

- **URL**: `POST /api/v1/datasource`
- **权限**: Admin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 是 | 名称 |
| type | string | 是 | 连接器类型 |
| knowledge_base_id | string | 是 | 目标知识库 ID |
| config | object | 是 | 连接配置 |
| sync_schedule | string | 否 | 同步计划 (cron) |
| sync_mode | string | 否 | 同步模式：incremental / full |
| conflict_strategy | string | 否 | 冲突策略：overwrite / skip |

#### 5.20.4 数据源列表

- **URL**: `GET /api/v1/datasource`
- **权限**: Viewer

#### 5.20.5 数据源详情

- **URL**: `GET /api/v1/datasource/:id`
- **权限**: Viewer

#### 5.20.6 更新数据源

- **URL**: `PUT /api/v1/datasource/:id`
- **权限**: Admin

#### 5.20.7 删除数据源

- **URL**: `DELETE /api/v1/datasource/:id`
- **权限**: Admin

#### 5.20.8 更新凭据

- **URL**: `PUT /api/v1/datasource/:id/credentials`
- **权限**: Admin

#### 5.20.9 删除凭据字段

- **URL**: `DELETE /api/v1/datasource/:id/credentials/:field`
- **权限**: Admin

#### 5.20.10 验证连接

- **URL**: `POST /api/v1/datasource/:id/validate`
- **权限**: Admin

#### 5.20.11 可用资源列表

- **URL**: `GET /api/v1/datasource/:id/resources`
- **权限**: Admin

#### 5.20.12 手动同步

- **URL**: `POST /api/v1/datasource/:id/sync`
- **权限**: Admin

#### 5.20.13 暂停同步

- **URL**: `POST /api/v1/datasource/:id/pause`
- **权限**: Admin

#### 5.20.14 恢复同步

- **URL**: `POST /api/v1/datasource/:id/resume`
- **权限**: Admin

#### 5.20.15 同步日志列表

- **URL**: `GET /api/v1/datasource/:id/logs`
- **权限**: Viewer

#### 5.20.16 同步日志详情

- **URL**: `GET /api/v1/datasource/logs/:log_id`
- **权限**: Viewer

---

### 5.21 Wiki 页面管理

#### 5.21.1 页面列表

- **URL**: `GET /api/v1/knowledgebase/:kb_id/wiki/pages`
- **权限**: Viewer

#### 5.21.2 创建页面

- **URL**: `POST /api/v1/knowledgebase/:kb_id/wiki/pages`
- **权限**: OwnedWikiKBOrAdmin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| title | string | 是 | 页面标题 |
| slug | string | 否 | URL 路径名 |
| content | string | 否 | Markdown 内容 |
| folder_id | string | 否 | 所属文件夹 ID |

#### 5.21.3 移动页面

- **URL**: `PUT /api/v1/knowledgebase/:kb_id/wiki/move-page`
- **权限**: OwnedWikiKBOrAdmin

#### 5.21.4 获取页面

- **URL**: `GET /api/v1/knowledgebase/:kb_id/wiki/pages/*slug`
- **权限**: Viewer

#### 5.21.5 更新页面

- **URL**: `PUT /api/v1/knowledgebase/:kb_id/wiki/pages/*slug`
- **权限**: OwnedWikiKBOrAdmin

#### 5.21.6 删除页面

- **URL**: `DELETE /api/v1/knowledgebase/:kb_id/wiki/pages/*slug`
- **权限**: OwnedWikiKBOrAdmin

#### 5.21.7 文件夹列表

- **URL**: `GET /api/v1/knowledgebase/:kb_id/wiki/folders`
- **权限**: Viewer

#### 5.21.8 创建文件夹

- **URL**: `POST /api/v1/knowledgebase/:kb_id/wiki/folders`
- **权限**: OwnedWikiKBOrAdmin

#### 5.21.9 更新文件夹

- **URL**: `PUT /api/v1/knowledgebase/:kb_id/wiki/folders/:folder_id`
- **权限**: OwnedWikiKBOrAdmin

#### 5.21.10 删除文件夹

- **URL**: `DELETE /api/v1/knowledgebase/:kb_id/wiki/folders/:folder_id`
- **权限**: OwnedWikiKBOrAdmin

#### 5.21.11 索引页

- **URL**: `GET /api/v1/knowledgebase/:kb_id/wiki/index`
- **权限**: Viewer

#### 5.21.12 编辑日志

- **URL**: `GET /api/v1/knowledgebase/:kb_id/wiki/log`
- **权限**: Viewer

#### 5.21.13 知识图谱

- **URL**: `GET /api/v1/knowledgebase/:kb_id/wiki/graph`
- **权限**: Viewer

#### 5.21.14 统计信息

- **URL**: `GET /api/v1/knowledgebase/:kb_id/wiki/stats`
- **权限**: Viewer

#### 5.21.15 搜索页面

- **URL**: `GET /api/v1/knowledgebase/:kb_id/wiki/search`
- **权限**: Viewer

#### 5.21.16 重建链接

- **URL**: `POST /api/v1/knowledgebase/:kb_id/wiki/rebuild-links`
- **权限**: OwnedWikiKBOrAdmin

#### 5.21.17 Lint 检查

- **URL**: `GET /api/v1/knowledgebase/:kb_id/wiki/lint`
- **权限**: Viewer

#### 5.21.18 自动修复

- **URL**: `POST /api/v1/knowledgebase/:kb_id/wiki/auto-fix`
- **权限**: OwnedWikiKBOrAdmin

#### 5.21.19 问题列表

- **URL**: `GET /api/v1/knowledgebase/:kb_id/wiki/issues`
- **权限**: Viewer

#### 5.21.20 更新问题状态

- **URL**: `PUT /api/v1/knowledgebase/:kb_id/wiki/issues/:issue_id/status`
- **权限**: OwnedWikiKBOrAdmin

---

### 5.22 IM 渠道管理

#### 5.22.1 IM 回调（公开）

- **URL**: `GET/POST /api/v1/im/callback/:channel_id`
- **权限**: 签名验证（无需 JWT）
- **说明**: IM 平台消息回调端点

#### 5.22.2 创建 IM 渠道

- **URL**: `POST /api/v1/agents/:id/im-channels`
- **权限**: Admin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| channel_type | string | 是 | 渠道类型：wechat / wecom / feishu / dingtalk / telegram / slack / mattermost |
| name | string | 是 | 渠道名称 |
| config | object | 是 | 渠道配置 |

#### 5.22.3 Agent 的 IM 渠道列表

- **URL**: `GET /api/v1/agents/:id/im-channels`
- **权限**: Viewer

#### 5.22.4 所有 IM 渠道列表

- **URL**: `GET /api/v1/im-channels`
- **权限**: Viewer

#### 5.22.5 更新 IM 渠道

- **URL**: `PUT /api/v1/im-channels/:id`
- **权限**: Admin

#### 5.22.6 删除 IM 渠道

- **URL**: `DELETE /api/v1/im-channels/:id`
- **权限**: Admin

#### 5.22.7 启用/禁用

- **URL**: `POST /api/v1/im-channels/:id/toggle`
- **权限**: Admin

#### 5.22.8 获取微信 QR 码

- **URL**: `POST /api/v1/wechat/qrcode`
- **权限**: Admin

#### 5.22.9 轮询 QR 码状态

- **URL**: `POST /api/v1/wechat/qrcode/status`
- **权限**: Admin

---

### 5.23 Embed 渠道管理

#### 5.23.1 公开 Embed 接口

这些接口使用 Embed Token 鉴权，无需 JWT。

| 方法 | URL | 说明 |
|------|-----|------|
| POST | `/api/v1/embed/:channel_id/exchange` | 交换 Embed 会话 |
| GET | `/api/v1/embed/:channel_id/config` | 获取 Embed 配置 |
| GET | `/api/v1/embed/:channel_id/suggested-questions` | 推荐问题 |
| GET | `/api/v1/embed/:channel_id/chunks/:chunk_id` | 获取分块 |
| POST | `/api/v1/embed/:channel_id/sessions` | 创建 Embed 会话 |
| POST | `/api/v1/embed/:channel_id/knowledge-chat/:session_id` | Embed 知识聊天 |
| POST | `/api/v1/embed/:channel_id/agent-chat/:session_id` | Embed Agent 聊天 |
| GET | `/api/v1/embed/:channel_id/messages/:session_id/load` | 加载消息 |
| POST | `/api/v1/embed/:channel_id/sessions/:session_id/stop` | 停止会话 |
| POST | `/api/v1/embed/:channel_id/sessions/:session_id/events` | Webhook 事件 |
| GET | `/api/v1/embed/:channel_id/files` | 文件服务 |

#### 5.23.2 管理接口

| 方法 | URL | 权限 | 说明 |
|------|-----|------|------|
| POST | `/api/v1/agents/:id/embed-channels` | Admin | 创建 Embed 渠道 |
| GET | `/api/v1/agents/:id/embed-channels` | Viewer | Agent 的 Embed 渠道列表 |
| GET | `/api/v1/embed-channels` | Viewer | 所有 Embed 渠道列表 |
| PUT | `/api/v1/embed-channels/:channel_id` | Admin | 更新 Embed 渠道 |
| DELETE | `/api/v1/embed-channels/:channel_id` | Admin | 删除 Embed 渠道 |
| POST | `/api/v1/embed-channels/:channel_id/rotate-token` | Admin | 轮换 Token |
| POST | `/api/v1/embed-channels/:channel_id/preview-session` | Viewer | 预览会话 |
| GET | `/api/v1/embed-channels/:channel_id/stats` | Viewer | 渠道统计 |

---

### 5.24 系统管理 (System)

#### 5.24.1 系统信息

- **URL**: `GET /api/v1/system/info`
- **权限**: Viewer

#### 5.24.2 解析引擎列表

- **URL**: `GET /api/v1/system/parser-engines`
- **权限**: Viewer

#### 5.24.3 检查解析引擎

- **URL**: `POST /api/v1/system/parser-engines/check`
- **权限**: Admin

#### 5.24.4 重连 DocReader

- **URL**: `POST /api/v1/system/docreader/reconnect`
- **权限**: Admin

#### 5.24.5 存储引擎状态

- **URL**: `GET /api/v1/system/storage-engine-status`
- **权限**: Viewer

#### 5.24.6 检查存储引擎

- **URL**: `POST /api/v1/system/storage-engine-check`
- **权限**: Admin

#### 5.24.7 提升系统管理员

- **URL**: `POST /api/v1/system/admin/promote`
- **权限**: SystemAdmin

#### 5.24.8 撤销系统管理员

- **URL**: `POST /api/v1/system/admin/revoke`
- **权限**: SystemAdmin

#### 5.24.9 列出系统管理员

- **URL**: `GET /api/v1/system/admin/list`
- **权限**: SystemAdmin

#### 5.24.10 系统设置列表

- **URL**: `GET /api/v1/system/admin/settings`
- **权限**: SystemAdmin

#### 5.24.11 获取设置

- **URL**: `GET /api/v1/system/admin/settings/:key`
- **权限**: SystemAdmin

#### 5.24.12 更新设置

- **URL**: `PUT /api/v1/system/admin/settings/:key`
- **权限**: SystemAdmin

#### 5.24.13 重置设置

- **URL**: `DELETE /api/v1/system/admin/settings/:key`
- **权限**: SystemAdmin

#### 5.24.14 应用默认配额

- **URL**: `POST /api/v1/system/admin/tenants/apply-default-storage-quota`
- **权限**: SystemAdmin

#### 5.24.15 系统审计日志

- **URL**: `GET /api/v1/system/admin/audit-log`
- **权限**: SystemAdmin

---

### 5.25 初始化管理 (Initialization)

| 方法 | URL | 权限 | 说明 |
|------|-----|------|------|
| GET | `/api/v1/initialization/config/:kbId` | Viewer | 获取 KB 配置 |
| POST | `/api/v1/initialization/initialize/:kbId` | OwnedKBOrAdmin | 初始化 KB |
| PUT | `/api/v1/initialization/config/:kbId` | OwnedKBOrAdmin | 更新 KB 配置 |
| GET | `/api/v1/initialization/ollama/status` | Viewer | Ollama 状态 |
| GET | `/api/v1/initialization/ollama/models` | Viewer | Ollama 模型列表 |
| POST | `/api/v1/initialization/ollama/models/check` | Admin | 检查 Ollama 模型 |
| POST | `/api/v1/initialization/ollama/models/download` | Admin | 下载 Ollama 模型 |
| GET | `/api/v1/initialization/ollama/download/progress/:taskId` | Viewer | 下载进度 |
| GET | `/api/v1/initialization/ollama/download/tasks` | Viewer | 下载任务列表 |
| POST | `/api/v1/initialization/remote/check` | Admin | 检查远程模型 |
| POST | `/api/v1/initialization/embedding/test` | Admin | 测试 Embedding |
| POST | `/api/v1/initialization/rerank/check` | Admin | 检查 Rerank |
| POST | `/api/v1/initialization/asr/check` | Admin | 检查 ASR |
| POST | `/api/v1/initialization/multimodal/test` | Admin | 测试多模态 |
| POST | `/api/v1/initialization/extract/text-relation` | Admin | 文本关系抽取 |
| POST | `/api/v1/initialization/extract/fabri-tag` | Admin | 标签抽取 |
| POST | `/api/v1/initialization/extract/fabri-text` | Admin | 文本抽取 |

---

### 5.26 评估 (Evaluation)

#### 5.26.1 执行评估

- **URL**: `POST /api/v1/evaluation/`
- **权限**: Admin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| dataset_id | string | 是 | 数据集 ID |
| knowledge_base_id | string | 是 | 知识库 ID |
| chat_id | string | 否 | 聊天模型 ID |
| rerank_id | string | 否 | Rerank 模型 ID |

#### 5.26.2 评估结果

- **URL**: `GET /api/v1/evaluation/`
- **权限**: Viewer

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| task_id | string | 是 | 任务 ID |

---

### 5.27 技能管理 (Skill)

#### 5.27.1 预装技能列表

- **URL**: `GET /api/v1/skills`
- **权限**: Viewer

---

### 5.28 用户收藏 (User Favorite)

#### 5.28.1 我的收藏

- **URL**: `GET /api/v1/user/favorites`
- **权限**: Viewer

**请求参数 (Query)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| type | string | 否 | 类型筛选：kb / agent |

#### 5.28.2 添加收藏

- **URL**: `POST /api/v1/user/favorites`
- **权限**: Viewer

#### 5.28.3 移除收藏

- **URL**: `DELETE /api/v1/user/favorites/:type/:id`
- **权限**: Viewer

---

### 5.29 文件服务 (File)

| 方法 | URL | 认证 | 说明 |
|------|-----|------|------|
| GET | `/files` | 需认证 | 文件代理服务 (Query: file_path) |
| GET | `/api/v1/files/presigned` | 无需认证 | 预签名文件访问 (Query: file_path, tenant_id, expires, sig) |
| HEAD | `/api/v1/files/presigned` | 无需认证 | 预签名 HEAD |
| GET | `/api/v1/files/presigned-preview` | Admin | 预签名 URL 预览诊断 |

---

### 5.30 WeKnoraCloud

#### 5.30.1 保存凭证

- **URL**: `POST /api/v1/weknoracloud/credentials`
- **权限**: Admin

**请求参数 (Body)：**

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| app_id | string | 是 | 应用 ID |
| app_secret | string | 是 | 应用密钥 |

#### 5.30.2 状态检测

- **URL**: `GET /api/v1/models/weknoracloud/status`
- **权限**: Viewer

---

### 5.31 健康检查

- **URL**: `GET /health`
- **权限**: 公开接口
- **说明**: 服务健康检查

**响应示例：**

```json
{
  "status": "ok"
}
```

---

## 6. 通用数据模型

### 6.1 Chunk 分块模型

| 字段名 | 类型 | 说明 |
|--------|------|------|
| id | string | 分块 ID (UUID) |
| seq_id | int64 | 自增序号 |
| tenant_id | uint64 | 租户 ID |
| knowledge_id | string | 所属知识 ID |
| knowledge_base_id | string | 所属知识库 ID |
| tag_id | string | 标签 ID |
| content | string | 分块内容 |
| chunk_index | int | 分块在文档中的序号 |
| is_enabled | bool | 是否启用 |
| flags | int | 位标志（1=可推荐） |
| status | int | 状态 (0=默认, 1=已存储, 2=已索引) |
| start_at | int | 原文起始位置 |
| end_at | int | 原文结束位置 |
| chunk_type | string | 类型：text / parent_text / image_ocr / image_caption / summary / entity / relationship / faq / web_search / table_summary / table_column / wiki_page |
| parent_chunk_id | string | 父分块 ID |
| metadata | object | 扩展元数据 |
| image_info | string | 图片信息 JSON |
| created_at | time | 创建时间 |
| updated_at | time | 更新时间 |

### 6.2 CustomAgent 智能体模型

| 字段名 | 类型 | 说明 |
|--------|------|------|
| id | string | ID (UUID 或内建 ID) |
| name | string | 名称 |
| description | string | 描述 |
| avatar | string | 头像 |
| is_builtin | bool | 是否内建 |
| tenant_id | uint64 | 租户 ID |
| created_by | string | 创建者 ID |
| creator_name | string | 创建者名称（运行时填充） |
| runnable_by_viewer | bool | Viewer 是否可运行 |
| config | object | 配置（见 CustomAgentConfig） |
| created_at | time | 创建时间 |
| updated_at | time | 更新时间 |

### 6.3 SSE 流式响应模型 (StreamResponse)

| 字段名 | 类型 | 说明 |
|--------|------|------|
| id | string | 消息 ID |
| response_type | string | 事件类型 |
| content | string | 内容片段 |
| done | bool | 是否完成 |
| knowledge_references | array | 知识引用 |
| session_id | string | 会话 ID |
| assistant_message_id | string | 助手消息 ID |
| tool_calls | array | 工具调用列表 |
| data | object | 附加数据 |
| usage | object | Token 使用统计 |
| finish_reason | string | 结束原因 |

### 6.4 SSE response_type 枚举

| 值 | 说明 |
|-----|------|
| answer | 回答内容 |
| references | 知识引用 |
| thinking | 思考过程 |
| tool_call | 工具调用 |
| tool_result | 工具结果 |
| error | 错误 |
| reflection | 反思 |
| session_title | 会话标题 |
| agent_query | 查询已接收 |
| complete | 完成 |
| tool_approval_required | 需要工具审批 |
| tool_approval_resolved | 工具审批已解决 |

### 6.5 Token 使用统计

| 字段名 | 类型 | 说明 |
|--------|------|------|
| prompt_tokens | int | 提示 token 数 |
| completion_tokens | int | 生成 token 数 |
| total_tokens | int | 总 token 数 |
| cached_tokens | int | 缓存命中的 token 数 |

---

> **文档版本**: v1.0
> **最后更新**: 2026-06-24
> **覆盖范围**: 30+ 功能模块，200+ API 接口