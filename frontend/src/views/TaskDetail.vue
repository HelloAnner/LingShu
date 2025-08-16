<template>
  <div class="task-detail-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <div class="header-left">
          <el-button text @click="$router.back()">
            <el-icon><ArrowLeft /></el-icon>
            返回
          </el-button>
          <div class="task-title">
            <h1>{{ task?.name || '加载中...' }}</h1>
            <el-tag
              v-if="task"
              :type="task.status === 'active' ? 'success' : 'info'"
              size="large"
            >
              {{ task.status === 'active' ? '活跃' : '暂停' }}
            </el-tag>
          </div>
        </div>
        <div class="header-right" v-if="task">
          <el-button
            :type="task.status === 'active' ? 'warning' : 'success'"
            @click="toggleTaskStatus"
            :loading="taskStore.loading"
          >
            <el-icon><VideoPlay v-if="task.status === 'inactive'" /><VideoPause v-else /></el-icon>
            {{ task.status === 'active' ? '暂停任务' : '启动任务' }}
          </el-button>
          <el-button
            type="primary"
            @click="$router.push(`/dashboard/tasks/${task.id}/edit`)"
          >
            <el-icon><Edit /></el-icon>
            编辑任务
          </el-button>
          <el-dropdown @command="handleCommand">
            <el-button>
              <el-icon><MoreFilled /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="run">
                  <el-icon><VideoPlay /></el-icon>
                  立即执行
                </el-dropdown-item>
                <el-dropdown-item command="duplicate">
                  <el-icon><CopyDocument /></el-icon>
                  复制任务
                </el-dropdown-item>
                <el-dropdown-item command="delete" divided>
                  <el-icon><Delete /></el-icon>
                  删除任务
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>
    </div>

    <!-- 加载状态 -->
    <div v-if="taskStore.loading && !task" class="loading-container">
      <el-skeleton :rows="8" animated />
    </div>

    <!-- 任务详情 -->
    <div v-else-if="task" class="task-content">
      <!-- 基本信息 -->
      <div class="info-section">
        <div class="section-header">
          <h2>基本信息</h2>
        </div>
        <div class="info-grid">
          <div class="info-item">
            <span class="info-label">任务名称</span>
            <span class="info-value">{{ task.name }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">任务状态</span>
            <el-tag :type="task.status === 'active' ? 'success' : 'info'">
              {{ task.status === 'active' ? '活跃' : '暂停' }}
            </el-tag>
          </div>
          <div class="info-item">
            <span class="info-label">创建时间</span>
            <span class="info-value">{{ formatTime(task.created_at) }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">更新时间</span>
            <span class="info-value">{{ formatTime(task.updated_at) }}</span>
          </div>
          <div class="info-item full-width" v-if="task.description">
            <span class="info-label">任务描述</span>
            <span class="info-value">{{ task.description }}</span>
          </div>
        </div>
      </div>

      <!-- 配置信息 -->
      <div class="config-section" v-if="task.configuration">
        <div class="section-header">
          <h2>配置信息</h2>
        </div>
        
        <!-- 信息获取配置 -->
        <div class="config-group">
          <h3>信息获取</h3>
          <div class="config-grid">
            <div class="config-item">
              <span class="config-label">RSS源</span>
              <span class="config-value">{{ task.configuration.rss_url || '未配置' }}</span>
            </div>
            <div class="config-item">
              <span class="config-label">获取数量</span>
              <span class="config-value">{{ task.configuration.max_items || 10 }} 条</span>
            </div>
            <div class="config-item" v-if="task.configuration.filter_keywords">
              <span class="config-label">筛选关键词</span>
              <div class="keywords">
                <el-tag
                  v-for="keyword in task.configuration.filter_keywords"
                  :key="keyword"
                  size="small"
                  type="success"
                >
                  {{ keyword }}
                </el-tag>
              </div>
            </div>
            <div class="config-item" v-if="task.configuration.exclude_keywords">
              <span class="config-label">排除关键词</span>
              <div class="keywords">
                <el-tag
                  v-for="keyword in task.configuration.exclude_keywords"
                  :key="keyword"
                  size="small"
                  type="danger"
                >
                  {{ keyword }}
                </el-tag>
              </div>
            </div>
          </div>
        </div>

        <!-- LLM配置 -->
        <div class="config-group">
          <h3>内容处理</h3>
          <div class="config-grid">
            <div class="config-item">
              <span class="config-label">LLM模型</span>
              <span class="config-value">{{ task.configuration.llm_model || '未配置' }}</span>
            </div>
            <div class="config-item">
              <span class="config-label">温度参数</span>
              <span class="config-value">{{ task.configuration.llm_temperature || 0.7 }}</span>
            </div>
            <div class="config-item full-width" v-if="task.configuration.llm_prompt">
              <span class="config-label">处理提示词</span>
              <div class="prompt-content">
                <pre>{{ task.configuration.llm_prompt }}</pre>
              </div>
            </div>
          </div>
        </div>

        <!-- 输出配置 -->
        <div class="config-group">
          <h3>输出发布</h3>
          <div class="config-grid">
            <div class="config-item">
              <span class="config-label">输出格式</span>
              <el-tag>{{ task.configuration.output_format || 'markdown' }}</el-tag>
            </div>
            <div class="config-item">
              <span class="config-label">发布方式</span>
              <div class="publish-methods">
                <el-tag
                  v-for="method in task.configuration.publish_methods || ['file']"
                  :key="method"
                  size="small"
                >
                  {{ getPublishMethodName(method) }}
                </el-tag>
              </div>
            </div>
          </div>
        </div>

        <!-- 调度配置 -->
        <div class="config-group">
          <h3>调度设置</h3>
          <div class="config-grid">
            <div class="config-item">
              <span class="config-label">调度类型</span>
              <span class="config-value">{{ task.configuration.schedule_type === 'interval' ? '间隔执行' : 'Cron表达式' }}</span>
            </div>
            <div class="config-item">
              <span class="config-label">调度值</span>
              <span class="config-value">
                {{ task.configuration.schedule_type === 'interval' 
                  ? `每 ${task.configuration.schedule_value} 分钟` 
                  : task.configuration.schedule_value }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- 执行历史 -->
      <div class="history-section">
        <div class="section-header">
          <h2>执行历史</h2>
          <el-button
            :icon="Refresh"
            @click="loadTaskRuns"
            :loading="taskStore.loading"
          >
            刷新
          </el-button>
        </div>
        
        <div v-if="taskStore.loading && taskRuns.length === 0" class="loading-container">
          <el-skeleton :rows="3" animated />
        </div>
        
        <div v-else-if="taskRuns.length === 0" class="empty-state">
          <el-empty description="暂无执行记录" />
        </div>
        
        <div v-else class="runs-list">
          <div
            v-for="run in taskRuns"
            :key="run.id"
            class="run-item"
          >
            <div class="run-header">
              <div class="run-status">
                <el-tag
                  :type="run.status === 'success' ? 'success' : run.status === 'failed' ? 'danger' : 'warning'"
                  size="small"
                >
                  {{ getRunStatusName(run.status) }}
                </el-tag>
                <span class="run-time">{{ formatTime(run.created_at) }}</span>
              </div>
              <div class="run-duration" v-if="run.duration">
                耗时: {{ run.duration }}ms
              </div>
            </div>
            
            <div class="run-content" v-if="run.error_message || run.output">
              <div v-if="run.error_message" class="error-message">
                <h4>错误信息</h4>
                <pre>{{ run.error_message }}</pre>
              </div>
              <div v-if="run.output" class="run-output">
                <h4>输出内容</h4>
                <div class="output-content">
                  {{ run.output.substring(0, 200) }}
                  <span v-if="run.output.length > 200">...</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 错误状态 -->
    <div v-else class="error-state">
      <el-result
        icon="error"
        title="加载失败"
        sub-title="无法加载任务详情"
      >
        <template #extra>
          <el-button type="primary" @click="loadTask">
            重新加载
          </el-button>
        </template>
      </el-result>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft,
  Edit,
  VideoPlay,
  VideoPause,
  MoreFilled,
  CopyDocument,
  Delete,
  Refresh
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useTaskStore } from '@/stores/task'
import dayjs from 'dayjs'
import relativeTime from 'dayjs/plugin/relativeTime'
import 'dayjs/locale/zh-cn'

dayjs.extend(relativeTime)
dayjs.locale('zh-cn')

const route = useRoute()
const router = useRouter()
const taskStore = useTaskStore()

const taskId = route.params.id
const task = computed(() => taskStore.currentTask)
const taskRuns = computed(() => taskStore.taskRuns)

// 格式化时间
const formatTime = (time) => {
  return dayjs(time).format('YYYY-MM-DD HH:mm:ss')
}

// 获取发布方式名称
const getPublishMethodName = (method) => {
  const names = {
    email: '邮件发送',
    webhook: 'Webhook',
    file: '文件保存'
  }
  return names[method] || method
}

// 获取运行状态名称
const getRunStatusName = (status) => {
  const names = {
    success: '成功',
    failed: '失败',
    running: '运行中'
  }
  return names[status] || status
}

// 加载任务详情
const loadTask = async () => {
  try {
    await taskStore.fetchTask(taskId)
  } catch (error) {
    console.error('Failed to load task:', error)
    ElMessage.error('加载任务详情失败')
  }
}

// 加载任务运行历史
const loadTaskRuns = async () => {
  try {
    await taskStore.fetchTaskRuns(taskId)
  } catch (error) {
    console.error('Failed to load task runs:', error)
    ElMessage.error('加载执行历史失败')
  }
}

// 切换任务状态
const toggleTaskStatus = async () => {
  if (!task.value) return
  
  try {
    const newStatus = task.value.status === 'active' ? 'inactive' : 'active'
    await taskStore.toggleTaskStatus(task.value.id, newStatus)
    ElMessage.success(`任务已${newStatus === 'active' ? '启动' : '暂停'}`)
  } catch (error) {
    console.error('Failed to toggle task status:', error)
    ElMessage.error('操作失败')
  }
}

// 处理下拉菜单命令
const handleCommand = async (command) => {
  if (!task.value) return
  
  switch (command) {
    case 'run':
      await runTask()
      break
    case 'duplicate':
      await duplicateTask()
      break
    case 'delete':
      await deleteTask()
      break
  }
}

// 立即执行任务
const runTask = async () => {
  try {
    // 这里需要后端提供立即执行任务的API
    ElMessage.info('立即执行功能开发中...')
  } catch (error) {
    console.error('Failed to run task:', error)
    ElMessage.error('执行任务失败')
  }
}

// 复制任务
const duplicateTask = async () => {
  try {
    // 这里需要实现任务复制逻辑
    ElMessage.info('任务复制功能开发中...')
  } catch (error) {
    console.error('Failed to duplicate task:', error)
    ElMessage.error('复制任务失败')
  }
}

// 删除任务
const deleteTask = async () => {
  if (!task.value) return
  
  try {
    await ElMessageBox.confirm(
      `确定要删除任务 "${task.value.name}" 吗？此操作不可恢复。`,
      '确认删除',
      {
        confirmButtonText: '删除',
        cancelButtonText: '取消',
        type: 'warning',
        confirmButtonClass: 'el-button--danger'
      }
    )
    
    await taskStore.deleteTask(task.value.id)
    ElMessage.success('任务已删除')
    router.push('/dashboard/tasks')
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Failed to delete task:', error)
      ElMessage.error('删除失败')
    }
  }
}

onMounted(() => {
  loadTask()
  loadTaskRuns()
})
</script>

<style scoped>
.task-detail-page {
  padding: 24px;
  max-width: 1200px;
  margin: 0 auto;
}

.page-header {
  margin-bottom: 32px;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.task-title {
  display: flex;
  align-items: center;
  gap: 12px;
}

.task-title h1 {
  font-size: 28px;
  font-weight: 600;
  color: #2c3e50;
  margin: 0;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.loading-container {
  background: white;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  margin-bottom: 24px;
}

.task-content {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.info-section,
.config-section,
.history-section {
  background: white;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 12px;
  border-bottom: 1px solid #f0f0f0;
}

.section-header h2 {
  font-size: 20px;
  font-weight: 600;
  color: #2c3e50;
  margin: 0;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}

.info-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
}

.info-item.full-width {
  grid-column: 1 / -1;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
}

.info-label {
  font-weight: 500;
  color: #7f8c8d;
  min-width: 80px;
}

.info-value {
  color: #2c3e50;
  text-align: right;
  word-break: break-all;
}

.config-group {
  margin-bottom: 32px;
}

.config-group:last-child {
  margin-bottom: 0;
}

.config-group h3 {
  font-size: 16px;
  font-weight: 600;
  color: #2c3e50;
  margin: 0 0 16px 0;
  padding-bottom: 8px;
  border-bottom: 1px solid #f8f9fa;
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}

.config-item {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 8px 0;
}

.config-item.full-width {
  grid-column: 1 / -1;
  flex-direction: column;
  gap: 8px;
}

.config-label {
  font-weight: 500;
  color: #7f8c8d;
  min-width: 100px;
}

.config-value {
  color: #2c3e50;
  text-align: right;
}

.keywords,
.publish-methods {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.prompt-content {
  width: 100%;
  background: #f8f9fa;
  border-radius: 6px;
  padding: 12px;
  border: 1px solid #e9ecef;
}

.prompt-content pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-size: 14px;
  line-height: 1.5;
  color: #2c3e50;
}

.empty-state {
  padding: 40px 0;
  text-align: center;
}

.runs-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.run-item {
  border: 1px solid #e1e8ed;
  border-radius: 8px;
  padding: 16px;
  transition: border-color 0.2s;
}

.run-item:hover {
  border-color: #667eea;
}

.run-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.run-status {
  display: flex;
  align-items: center;
  gap: 12px;
}

.run-time {
  font-size: 14px;
  color: #7f8c8d;
}

.run-duration {
  font-size: 12px;
  color: #95a5a6;
}

.run-content {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.error-message,
.run-output {
  background: #f8f9fa;
  border-radius: 6px;
  padding: 12px;
  border-left: 4px solid #e74c3c;
}

.run-output {
  border-left-color: #27ae60;
}

.error-message h4,
.run-output h4 {
  margin: 0 0 8px 0;
  font-size: 14px;
  font-weight: 600;
  color: #2c3e50;
}

.error-message pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-size: 12px;
  color: #e74c3c;
}

.output-content {
  font-size: 14px;
  line-height: 1.5;
  color: #2c3e50;
}

.error-state {
  background: white;
  border-radius: 12px;
  padding: 60px 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  text-align: center;
}

@media (max-width: 768px) {
  .task-detail-page {
    padding: 16px;
  }
  
  .header-content {
    flex-direction: column;
    align-items: flex-start;
    gap: 16px;
  }
  
  .header-right {
    width: 100%;
    justify-content: flex-end;
  }
  
  .info-grid,
  .config-grid {
    grid-template-columns: 1fr;
  }
  
  .info-item,
  .config-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
  }
  
  .info-value,
  .config-value {
    text-align: left;
  }
  
  .run-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
}
</style>