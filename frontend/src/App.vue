<template>
  <div class="app-container">
    <!-- 侧边栏 -->
    <aside class="sidebar">
      <!-- 顶部 Tab -->
      <div class="sidebar-tabs">
        <div class="tab" :class="{ active: sidebarTab === 'sessions' }" @click="sidebarTab = 'sessions'">
          <el-icon><ChatDotRound /></el-icon>
          会话
        </div>
        <div class="tab" :class="{ active: sidebarTab === 'roles' }" @click="sidebarTab = 'roles'">
          <el-icon><UserFilled /></el-icon>
          角色
        </div>
      </div>

      <!-- 会话列表 -->
      <div v-if="sidebarTab === 'sessions'" class="session-section">
        <div class="section-header">
          <span>我的对话</span>
          <el-button @click="createNewSession" circle size="small">
            <el-icon><Plus /></el-icon>
          </el-button>
        </div>
        <div class="session-list">
          <div
            v-for="sess in sessions"
            :key="sess.id"
            class="session-item"
            :class="{ active: activeSessionId === sess.id }"
            @click="switchSession(sess.id)"
          >
            <div class="session-info">
              <div class="session-name">{{ sess.name }}</div>
              <div class="session-meta">{{ sess.messageCount }} 条消息</div>
            </div>
            <el-button
              size="small"
              type="danger"
              circle
              class="session-delete"
              @click.stop="deleteSession(sess.id)"
            >
              <el-icon><Close /></el-icon>
            </el-button>
          </div>
          <div v-if="sessions.length === 0" class="empty-hint">
            点击 + 开始新对话
          </div>
        </div>
      </div>

      <!-- 角色列表 -->
      <div v-if="sidebarTab === 'roles'" class="role-section">
        <div class="section-header">
          <span>AI 角色</span>
          <el-button @click="showAddRoleDialog = true" circle size="small">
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
            <div class="role-avatar" :style="{ backgroundColor: role.color || '#4361ee' }">
              {{ role.name.charAt(0) }}
            </div>
            <div class="role-info">
              <div class="role-name">{{ role.name }}</div>
              <div class="role-desc">{{ role.description || role.model }}</div>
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
          <div v-if="roles.length === 0" class="empty-hint">
            点击 + 添加 AI 角色
          </div>
        </div>
        <div class="sidebar-footer">
          <el-button @click="showDebateDialog = true" class="full-width">
            <el-icon><ChatLineSquare /></el-icon>
            启动辩论
          </el-button>
        </div>
      </div>
    </aside>

    <!-- 主聊天区域 -->
    <main class="chat-area">
      <header class="chat-header">
        <h1>{{ activeSessionName || 'Chat Team' }}</h1>
        <div class="header-actions">
          <el-dropdown @command="handleExport">
            <el-button>
              <el-icon><Download /></el-icon>
              导出
              <el-icon><ArrowDown /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="markdown">导出 Markdown</el-dropdown-item>
                <el-dropdown-item command="json">导出 JSON</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
          <el-button @click="showStats">
            <el-icon><DataAnalysis /></el-icon>
            统计
          </el-button>
          <el-button @click="clearChat" type="danger">
            <el-icon><Delete /></el-icon>
            清空
          </el-button>
        </div>
      </header>

      <!-- 消息列表 -->
      <div class="messages-container" ref="messagesContainer">
        <div
          v-for="(msg, index) in messages"
          :key="msg.id || index"
          class="message"
          :class="{ 'user-message': msg.roleId === 'user', 'ai-message': msg.roleId !== 'user' }"
        >
          <div class="message-avatar" :style="{ backgroundColor: getRoleColor(msg.roleId) }">
            {{ getSenderInitial(msg.roleId) }}
          </div>
          <div class="message-body">
            <div class="message-header">
              <span class="message-sender">{{ getSenderName(msg.roleId) }}</span>
              <span class="message-time">{{ formatTime(msg.timestamp) }}</span>
            </div>
            <div class="message-content" v-html="renderMarkdown(msg.content)"></div>
          </div>
        </div>

        <div v-if="messages.length === 0 && activeSessionId" class="empty-state">
          <el-icon :size="64" color="#666"><ChatDotRound /></el-icon>
          <p>开始与 AI 对话吧！</p>
          <p class="hint">使用 @角色名 来指定特定的 AI</p>
        </div>

        <div v-if="!activeSessionId" class="empty-state">
          <el-icon :size="64" color="#666"><Notebook /></el-icon>
          <p>选择一个会话或创建新对话</p>
        </div>
      </div>

      <!-- 输入区域 -->
      <div class="input-area">
        <div class="mention-container" v-if="showMentions && mentionOptions.length > 0">
          <div
            v-for="(option, idx) in mentionOptions"
            :key="option.id"
            class="mention-option"
            :class="{ active: idx === mentionIndex }"
            @click="selectMention(option)"
          >
            <span class="mention-avatar" :style="{ backgroundColor: option.color }">
              {{ option.name.charAt(0) }}
            </span>
            <span>{{ option.name }}</span>
          </div>
        </div>
        <el-input
          v-model="inputMessage"
          type="textarea"
          :rows="3"
          placeholder="输入消息... 使用 @ 来指定 AI 角色，Ctrl+Enter 发送"
          @keydown.enter.ctrl="sendMessage"
          @input="handleInput"
          @keydown="handleKeydown"
          resize="none"
          :disabled="!activeSessionId"
        />
        <div class="input-actions">
          <span class="hint-text">Ctrl+Enter 发送</span>
          <el-button type="primary" @click="sendMessage" :disabled="!inputMessage.trim() || !activeSessionId">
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
          <el-select v-model="newRole.provider" placeholder="选择提供商" style="width: 100%">
            <el-option label="OpenAI (兼容)" value="openai" />
            <el-option label="Claude" value="claude" />
            <el-option label="Gemini" value="gemini" />
          </el-select>
        </el-form-item>
        <el-form-item label="模型">
          <el-input v-model="newRole.model" placeholder="gpt-4, claude-3-opus, gemini-pro" />
        </el-form-item>
        <el-form-item label="API 端点">
          <el-select v-model="baseUrlPreset" placeholder="选择预设端点" style="width: 100%; margin-bottom: 8px" @change="handleBaseUrlPreset">
            <el-option label="官方默认" value="" />
            <el-option label="One-API / New-API 中转" value="oneapi" />
            <el-option label="自定义中转" value="custom" />
          </el-select>
          <el-input v-model="newRole.baseUrl" :placeholder="baseUrlPlaceholder" />
          <div class="endpoint-hint">{{ endpointHint }}</div>
        </el-form-item>
        <el-form-item label="API Key">
          <el-input v-model="newRole.apiKey" type="password" show-password placeholder="中转站分配的 Key" />
        </el-form-item>
        <el-form-item label="系统提示">
          <el-input v-model="newRole.systemPrompt" type="textarea" :rows="3" placeholder="系统提示词" />
        </el-form-item>
        <el-form-item label="角色类型">
          <el-switch v-model="newRole.isAgent" active-text="Agent (可自主调用技能)" inactive-text="普通角色" />
        </el-form-item>
        <el-form-item v-if="newRole.isAgent" label="绑定技能">
          <el-select v-model="newRole.skillIds" multiple placeholder="选择技能" style="width: 100%">
            <el-option
              v-for="s in availableSkills"
              :key="s.id"
              :label="s.name"
              :value="s.id"
            />
          </el-select>
          <div class="endpoint-hint">Agent 会根据问题自动调用匹配的技能</div>
        </el-form-item>
        <el-form-item label="颜色">
          <el-color-picker v-model="newRole.color" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddRoleDialog = false">取消</el-button>
        <el-button type="primary" @click="addRole" :loading="addingRole">添加</el-button>
      </template>
    </el-dialog>

    <!-- 新建会话对话框 -->
    <el-dialog v-model="showNewSessionDialog" title="新建对话" width="500px">
      <el-form label-width="80px">
        <el-form-item label="名称">
          <el-input v-model="newSessionName" :placeholder="newSessionPlaceholder" />
        </el-form-item>
        <el-form-item label="包含角色">
          <el-select v-model="newSessionRoles" multiple placeholder="选择参与此对话的 AI（可选）" style="width: 100%">
            <el-option
              v-for="role in roles"
              :key="role.id"
              :label="role.name"
              :value="role.id"
            />
          </el-select>
          <div class="endpoint-hint">可选，仅用于标记此对话涉及的角色</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showNewSessionDialog = false">取消</el-button>
        <el-button type="primary" @click="confirmNewSession">创建</el-button>
      </template>
    </el-dialog>

    <!-- 辩论对话框 -->
    <el-dialog v-model="showDebateDialog" title="启动辩论" width="500px">
      <el-form label-width="80px">
        <el-form-item label="辩论主题">
          <el-input v-model="debateTopic" placeholder="输入辩论主题" />
        </el-form-item>
        <el-form-item label="参与角色">
          <el-select v-model="debateRoles" multiple placeholder="选择参与辩论的 AI" style="width: 100%">
            <el-option
              v-for="role in roles"
              :key="role.id"
              :label="role.name"
              :value="role.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDebateDialog = false">取消</el-button>
        <el-button type="primary" @click="startDebate" :disabled="debateRoles.length < 2">
          开始辩论
        </el-button>
      </template>
    </el-dialog>

    <!-- 统计对话框 -->
    <el-dialog v-model="showStatsDialog" title="聊天统计" width="400px">
      <div class="stats-content">
        <div class="stat-item">
          <span class="stat-label">总消息数</span>
          <span class="stat-value">{{ stats.totalMessages || 0 }}</span>
        </div>
        <div v-if="stats.roleStats" class="stat-breakdown">
          <h4>各角色发言数</h4>
          <div v-for="(count, roleId) in stats.roleStats" :key="roleId" class="stat-row">
            <span>{{ getSenderName(String(roleId)) }}</span>
            <span>{{ count }} 条</span>
          </div>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus, Close, ChatLineSquare, Download, ArrowDown,
  DataAnalysis, Delete, ChatDotRound, Promotion,
  UserFilled, Notebook
} from '@element-plus/icons-vue'
import MarkdownIt from 'markdown-it'
import {
  GetAIRoles, AddAIRole, RemoveAIRole, SendMessage,
  GetMessages, ClearChat, StartDebate, ExportChatJSON,
  ExportChatMarkdown, GetStats, CreateSession, GetSessions,
  DeleteSession, SwitchSession, GetActiveSessionID, QueryAI,
  GetSkills
} from '../wailsjs/go/main/App'

