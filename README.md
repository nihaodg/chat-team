# AI 群聊助手

一个基于 Wails 的桌面应用程序，让你在群聊中与多个 AI 同时对话。

## 功能特性

- **多 AI 支持**：同时接入 OpenAI、Claude、Gemini 等多个 AI 模型
- **角色管理**：为每个 AI 配置独立角色、名称、头像和系统提示词
- **@ 提及**：使用 `@角色名` 指定特定 AI 回复
- **流式响应**：实时显示 AI 回复，无需等待
- **本地存储**：聊天记录保存在本地 SQLite 数据库
- **暗色主题**：现代化 UI 设计，支持暗色/亮色切换
- **单文件部署**：打包为单个 .exe 文件，双击即用

## 项目结构

```
aichat/
├── main.go              # Wails 应用入口
├── app.go               # 主应用逻辑
├── internal/
│   ├── ai/              # AI 角色管理
│   ├── api/             # API 客户端实现
│   ├── message/         # 消息总线
│   ├── models/          # 数据模型
│   └── store/           # SQLite 存储
├── frontend/            # Vue 3 前端
│   ├── src/
│   │   ├── App.vue      # 主界面
│   │   └── style.css    # 全局样式
│   └── package.json
└── build/               # 构建输出
    └── bin/aichat.exe   # Windows 可执行文件
```

## 快速开始

### 开发模式

```bash
# 启动开发服务器
wails dev
```

### 构建

```bash
# 构建 Windows 可执行文件
wails build -platform windows/amd64

# 构建 macOS 可执行文件
wails build -platform darwin/amd64

# 构建 Linux 可执行文件
wails build -platform linux/amd64
```

## 支持的 AI 提供商

| 提供商 | 模型示例 | API 端点 |
|--------|---------|---------|
| OpenAI | gpt-4, gpt-3.5-turbo | https://api.openai.com/v1 |
| Claude | claude-3-opus, claude-3-sonnet | https://api.anthropic.com/v1 |
| Gemini | gemini-pro, gemini-ultra | https://generativelanguage.googleapis.com/v1beta |

## 使用方法

1. **添加 AI 角色**：
   - 点击侧边栏右上角的 "+" 按钮
   - 填写角色名称、提供商、模型、API Key
   - 可选配置系统提示词和颜色

2. **发送消息**：
   - 在输入框输入消息
   - 使用 `@角色名` 指定 AI（例如：`@Claude 帮我写首诗`）
   - 按 Ctrl+Enter 发送

3. **管理角色**：
   - 鼠标悬停在角色上可看到删除按钮
   - 点击设置按钮可调整应用配置

## 技术栈

- **后端**：Go 1.21+
- **前端**：Vue 3 + TypeScript
- **UI 框架**：Element Plus
- **打包**：Wails v2
- **数据库**：SQLite

## 许可证

MIT License
