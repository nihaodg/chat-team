<template>
  <div class="app-container">
    <!-- 侧边栏 -->
    <aside class="sidebar">
      <div class="sidebar-header">
        <span>AI Chat</span>
      </div>
      <div class="role-section">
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
            :class="{ active: selectedRole === role.id }"
            :style="{ borderLeftColor: role.color || '#4361ee' }"
            @click="selectedRole = role.id"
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
              @click.stop="removeRole(role.id)"
              class="role-delete"
            >
              <el-icon><Close /></el-icon>
            </el-button>
          </div>
          <div v-if="roles.length === 0" class="empty-hint">
            点击 + 添加 AI 角色
          </div>
        </div>
      </div>
    </aside>

    <!-- 主聊天区域 -->
    <main class="chat-area">
      <header class="chat-header">
        <div class="header-title">
          {{ currentRole ? currentRole.name : '选择 AI 角色开始对话' }}
        </div>
        <div class="header-actions">
          <el-button @click="clearChat" size="small">清空对话</el-button>
        </div>
      </header>

      <div class="messages" ref="messagesContainer">
        <div v-for="msg in messages" :key="msg.id" class="message" :class="{ user: msg.roleId === 'user' }">
          <div class="message-avatar" :style="{ backgroundColor: getRoleColor(msg.roleId) }">
            {{ getRoleName(msg.roleId).charAt(0) }}
          </div>
          <div class="message-content">
            <div class="message-role">{{ getRoleName(msg.roleId) }}</div>
            <div class="message-text" v-html="formatContent(msg.content)"></div>
          </div>
        </div>
        <div v-if="messages.length === 0" class="welcome">
          <p>欢迎使用 AI Chat</p>
          <p>请先添加一个 AI 角色，然后开始对话</p>
        </div>
      </div>

      <div class="input-area">
        <textarea
          v-model="inputContent"
          placeholder="输入消息... (Ctrl+Enter 发送)"
          @keydown.ctrl.enter="sendMessage"
          :disabled="!selectedRole || isLoading"
        ></textarea>
        <el-button type="primary" @click="sendMessage" :disabled="!inputContent.trim() || !selectedRole || isLoading">
          {{ isLoading ? '发送中...' : '发送' }}
        </el-button>
      </div>
    </main>

    <!-- 添加角色对话框 -->
    <el-dialog v-model="showAddRoleDialog" title="添加 AI 角色" width="500px">
      <el-form :model="newRole" label-width="80px">
        <el-form-item label="名称">
          <el-input v-model="newRole.name" placeholder="助手、翻译官等" />
        </el-form-item>
        <el-form-item label="提供商">
          <el-select v-model="newRole.provider" style="width: 100%">
            <el-option label="OpenAI" value="openai" />
            <el-option label="Claude" value="claude" />
            <el-option label="Gemini" value="gemini" />
          </el-select>
        </el-form-item>
        <el-form-item label="模型">
          <el-input v-model="newRole.model" placeholder="gpt-4o-mini" />
        </el-form-item>
        <el-form-item label="API Key">
          <el-input v-model="newRole.apiKey" placeholder="sk-..." />
        </el-form-item>
        <el-form-item label="Base URL">
          <el-input v-model="newRole.baseUrl" placeholder="可选，代理地址" />
        </el-form-item>
        <el-form-item label="系统提示词">
          <el-input v-model="newRole.systemPrompt" type="textarea" :rows="3" placeholder="可选" />
        </el-form-item>
        <el-form-item label="颜色">
          <el-color-picker v-model="newRole.color" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddRoleDialog = false">取消</el-button>
        <el-button type="primary" @click="addRole">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick, computed } from 'vue'
import { ElMessage } from 'element-plus'
import {
  AddAIRole,
  ClearChat,
  GetAIRoles,
  GetMessages,
  QueryAI,
  RemoveAIRole,
  SendMessage,
} from '../wailsjs/go/main/App'
import MarkdownIt from 'markdown-it'

