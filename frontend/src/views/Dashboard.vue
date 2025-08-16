<template>
  <div class="dashboard">
    <!-- 页面头部 -->
    <div class="dashboard-header">
      <div class="header-content">
        <div class="header-left">
          <h1>仪表盘</h1>
          <p>欢迎回来，{{ authStore.user?.username }}！</p>
        </div>
        <div class="header-right">
          <el-button type="primary" @click="$router.push('/dashboard/tasks/create')">
          <el-icon><Plus /></el-icon>
          创建任务
        </el-button>
          <el-dropdown @command="handleCommand">
            <el-button circle>
              <el-icon><User /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="logout">
                  <el-icon><SwitchButton /></el-icon>
                  退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>
    </div>

    <!-- 统计卡片 -->
    <div class="stats-grid">
      <div class="stat-card">
        <div class="stat-icon total">
          <el-icon><Document /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.totalTasks }}</div>
          <div class="stat-label">总任务数</div>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon active">
          <el-icon><VideoPlay /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.activeTasks }}</div>
          <div class="stat-label">活跃任务</div>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon success">
          <el-icon><CircleCheck /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.successfulRuns }}</div>
          <div class="stat-label">成功执行</div>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon error">
          <el-icon><CircleClose /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.failedRuns }}</div>
          <div class="stat-label">执行失败</div>
        </div>
      </div>
    </div>

    <!-- 最近任务 -->
    <div class="recent-tasks">
      <div class="section-header">
        <h2>最近任务</h2>
        <el-button text @click="$router.push('/dashboard/tasks')">
            查看全部
            <el-icon><ArrowRight /></el-icon>
          </el-button>
      </div>
      
      <div v-if="taskStore.loading" class="loading-container">
        <el-skeleton :rows="3" animated />
      </div>
      
      <div v-else-if="recentTasks.length === 0" class="empty-state">
        <el-empty description="暂无任务">
          <el-button type="primary" @click="$router.push('/dashboard/tasks/create')">
            创建第一个任务
          </el-button>
        </el-empty>
      </div>
      
      <div v-else class="task-list">
        <div
          v-for="task in recentTasks"
          :key="task.id"
          class="task-item"
          @click="$router.push(`/dashboard/tasks/${task.id}`)"
        >
          <div class="task-info">
            <div class="task-name">{{ task.name }}</div>
            <div class="task-description">{{ task.description || '暂无描述' }}</div>
          </div>
          <div class="task-meta">
            <el-tag
              :type="task.status === 'active' ? 'success' : 'info'"
              size="small"
            >
              {{ task.status === 'active' ? '活跃' : '暂停' }}
            </el-tag>
            <span class="task-time">
              {{ formatTime(task.updated_at) }}
            </span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  Plus,
  User,
  SwitchButton,
  Document,
  VideoPlay,
  CircleCheck,
  CircleClose,
  ArrowRight
} from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { useTaskStore } from '@/stores/task'
import dayjs from 'dayjs'
import relativeTime from 'dayjs/plugin/relativeTime'
import 'dayjs/locale/zh-cn'

dayjs.extend(relativeTime)
dayjs.locale('zh-cn')

const router = useRouter()
const authStore = useAuthStore()
const taskStore = useTaskStore()

// 统计数据
const stats = ref({
  totalTasks: 0,
  activeTasks: 0,
  successfulRuns: 0,
  failedRuns: 0
})

// 最近任务（取前5个）
const recentTasks = computed(() => {
  return taskStore.tasks.slice(0, 5)
})

// 格式化时间
const formatTime = (time) => {
  return dayjs(time).fromNow()
}

// 处理下拉菜单命令
const handleCommand = (command) => {
  if (command === 'logout') {
    authStore.logout()
    router.push('/login')
    ElMessage.success('已退出登录')
  }
}

// 加载数据
const loadData = async () => {
  try {
    await taskStore.fetchTasks()
    
    // 计算统计数据
    const tasks = taskStore.tasks
    stats.value.totalTasks = tasks.length
    stats.value.activeTasks = tasks.filter(task => task.status === 'active').length
    
    // 这里可以添加获取运行统计的API调用
    // 暂时使用模拟数据
    stats.value.successfulRuns = Math.floor(Math.random() * 100)
    stats.value.failedRuns = Math.floor(Math.random() * 20)
  } catch (error) {
    console.error('Failed to load dashboard data:', error)
    ElMessage.error('加载数据失败')
  }
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.dashboard {
  padding: 24px;
  max-width: 1200px;
  margin: 0 auto;
}

.dashboard-header {
  margin-bottom: 32px;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-left h1 {
  font-size: 28px;
  font-weight: 600;
  color: #2c3e50;
  margin: 0 0 4px 0;
}

.header-left p {
  color: #7f8c8d;
  margin: 0;
  font-size: 14px;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 20px;
  margin-bottom: 32px;
}

.stat-card {
  background: white;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  display: flex;
  align-items: center;
  gap: 16px;
  transition: transform 0.2s, box-shadow 0.2s;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  color: white;
}

.stat-icon.total {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.stat-icon.active {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.stat-icon.success {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
}

.stat-icon.error {
  background: linear-gradient(135deg, #fa709a 0%, #fee140 100%);
}

.stat-content {
  flex: 1;
}

.stat-number {
  font-size: 24px;
  font-weight: 600;
  color: #2c3e50;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: #7f8c8d;
}

.recent-tasks {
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
}

.section-header h2 {
  font-size: 20px;
  font-weight: 600;
  color: #2c3e50;
  margin: 0;
}

.loading-container {
  padding: 20px 0;
}

.empty-state {
  padding: 40px 0;
}

.task-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.task-item {
  padding: 16px;
  border: 1px solid #e1e8ed;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.task-item:hover {
  border-color: #667eea;
  background-color: #f8f9ff;
}

.task-info {
  flex: 1;
}

.task-name {
  font-weight: 500;
  color: #2c3e50;
  margin-bottom: 4px;
}

.task-description {
  font-size: 14px;
  color: #7f8c8d;
}

.task-meta {
  display: flex;
  align-items: center;
  gap: 12px;
}

.task-time {
  font-size: 12px;
  color: #95a5a6;
}

@media (max-width: 768px) {
  .dashboard {
    padding: 16px;
  }
  
  .header-content {
    flex-direction: column;
    align-items: flex-start;
    gap: 16px;
  }
  
  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 16px;
  }
  
  .stat-card {
    padding: 16px;
  }
  
  .task-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }
  
  .task-meta {
    width: 100%;
    justify-content: space-between;
  }
}
</style>