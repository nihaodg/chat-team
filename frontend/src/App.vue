<template>
  <div class="app-container">
    <!-- 侧边栏：角色列表 -->
    <aside class="sidebar">
      <div class="sidebar-header">
        <h2>AI 角色</h2>
        <el-button @click="showAddRoleDialog = true" circle>
          <el-icon><Plus /></el-icon>
        </el-button>
      </div>
      
      <div class="role-list">
        <div 
          v-for="role in roles" 
          :key="role.id"
          class="role-item"
          :style="{ borderLeftColor: role.color || '#4361ee' }"
        >
          <div class="role-avatar">{{ role.name.charAt(0) }}</div>
          <div class="role-info">
            <div class="role-name">{{ role.name }}</div>
            <div class="role-desc">{{ role.description }}</div>
          </div>
          <el-button 
            size="small" 
            type="danger" 
            circle
            @click="removeRole(role.id)"
            class="role-delete"
          >
            <el-icon><Close /></el-icon>
          </el-button>
        </div>
      </div>
    </aside>

    <!-- 主聊天区域 -->
    <main class="chat-area">
      <!-- 聊天头部 -->
      <header class="chat-header">
        <h1>AI 群聊助手</h1>
        <div class="header-actions">
          <el-button @click="showSettingsDialog = true">
            <el-icon><Setting /></el-icon>
            设置
          </el-button>
        </div>
      </header>

      <!-- 消息列表 -->
      <div class="messages-container" ref="messagesContainer">
        <div 
          v-for="msg in messages" 
          :key="msg.id"
          class="message"
          :class="{ 'user-message': msg.roleId === 'user', 'ai-message': msg.roleId !== 'user' }"
        >
          <div class="message-header">
            <span class="message-sender">{{ getSenderName(msg.roleId) }}</span>
            <span class="message-time">{{ formatTime(msg.timestamp) }}</span>
          </div>
          <div class="message-content" v-html="renderMarkdown(msg.content)"></div>
        </div>
        
        <!-- 空状态 -->
        <div v-if="messages.length === 0" class="empty-state">
          <el-icon :size="64" color="#666"><ChatDotRound /></el-icon>
          <p>开始与 AI 对话吧！</p>
          <p class="hint">使用 @角色名 来指定特定的 AI</p>
        </div>
      </div>

      <!-- 输入区域 -->
      <div class="input-area">
        <el-input
          v-model="inputMessage"
          type="textarea"
          :rows="3"
          placeholder="输入消息... 使用 @ 来指定 AI 角色"
          @keydown.enter.ctrl="sendMessage"
          resize="none"
        />
        <div class="input-actions">
          <span class="hint-text">Ctrl+Enter 发送</span>
          <el-button type="primary" @click="sendMessage" :disabled="!inputMessage.trim()">
            <el-icon><Promotion /></el-icon>
            发送
          </el-button>
        </div>
      </div>
    </main>

    <!-- 添加角色对话框 -->
    <el-dialog v-model="showAddRoleDialog" title="添加 AI 角色" width="600px">
      <el-form :model="newRole" label-width="100px">
        <el-form-item label="名称">
          <el-input v-model="newRole.name" placeholder="例如：Claude 创意助手" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="newRole.description" placeholder="角色描述" />
        </el-form-item>
        <el-form-item label="提供商">
          <el-select v-model="newRole.provider" placeholder="选择提供商">
            <el-option label="OpenAI" value="openai" />
            <el-option label="Claude" value="claude" />
            <el-option label="Gemini" value="gemini" />
          </el-select>
        </el-form-item>
        <el-form-item label="模型">
          <el-input v-model="newRole.model" placeholder="例如：gpt-4, claude-3-opus" />
        </el-form-item>
        <el-form-item label="API Key">
          <el-input v-model="newRole.apiKey" type="password" show-password />
        </el-form-item>
        <el-form-item label="系统提示">
          <el-input v-model="newRole.systemPrompt" type="textarea" :rows="4" placeholder="系统提示词" />
        </el-form-item>
        <el-form-item label="颜色">
          <el-color-picker v-model="newRole.color" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddRoleDialog = false">取消</el-button>
        <el-button type="primary" @click="addRole">添加</el-button>
      </template>
    </el-dialog>

    <!-- 设置对话框 -->
    <el-dialog v-model="showSettingsDialog" title="设置" width="500px">
      <el-form label-width="100px">
        <el-form-item label="主题">
          <el-switch v-model="isDarkTheme" active-text="暗色" inactive-text="亮色" />
        </el-form-item>
        <el-form-item label="消息限制">
          <el-input-number v-model="messageLimit" :min="10" :max="200" />
        </el-form-item>
      </el-form>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick, computed } from 'vue'
import { Plus, Close, Setting, ChatDotRound, Promotion } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import MarkdownIt from 'markdown-it'
import { GetAIRoles, AddAIRole, RemoveAIRole, SendMessage, GetMessages, SaveMessage } from '../wailsjs/go/main/App'

// 定义本地接口类型
interface AIRole {
  id: string
  name: string
  avatar?: string
  description: string
  provider: string
  model: string
  apiKey: string
  baseUrl?: string
  systemPrompt: string
  color: string
  createdAt?: any
  updatedAt?: any
}

interface ChatMessage {
  id: string
  roleId: string
  content: string
  timestamp: string
  mentions: string[]
  isStreaming: boolean
}

const md = new MarkdownIt()

// 状态
const roles = ref<AIRole[]>([])
const messages = ref<ChatMessage[]>([])
const inputMessage = ref('')
const showAddRoleDialog = ref(false)
const showSettingsDialog = ref(false)
const isDarkTheme = ref(true)
const messageLimit = ref(50)
const messagesContainer = ref<HTMLElement | null>(null)