const md = new MarkdownIt()

interface AIRole {
  id: string
  name: string
  avatar: string
  description: string
  provider: string
  model: string
  apiKey: string
  baseUrl: string
  systemPrompt: string
  color: string
  createdAt?: string
  updatedAt?: string
}

interface ChatMessage {
  id: string
  roleId: string
  content: string
  timestamp?: string
}

const roles = ref<AIRole[]>([])
const messages = ref<ChatMessage[]>([])
const selectedRole = ref('')
const inputContent = ref('')
const isLoading = ref(false)
const showAddRoleDialog = ref(false)
const messagesContainer = ref<HTMLElement | null>(null)

const newRole = ref<Partial<AIRole>>({
  name: '',
  provider: 'openai',
  model: 'gpt-4o-mini',
  apiKey: '',
  baseUrl: '',
  systemPrompt: '',
  color: '#4361ee'
})

const currentRole = computed(() => roles.value.find(r => r.id === selectedRole.value))

const getRoleName = (roleId: string): string => {
  if (roleId === 'user') return 'You'
  const role = roles.value.find(r => r.id === roleId)
  return role ? role.name : 'AI'
}

const getRoleColor = (roleId: string): string => {
  if (roleId === 'user') return '#6366f1'
  const role = roles.value.find(r => r.id === roleId)
  return role ? (role.color || '#4361ee') : '#4361ee'
}

const formatContent = (content: string): string => {
  return md.render(content)
}

