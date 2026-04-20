# 🤖 AI 智能客服

基于 Go + OpenAI API 的智能客服系统，集成 RAG 知识库检索和完善的会话管理。

## ✨ 功能特性

- **智能对话** — 基于大语言模型的自然语言交互
- **RAG 知识库** — 检索增强生成，基于企业知识库精准回答
- **流式输出** — WebSocket 流式返回 AI 回复，实时打字效果
- **会话管理** — 持久化存储、TTL 过期、历史消息限制、元数据管理
- **美观界面** — 现代化聊天 UI，侧边栏会话列表、知识库状态
- **可配置** — 支持自定义系统提示词、模型、API 地址、分块参数等

## 📁 项目结构

```
.
├── main.go                 # 程序入口
├── config/
│   └── config.go           # 配置管理
├── chat/
│   ├── service.go          # AI 聊天服务（OpenAI 对接 + RAG 集成）
│   └── session.go          # 会话管理（持久化、TTL、元数据）
├── rag/
│   ├── engine.go           # RAG 引擎（整合加载、分块、检索）
│   ├── loader.go           # 文档加载器（txt/md/jsonl）
│   ├── splitter.go         # 文本分块器（支持中英文）
│   ├── vector.go           # 向量存储（OpenAI Embedding + 余弦相似度）
│   └── util.go             # 工具函数
├── handler/
│   ├── handler.go          # HTTP/WebSocket 路由处理
│   └── html.go             # 前端页面
├── data/
│   ├── sessions/           # 会话持久化存储目录
│   └── knowledge/          # 知识库文档目录
│       ├── company-info.md
│       ├── return-policy.md
│       ├── faq.md
│       └── products.jsonl
├── .env.example            # 环境变量示例
├── go.mod
└── README.md
```

## 🚀 快速开始

### 1. 环境要求

- Go 1.21+
- OpenAI API Key（或兼容 API，如 Azure OpenAI、国内代理）

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 配置环境变量

```bash
cp .env.example .env
```

编辑 `.env` 文件，填入你的 API Key：

```env
OPENAI_API_KEY=sk-your-api-key-here
OPENAI_BASE_URL=https://api.openai.com/v1
MODEL=gpt-3.5-turbo
```

> 如果使用国内 API 代理，修改 `OPENAI_BASE_URL` 为代理地址即可。

### 4. 准备知识库

将知识库文档放入 `data/knowledge/` 目录，支持以下格式：

- **.txt** — 纯文本文件
- **.md** — Markdown 文件
- **.jsonl** — JSONL 格式，每行一个 JSON 对象 `{"content": "...", "source": "..."}`

项目已内置示例知识库文档。

### 5. 运行服务

```bash
go run main.go
```

访问 http://localhost:8080 即可使用。

## 📡 API 接口

### 聊天

```bash
# 普通聊天
POST /api/chat
{"session_id": "sess_123", "message": "你好"}

# WebSocket 流式聊天
WS /api/chat/stream
→ {"session_id": "sess_123", "message": "你好"}
← {"type": "session", "session_id": "sess_123"}
← {"type": "chunk", "chunk": "你"}
← {"type": "chunk", "chunk": "好"}
← {"type": "done"}
```

### 会话管理

```bash
GET    /api/sessions              # 列出所有会话
GET    /api/sessions/:id          # 获取会话详情（含历史）
DELETE /api/sessions/:id          # 删除会话
POST   /api/sessions/:id/clear    # 清除会话历史
PUT    /api/sessions/:id/meta     # 更新会话元数据
```

### 知识库管理

```bash
GET  /api/knowledge/status        # 获取知识库状态
POST /api/knowledge/rebuild       # 重建知识库索引
POST /api/knowledge/query         # 直接查询知识库
     {"query": "退货政策", "top_k": 3}
```

## ⚙️ 配置说明

| 环境变量 | 说明 | 默认值 |
|---------|------|--------|
| `OPENAI_API_KEY` | OpenAI API 密钥 | 无（必填） |
| `OPENAI_BASE_URL` | API 基础 URL | `https://api.openai.com/v1` |
| `MODEL` | 聊天模型 | `gpt-3.5-turbo` |
| `PORT` | 服务端口 | `8080` |
| `SYSTEM_PROMPT` | 系统提示词 | 见 `.env.example` |
| **会话管理** | | |
| `SESSION_DATA_DIR` | 会话持久化目录 | `./data/sessions` |
| `SESSION_TTL` | 会话过期时间（分钟） | `120` |
| `MAX_MESSAGES` | 单会话最大消息数 | `50` |
| **RAG 知识库** | | |
| `KNOWLEDGE_DIR` | 知识库文档目录 | `./data/knowledge` |
| `EMBEDDING_MODEL` | 向量嵌入模型 | `text-embedding-3-small` |
| `RAG_TOP_K` | 检索返回 Top K | `3` |
| `CHUNK_SIZE` | 文本分块大小（字符） | `500` |
| `CHUNK_OVERLAP` | 分块重叠字符数 | `50` |

## 🏗️ 架构说明

### RAG 工作流程

```
用户提问 → 向量检索知识库 → 注入上下文 → LLM 生成回答
                ↓
    [加载文档] → [文本分块] → [生成 Embedding] → [存储向量]
```

1. **文档加载**：启动时从 `KNOWLEDGE_DIR` 加载 txt/md/jsonl 文件
2. **文本分块**：按段落/句子分割，支持中英文，可配置分块大小和重叠
3. **向量嵌入**：调用 OpenAI Embedding API 生成向量
4. **相似度检索**：用户提问时，计算余弦相似度检索最相关的文档片段
5. **上下文注入**：将检索结果作为参考资料注入系统提示词

### 会话管理

- **持久化**：会话自动保存为 JSON 文件，重启后自动恢复
- **TTL 过期**：超过配置时间的会话自动清理
- **消息截断**：超出最大消息数时自动截断旧消息，保留最近上下文
- **元数据**：支持设置会话标题、用户 ID 等

## 📄 License

MIT