// 新角色表单
const newRole = ref<AIRole>({
  id: '',
  name: '',
  avatar: '',
  description: '',
  provider: 'openai',
  model: '',
  apiKey: '',
  baseUrl: '',
  systemPrompt: '',
  color: '#4361ee',
  createdAt: undefined,
  updatedAt: undefined
})

// 方法
const getSenderName = (roleId: string): string => {
  if (roleId === 'user') return '我'
  const role = roles.value.find(r => r.id === roleId)
  return role ? role.name : '未知'
}

const formatTime = (timestamp: string): string => {
  if (!timestamp) return ''
  const date = new Date(timestamp)
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

const renderMarkdown = (content: string): string => {
  return md.render(content)
}

const addRole = async () => {
  if (!newRole.value.name || !newRole.value.apiKey) {
    ElMessage.warning('请填写名称和 API Key')
    return
  }

  newRole.value.id = Date.now().toString()
  
  try {
    await AddAIRole(newRole.value as any)
    ElMessage.success('角色添加成功')
    showAddRoleDialog.value = false
    loadRoles()
  } catch (error) {
    ElMessage.error('添加失败：' + error)
  }
}

const removeRole = async (id: string) => {
  try {
    await RemoveAIRole(id)
    ElMessage.success('角色已删除')
    loadRoles()
  } catch (error) {
    ElMessage.error('删除失败：' + error)
  }
}

const sendMessage = async () => {
  if (!inputMessage.value.trim()) return

  const content = inputMessage.value.trim()
  inputMessage.value = ''

  // 保存用户消息
  const userMsg: ChatMessage = {
    id: Date.now().toString(),
    roleId: 'user',
    content: content,
    timestamp: new Date().toISOString(),
    mentions: [],
    isStreaming: false
  }
  messages.value.push(userMsg)
  SaveMessage(userMsg as any)

  // 获取被提及的角色
  try {
    const mentionedRoles = await SendMessage(content)
    
    // 为每个被提及的角色创建 AI 回复
    for (const role of mentionedRoles) {
      const aiMsg: ChatMessage = {
        id: (Date.now() + Math.random()).toString(),
        roleId: role.id,
        content: '正在思考...',
        timestamp: new Date().toISOString(),
        mentions: [],
        isStreaming: true
      }
      messages.value.push(aiMsg)
      scrollToBottom()
    }
  } catch (error) {
    ElMessage.error('发送失败：' + error)
  }
}

const scrollToBottom = () => {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

const loadRoles = async () => {
  try {
    roles.value = await GetAIRoles()
  } catch (error) {
    console.error('加载角色失败：', error)
  }
}

const loadMessages = async () => {
  try {
    messages.value = await GetMessages(messageLimit.value)
    scrollToBottom()
  } catch (error) {
    console.error('加载消息失败：', error)
  }
}

onMounted(() => {
  loadRoles()
  loadMessages()
})
</script>

<style scoped>
.app-container {
  display: flex;
  height: 100vh;
  background-color: var(--bg-primary);
}

.sidebar {
  width: 280px;
  background-color: var(--bg-secondary);
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
}

.sidebar-header {
  padding: 20px;
  border-bottom: 1px solid var(--border-color);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.sidebar-header h2 {
  font-size: 18px;
  font-weight: 600;
}

.role-list {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.role-item {
  display: flex;
  align-items: center;
  padding: 12px;
  margin-bottom: 8px;
  background-color: var(--bg-tertiary);
  border-radius: 8px;
  border-left: 3px solid var(--accent-color);
  position: relative;
  transition: transform 0.2s;
}

.role-item:hover {
  transform: translateX(4px);
}

.role-item:hover .role-delete {
  opacity: 1;
}

.role-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background-color: var(--accent-color);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
  font-size: 18px;
  margin-right: 12px;
}

.role-info {
  flex: 1;
  min-width: 0;
}

.role-name {
  font-weight: 500;
  margin-bottom: 2px;
}

.role-desc {
  font-size: 12px;
  color: var(--text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.role-delete {
  opacity: 0;
  transition: opacity 0.2s;
}

.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.chat-header {
  padding: 20px;
  border-bottom: 1px solid var(--border-color);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.chat-header h1 {
  font-size: 20px;
  font-weight: 600;
}

.messages-container {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
}

.message {
  margin-bottom: 16px;
  max-width: 70%;
}

.user-message {
  margin-left: auto;
}

.ai-message {
  margin-right: auto;
}

.message-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 4px;
  font-size: 12px;
}

.message-sender {
  font-weight: 500;
  color: var(--accent-color);
}

.message-time {
  color: var(--text-secondary);
}

.message-content {
  padding: 12px 16px;
  border-radius: 12px;
  background-color: var(--bg-tertiary);
  line-height: 1.6;
}

.user-message .message-content {
  background-color: var(--accent-color);
  color: white;
}

.ai-message .message-content {
  border: 1px solid var(--border-color);
}

.message-content :deep(pre) {
  background-color: #0d0d0d;
  padding: 12px;
  border-radius: 6px;
  overflow-x: auto;
}

.message-content :deep(code) {
  font-family: 'Fira Code', monospace;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--text-secondary);
}

.empty-state p {
  margin-top: 16px;
  font-size: 16px;
}

.empty-state .hint {
  font-size: 14px;
  color: var(--text-secondary);
  opacity: 0.7;
}

.input-area {
  padding: 20px;
  border-top: 1px solid var(--border-color);
  background-color: var(--bg-secondary);
}

.input-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 10px;
}

.hint-text {
  font-size: 12px;
  color: var(--text-secondary);
}
</style>