const md = new MarkdownIt()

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
  skillIds?: string[]
  isAgent?: boolean
  createdAt?: any
  updatedAt?: any
}

interface Skill {
  id: string
  name: string
  description: string
  category: string
  enabled: boolean
}

interface ChatMessage {
  id: string
  sessionId: string
  roleId: string
  content: string
  timestamp: string
  mentions: string[]
  isStreaming?: boolean
}

interface ChatSession {
  id: string
  name: string
  roleIds: string[]
  createdAt: any
  updatedAt: any
  messageCount: number
}

// 状态
const sidebarTab = ref('sessions')
const roles = ref<AIRole[]>([])
const sessions = ref<ChatSession[]>([])
const activeSessionId = ref('')
const messages = ref<ChatMessage[]>([])
const inputMessage = ref('')
const showAddRoleDialog = ref(false)
const showNewSessionDialog = ref(false)
const showDebateDialog = ref(false)
const showStatsDialog = ref(false)
const addingRole = ref(false)
const newSessionName = ref('')
const newSessionRoles = ref<string[]>([])
const debateTopic = ref('')
const debateRoles = ref<string[]>([])
const stats = ref<Record<string, any>>({})
const messagesContainer = ref<HTMLElement | null>(null)
const availableSkills = ref<Skill[]>([])