const scrollToBottom = () => {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

const loadRoles = async () => {
  try { roles.value = await GetAIRoles() } catch (error) { console.error('加载角色失败：', error) }
}

const loadMessages = async () => {
  try { messages.value = await GetMessages() } catch (error) { console.error('加载消息失败：', error) }
  scrollToBottom()
}

const addRole = async () => {
  if (!newRole.value.name || !newRole.value.apiKey) {
    ElMessage.warning('请填写名称和 API Key')
    return
  }
  try {
    await AddAIRole({
      id: '',
      name: newRole.value.name || '',
      avatar: '',
      description: '',
      provider: newRole.value.provider || 'openai',
      model: newRole.value.model || 'gpt-4o-mini',
      apiKey: newRole.value.apiKey || '',
      baseUrl: newRole.value.baseUrl || '',
      systemPrompt: newRole.value.systemPrompt || '',
      color: newRole.value.color || '#4361ee',
      createdAt: '',
      updatedAt: ''
    } as any)
    ElMessage.success('角色添加成功')
    showAddRoleDialog.value = false
    newRole.value = { name: '', provider: 'openai', model: 'gpt-4o-mini', apiKey: '', baseUrl: '', systemPrompt: '', color: '#4361ee' }
    await loadRoles()
    if (roles.value.length > 0 && !selectedRole.value) {
      selectedRole.value = roles.value[0].id
    }
  } catch (error) { ElMessage.error('添加失败：' + error) }
}

const removeRole = async (id: string) => {
  try {
    await RemoveAIRole(id)
    ElMessage.success('角色已删除')
    if (selectedRole.value === id) {
      selectedRole.value = roles.value.length > 1 ? roles.value[0].id : ''
    }
    await loadRoles()
  } catch (error) { ElMessage.error('删除失败：' + error) }
}

const sendMessage = async () => {
  const content = inputContent.value.trim()
  if (!content || !selectedRole.value || isLoading.value) return

  isLoading.value = true
  messages.value.push({ id: Date.now().toString(), roleId: 'user', content, timestamp: new Date().toISOString() })
  inputContent.value = ''
  scrollToBottom()

  try {
    await SendMessage(selectedRole.value, content)
    const aiMsgId = (Date.now() + 1).toString()
    messages.value.push({ id: aiMsgId, roleId: selectedRole.value, content: '_正在思考..._', timestamp: new Date().toISOString() })
    scrollToBottom()

    const reply = await QueryAI(selectedRole.value)
    const idx = messages.value.findIndex(m => m.id === aiMsgId)
    if (idx !== -1) {
      messages.value[idx].content = reply
    }
    scrollToBottom()
  } catch (error) {
    messages.value.push({ id: Date.now().toString(), roleId: selectedRole.value, content: `错误：${error}`, timestamp: new Date().toISOString() })
  } finally {
    isLoading.value = false
  }
}

const clearChat = async () => {
  try { await ClearChat(); messages.value = []; ElMessage.success('对话已清空') } catch (error) { ElMessage.error('清空失败：' + error) }
}

onMounted(async () => {
  await loadRoles()
  await loadMessages()
  if (roles.value.length > 0 && !selectedRole.value) {
    selectedRole.value = roles.value[0].id
  }
})
</script>

<style scoped>
.app-container {
  display: flex;
  height: 100vh;
  background: #1a1a2e;
  color: #eee;
}

.sidebar {
  width: 260px;
  background: #16213e;
  border-right: 1px solid #0f3460;
  display: flex;
  flex-direction: column;
}

.sidebar-header {
  padding: 16px;
  font-size: 18px;
  font-weight: bold;
  border-bottom: 1px solid #0f3460;
}

.role-section {
  flex: 1;
  overflow-y: auto;
  padding: 12px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.role-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.role-item {
  display: flex;
  align-items: center;
  padding: 10px;
  background: #1a1a2e;
  border-radius: 8px;
  border-left: 3px solid #4361ee;
  cursor: pointer;
  transition: all 0.2s;
}

.role-item:hover { background: #0f3460; }
.role-item.active { background: #0f3460; border-left-width: 5px; }

.role-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
  flex-shrink: 0;
}

.role-info {
  flex: 1;
  margin: 0 10px;
  min-width: 0;
}

.role-name {
  font-weight: bold;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.role-desc {
  font-size: 12px;
  color: #888;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.role-delete { opacity: 0; transition: opacity 0.2s; }
.role-item:hover .role-delete { opacity: 1; }

.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.chat-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 20px;
  background: #16213e;
  border-bottom: 1px solid #0f3460;
}

.header-title { font-weight: bold; }

.messages {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.message {
  display: flex;
  gap: 12px;
}

.message.user { flex-direction: row-reverse; }

.message-avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
  flex-shrink: 0;
}

.message-content {
  max-width: 70%;
  background: #16213e;
  padding: 12px 16px;
  border-radius: 12px;
}

.message.user .message-content {
  background: #4361ee;
}

.message-role {
  font-size: 12px;
  font-weight: bold;
  margin-bottom: 4px;
  opacity: 0.7;
}

.message-text { white-space: pre-wrap; }
.message-text :deep(code) { background: rgba(0,0,0,0.3); padding: 2px 6px; border-radius: 4px; }
.message-text :deep(pre) { background: rgba(0,0,0,0.3); padding: 12px; border-radius: 8px; overflow-x: auto; }
.message-text :deep(pre code) { background: transparent; padding: 0; }

.input-area {
  display: flex;
  gap: 12px;
  padding: 16px 20px;
  background: #16213e;
  border-top: 1px solid #0f3460;
}

.input-area textarea {
  flex: 1;
  background: #1a1a2e;
  border: 1px solid #0f3460;
  color: #eee;
  border-radius: 8px;
  padding: 12px;
  resize: none;
  font-size: 14px;
  min-height: 60px;
  max-height: 150px;
}

.input-area textarea:focus { outline: none; border-color: #4361ee; }
.input-area textarea:disabled { opacity: 0.5; }

.welcome {
  text-align: center;
  color: #888;
  margin-top: 100px;
}

.welcome p { margin: 8px 0; }
.empty-hint { text-align: center; color: #888; padding: 20px; }

::-webkit-scrollbar { width: 6px; }
::-webkit-scrollbar-track { background: transparent; }
::-webkit-scrollbar-thumb { background: #0f3460; border-radius: 3px; }
::-webkit-scrollbar-thumb:hover { background: #16213e; }
</style>