// @ 提及
const showMentions = ref(false)
const mentionOptions = ref<AIRole[]>([])
const mentionIndex = ref(0)
const mentionStart = ref(0)

// 新角色表单
const newRole = ref<Omit<AIRole, 'id' | 'createdAt' | 'updatedAt'>>({
  name: '', avatar: '', description: '', provider: 'openai',
  model: '', apiKey: '', baseUrl: '', systemPrompt: '', color: '#4361ee',
  skillIds: [], isAgent: false
})

const baseUrlPreset = ref('')
const baseUrlPlaceholder = computed(() => {
  switch (baseUrlPreset.value) {
    case 'oneapi': return '例如：https://your-api.com/v1'
    case 'custom': return '输入自定义 API 端点'
    default: return '留空使用官方默认端点'
  }
})
const endpointHint = computed(() => {
  if (!newRole.value.baseUrl) return '留空将使用官方默认端点'
  if (baseUrlPreset.value === 'oneapi') return 'One-API/New-API 格式：https://地址/v1'
  return '自定义端点将用于发送 API 请求'
})

const newSessionPlaceholder = computed(() => {
  return '例如：GPT 技术讨论、Claude 创意写作'
})

const activeSessionName = computed(() => {
  const s = sessions.value.find(s => s.id === activeSessionId.value)
  return s?.name || ''
})

// 方法
const getSenderName = (roleId: string): string => {
  if (roleId === 'user') return '我'
  const role = roles.value.find(r => r.id === roleId)
  return role ? role.name : roleId
}

const getSenderInitial = (roleId: string): string => {
  if (roleId === 'user') return 'U'
  const role = roles.value.find(r => r.id === roleId)
  return role ? role.name.charAt(0) : 'AI'
}

const getRoleColor = (roleId: string): string => {
  if (roleId === 'user') return '#4361ee'
  const role = roles.value.find(r => r.id === roleId)
  return role?.color || '#4361ee'
}

const formatTime = (timestamp: string): string => {
  if (!timestamp) return ''
  try {
    const date = new Date(timestamp)
    return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  } catch {
    return ''
  }
}

const renderMarkdown = (content: string): string => {
  return md.render(content)
}

const scrollToBottom = () => {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

// 角色
const addRole = async () => {
  if (!newRole.value.name || !newRole.value.apiKey) {
    ElMessage.warning('请填写名称和 API Key')
    return
  }
  addingRole.value = true
  try {
    await AddAIRole(newRole.value as any)
    ElMessage.success('角色添加成功')
    showAddRoleDialog.value = false
    newRole.value = { name: '', avatar: '', description: '', provider: 'openai', model: '', apiKey: '', baseUrl: '', systemPrompt: '', color: '#4361ee', skillIds: [], isAgent: false }
    baseUrlPreset.value = ''
    loadRoles()
  } catch (error) {
    ElMessage.error('添加失败：' + error)
  } finally {
    addingRole.value = false
  }
}

const removeRole = async (id: string) => {
  try {
    await ElMessageBox.confirm('确定删除此角色吗？', '确认', { type: 'warning' })
    await RemoveAIRole(id)
    ElMessage.success('角色已删除')
    loadRoles()
  } catch (error: any) {
    if (error !== 'cancel') ElMessage.error('删除失败：' + error)
  }
}

// 会话
const createNewSession = () => {
  newSessionName.value = ''
  newSessionRoles.value = []
  showNewSessionDialog.value = true
}

const confirmNewSession = async () => {
  try {
    const sess = await CreateSession(newSessionName.value, newSessionRoles.value)
    ElMessage.success('对话已创建')
    showNewSessionDialog.value = false
    loadSessions()
    activeSessionId.value = sess.id
    loadMessages()
  } catch (error) {
    ElMessage.error('创建失败：' + error)
  }
}

const switchSession = async (id: string) => {
  if (id === activeSessionId.value) return
  activeSessionId.value = id
  await SwitchSession(id)
  loadMessages()
}

const deleteSession = async (id: string) => {
  try {
    await ElMessageBox.confirm('确定删除此对话及其所有消息吗？', '确认', { type: 'warning' })
    await DeleteSession(id)
    ElMessage.success('对话已删除')
    if (activeSessionId.value === id) {
      activeSessionId.value = ''
    }
    loadSessions()
  } catch (error: any) {
    if (error !== 'cancel') ElMessage.error('删除失败：' + error)
  }
}

// 消息
const sendMessage = async () => {
  const content = inputMessage.value.trim()
  if (!content || !activeSessionId.value) return

  inputMessage.value = ''
  showMentions.value = false

  const userMsg: ChatMessage = {
    id: Date.now().toString(), sessionId: activeSessionId.value,
    roleId: 'user', content, timestamp: new Date().toISOString(), mentions: []
  }
  messages.value.push(userMsg)
  scrollToBottom()

  try {
    const mentionedRoleIds = await SendMessage(content)
    if (!mentionedRoleIds) return

    for (const roleId of mentionedRoleIds.split(',').filter(Boolean)) {
      const aiMsgId = (Date.now() + Math.random()).toString()
      messages.value.push({
        id: aiMsgId, sessionId: activeSessionId.value, roleId,
        content: '_正在思考..._', timestamp: new Date().toISOString(), mentions: [], isStreaming: true
      })
      scrollToBottom()

      try {
        const reply = await QueryAI(roleId)
        const idx = messages.value.findIndex(m => m.id === aiMsgId)
        if (idx !== -1) {
          messages.value[idx].content = reply
          messages.value[idx].isStreaming = false
        }
        scrollToBottom()
        // 刷新会话列表更新消息数
        loadSessions()
      } catch (error) {
        const idx = messages.value.findIndex(m => m.id === aiMsgId)
        if (idx !== -1) {
          messages.value[idx].content = `❌ 请求失败：${error}`
          messages.value[idx].isStreaming = false
        }
      }
    }
  } catch (error) {
    ElMessage.error('发送失败：' + error)
  }
}

// 辩论
const startDebate = async () => {
  if (debateRoles.value.length < 2) {
    ElMessage.warning('至少选择 2 个角色参与辩论')
    return
  }
  showDebateDialog.value = false

  messages.value.push({
    id: Date.now().toString(), sessionId: activeSessionId.value,
    roleId: 'user', content: `【辩论】${debateTopic.value}`,
    timestamp: new Date().toISOString(), mentions: debateRoles.value
  })
  scrollToBottom()

  try {
    const replies = await StartDebate(debateTopic.value, debateRoles.value)
    if (!replies) return
    for (let i = 0; i < debateRoles.value.length; i++) {
      messages.value.push({
        id: (Date.now() + i).toString(), sessionId: activeSessionId.value,
        roleId: debateRoles.value[i], content: replies[i] || '（暂无回复）',
        timestamp: new Date().toISOString(), mentions: []
      })
    }
    scrollToBottom()
    loadSessions()
  } catch (error) {
    ElMessage.error('辩论启动失败：' + error)
  }
  debateTopic.value = ''
  debateRoles.value = []
}

// 导出
const handleExport = async (command: string) => {
  try {
    const content = command === 'json' ? await ExportChatJSON() : await ExportChatMarkdown()
    const filename = `chat-export-${Date.now()}.${command === 'json' ? 'json' : 'md'}`
    const mimeType = command === 'json' ? 'application/json' : 'text/markdown'
    const blob = new Blob([content], { type: mimeType })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url; a.download = filename; a.click()
    URL.revokeObjectURL(url)
    ElMessage.success('导出成功')
  } catch (error) {
    ElMessage.error('导出失败：' + error)
  }
}

const showStats = async () => {
  try {
    stats.value = await GetStats()
    showStatsDialog.value = true
  } catch (error) {
    ElMessage.error('获取统计失败：' + error)
  }
}

const clearChat = async () => {
  try {
    await ElMessageBox.confirm('确定清空当前对话的所有消息吗？', '确认', { type: 'warning' })
    await ClearChat()
    messages.value = []
    ElMessage.success('已清空')
    loadSessions()
  } catch (error: any) {
    if (error !== 'cancel') ElMessage.error('清空失败：' + error)
  }
}

// @ 提及
const handleInput = () => {
  const cursorPos = (document.querySelector('.el-textarea__inner') as HTMLTextAreaElement)?.selectionStart || 0
  const text = inputMessage.value
  const atIndex = text.lastIndexOf('@', cursorPos - 1)
  if (atIndex === -1) { showMentions.value = false; return }
  const afterAt = text.slice(atIndex + 1, cursorPos)
  if (afterAt.includes(' ') || afterAt.includes('\n')) { showMentions.value = false; return }
  mentionOptions.value = roles.value.filter(r => r.name.toLowerCase().includes(afterAt.toLowerCase()))
  mentionIndex.value = 0; mentionStart.value = atIndex
  showMentions.value = mentionOptions.value.length > 0
}

const handleKeydown = (e: KeyboardEvent) => {
  if (!showMentions.value) return
  if (e.key === 'ArrowDown') { e.preventDefault(); mentionIndex.value = (mentionIndex.value + 1) % mentionOptions.value.length }
  else if (e.key === 'ArrowUp') { e.preventDefault(); mentionIndex.value = (mentionIndex.value - 1 + mentionOptions.value.length) % mentionOptions.value.length }
  else if (e.key === 'Enter' && !e.ctrlKey) { e.preventDefault(); selectMention(mentionOptions.value[mentionIndex.value]) }
  else if (e.key === 'Escape') { showMentions.value = false }
}

const selectMention = (role: AIRole) => {
  const text = inputMessage.value
  const sel = (document.querySelector('.el-textarea__inner') as HTMLTextAreaElement)?.selectionStart || mentionStart.value + 1
  const before = text.slice(0, mentionStart.value)
  const after = text.slice(sel)
  inputMessage.value = before + '@' + role.name + ' ' + after
  showMentions.value = false
  nextTick(() => {
    const ta = document.querySelector('.el-textarea__inner') as HTMLTextAreaElement
    if (ta) { const pos = before.length + role.name.length + 2; ta.setSelectionRange(pos, pos); ta.focus() }
  })
}

const handleBaseUrlPreset = (val: string) => {
  newRole.value.baseUrl = ''
}

// 加载
const loadRoles = async () => {
  try { roles.value = await GetAIRoles() } catch (error) { console.error('加载角色失败：', error) }
}

const loadSkills = async () => {
  try { availableSkills.value = await GetSkills() } catch (error) { console.error('加载技能失败：', error) }
}

const loadSessions = async () => {
  try { sessions.value = await GetSessions() } catch (error) { console.error('加载会话失败：', error) }
}

const loadMessages = async () => {
  try {
    messages.value = await GetMessages(200)
    scrollToBottom()
  } catch (error) { console.error('加载消息失败：', error) }
}

const loadActiveSession = async () => {
  try {
    const id = await GetActiveSessionID()
    if (id) activeSessionId.value = id
  } catch {}
}

onMounted(async () => {
  await loadRoles()
  await loadSkills()
  await loadSessions()
  await loadActiveSession()
  if (activeSessionId.value) {
    await loadMessages()
  } else if (sessions.value.length > 0) {
    activeSessionId.value = sessions.value[0].id
    await loadMessages()
  }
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

.sidebar-tabs {
  display: flex;
  border-bottom: 1px solid var(--border-color);
}

.tab {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 14px 0;
  cursor: pointer;
  color: var(--text-secondary);
  font-size: 14px;
  transition: all 0.2s;
  border-bottom: 2px solid transparent;
}

.tab:hover {
  color: var(--text-primary);
  background-color: rgba(255,255,255,0.05);
}

.tab.active {
  color: var(--accent-color);
  border-bottom-color: var(--accent-color);
}

.session-section, .role-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px;
  border-bottom: 1px solid var(--border-color);
  font-weight: 600;
  font-size: 14px;
}

.session-list, .role-list {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.session-item {
  display: flex;
  align-items: center;
  padding: 12px;
  margin-bottom: 6px;
  background-color: var(--bg-tertiary);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.session-item:hover {
  background-color: rgba(67, 97, 238, 0.15);
}

.session-item:hover .session-delete {
  opacity: 1;
}

.session-item.active {
  background-color: rgba(67, 97, 238, 0.25);
  border: 1px solid var(--accent-color);
}

.session-info {
  flex: 1;
  min-width: 0;
}

.session-name {
  font-weight: 500;
  margin-bottom: 2px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.session-meta {
  font-size: 12px;
  color: var(--text-secondary);
}

.session-delete {
  opacity: 0;
  transition: opacity 0.2s;
}

.role-item {
  display: flex;
  align-items: center;
  padding: 12px;
  margin-bottom: 6px;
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
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
  font-size: 18px;
  margin-right: 12px;
  color: white;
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

.sidebar-footer {
  padding: 15px;
  border-top: 1px solid var(--border-color);
}

.full-width {
  width: 100%;
}

.empty-hint {
  text-align: center;
  color: var(--text-secondary);
  font-size: 13px;
  padding: 30px 0;
  opacity: 0.6;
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

.header-actions {
  display: flex;
  gap: 10px;
}

.messages-container {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
}

.message {
  display: flex;
  margin-bottom: 20px;
  gap: 12px;
}

.user-message {
  flex-direction: row-reverse;
}

.message-avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
  font-size: 14px;
  color: white;
  flex-shrink: 0;
}

.message-body {
  max-width: 70%;
}

.message-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 4px;
  font-size: 12px;
  gap: 12px;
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
  word-break: break-word;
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
  margin: 8px 0;
}

.message-content :deep(code) {
  font-family: 'Fira Code', 'Consolas', monospace;
  font-size: 14px;
}

.message-content :deep(p) { margin: 8px 0; }
.message-content :deep(ul), .message-content :deep(ol) { padding-left: 20px; margin: 8px 0; }
.message-content :deep(blockquote) {
  border-left: 3px solid var(--accent-color);
  padding-left: 12px;
  color: var(--text-secondary);
  margin: 8px 0;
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
  position: relative;
}

.mention-container {
  position: absolute;
  bottom: 100%;
  left: 20px;
  right: 20px;
  background-color: var(--bg-tertiary);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  max-height: 200px;
  overflow-y: auto;
  z-index: 100;
}

.mention-option {
  display: flex;
  align-items: center;
  padding: 10px 15px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.mention-option:hover, .mention-option.active {
  background-color: var(--accent-color);
  color: white;
}

.mention-avatar {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  margin-right: 10px;
  color: white;
}

.input-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 10px;
}

.hint-text, .endpoint-hint {
  font-size: 12px;
  color: var(--text-secondary);
}

.endpoint-hint {
  margin-top: 4px;
  opacity: 0.8;
}

.stats-content { padding: 10px 0; }

.stat-item {
  display: flex;
  justify-content: space-between;
  padding: 12px 0;
  border-bottom: 1px solid var(--border-color);
}

.stat-label { color: var(--text-secondary); }
.stat-value { font-weight: 600; color: var(--accent-color); }

.stat-breakdown { margin-top: 15px; }
.stat-breakdown h4 { margin-bottom: 10px; color: var(--text-primary); }

.stat-row {
  display: flex;
  justify-content: space-between;
  padding: 8px 0;
  color: var(--text-secondary);
}
</style>
