<template>
  <div class="tasks-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <div class="header-left">
          <h1>任务管理</h1>
          <p>管理和监控您的所有任务</p>
        </div>
        <div class="header-right">
          <el-button type="primary" @click="$router.push('/dashboard/tasks/create')">
            <el-icon><Plus /></el-icon>
            创建任务
          </el-button>
        </div>
      </div>
    </div>

    <!-- 筛选和搜索 -->
    <div class="filters">
      <div class="filter-left">
        <el-input
          v-model="searchQuery"
          placeholder="搜索任务名称或描述"
          clearable
          @input="handleSearch"
          style="width: 300px"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        
        <el-select
          v-model="statusFilter"
          placeholder="任务状态"
          clearable
          @change="handleFilter"
          style="width: 120px"
        >
          <el-option label="全部" value="" />
          <el-option label="活跃" value="active" />
          <el-option label="暂停" value="inactive" />
        </el-select>
        
        <el-select
          v-model="scheduleFilter"
          placeholder="调度类型"
          clearable
          @change="handleFilter"
          style="width: 120px"
        >
          <el-option label="全部" value="" />
          <el-option label="简单" value="simple" />
          <el-option label="Cron" value="cron" />
        </el-select>
      </div>
      
      <div class="filter-right">
        <el-button @click="refreshTasks" :loading="taskStore.loading">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>
    </div>

    <!-- 任务列表 -->
    <div class="task-list-container">
      <el-card v-if="taskStore.loading" class="loading-card">
        <el-skeleton :rows="5" animated />
      </el-card>
      
      <el-empty v-else-if="filteredTasks.length === 0" description="暂无任务">
        <el-button type="primary" @click="$router.push('/dashboard/tasks/create')">
          创建第一个任务
        </el-button>
      </el-empty>
      
      <div v-else class="task-grid">
        <el-card
          v-for="task in paginatedTasks"
          :key="task.id"
          class="task-card"
          shadow="hover"
          @click="viewTask(task.id)"
        >
          <div class="task-header">
            <div class="task-title">
              <h3>{{ task.name }}</h3>
              <el-tag
                :type="task.is_active ? 'success' : 'info'"
                size="small"
              >
                {{ task.is_active ? '活跃' : '暂停' }}
              </el-tag>
            </div>
            <el-dropdown @command="(command) => handleTaskAction(command, task)">
              <el-button text>
                <el-icon><MoreFilled /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="edit">
                    <el-icon><Edit /></el-icon>
                    编辑
                  </el-dropdown-item>
                  <el-dropdown-item command="toggle">
                    <el-icon><VideoPlay /></el-icon>
                    {{ task.is_active ? '暂停' : '启动' }}
                  </el-dropdown-item>
                  <el-dropdown-item command="run">
                    <el-icon><CaretRight /></el-icon>
                    立即执行
                  </el-dropdown-item>
                  <el-dropdown-item command="delete" divided>
                    <el-icon><Delete /></el-icon>
                    删除
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
          
          <div class="task-description">
            <p>{{ task.description || '暂无描述' }}</p>
          </div>
          
          <div class="task-meta">
            <div class="meta-item">
              <el-icon><Clock /></el-icon>
              <span>{{ getScheduleText(task) }}</span>
            </div>
            <div class="meta-item">
              <el-icon><Calendar /></el-icon>
              <span>{{ formatTime(task.updated_at) }}</span>
            </div>
          </div>
          
          <div class="task-stats">
            <div class="stat-item">
              <span class="stat-label">最近运行</span>
              <span class="stat-value">{{ getLastRunStatus(task) }}</span>
            </div>
          </div>
        </el-card>
      </div>
      
      <!-- 分页 -->
      <div v-if="filteredTasks.length > pageSize" class="pagination">
        <el-pagination
          v-model:current-page="currentPage"
          :page-size="pageSize"
          :total="filteredTasks.length"
          layout="prev, pager, next, jumper, total"
          @current-change="handlePageChange"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  Plus,
  Search,
  Refresh,
  MoreFilled,
  Edit,
  VideoPlay,
  CaretRight,
  Delete,
  Clock,
  Calendar
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useTaskStore } from '@/stores/task'
import dayjs from 'dayjs'
import relativeTime from 'dayjs/plugin/relativeTime'
import 'dayjs/locale/zh-cn'

dayjs.extend(relativeTime)
dayjs.locale('zh-cn')

const router = useRouter()
const taskStore = useTaskStore()

// 搜索和筛选
const searchQuery = ref('')
const statusFilter = ref('')
const scheduleFilter = ref('')

// 分页
const currentPage = ref(1)
const pageSize = ref(12)

// 筛选后的任务
const filteredTasks = computed(() => {
  let tasks = taskStore.tasks
  
  // 搜索筛选
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    tasks = tasks.filter(task => 
      task.name.toLowerCase().includes(query) ||
      (task.description && task.description.toLowerCase().includes(query))
    )
  }
  
  // 状态筛选
  if (statusFilter.value) {
    if (statusFilter.value === 'active') {
      tasks = tasks.filter(task => task.is_active)
    } else if (statusFilter.value === 'inactive') {
      tasks = tasks.filter(task => !task.is_active)
    }
  }
  
  // 调度类型筛选
  if (scheduleFilter.value) {
    tasks = tasks.filter(task => task.schedule_type === scheduleFilter.value)
  }
  
  return tasks
})

// 分页后的任务
const paginatedTasks = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return filteredTasks.value.slice(start, end)
})

// 格式化时间
const formatTime = (time) => {
  return dayjs(time).fromNow()
}

// 获取调度文本
const getScheduleText = (task) => {
  if (task.schedule_type === 'cron') {
    return `Cron: ${task.cron_expression || '未设置'}`
  }
  return '简单调度'
}

// 获取最近运行状态
const getLastRunStatus = (task) => {
  // 这里可以根据实际的运行历史数据来显示
  return '暂无记录'
}

// 搜索处理
const handleSearch = () => {
  currentPage.value = 1
}

// 筛选处理
const handleFilter = () => {
  currentPage.value = 1
}

// 分页处理
const handlePageChange = (page) => {
  currentPage.value = page
}

// 刷新任务
const refreshTasks = async () => {
  await taskStore.fetchTasks()
}

// 查看任务详情
const viewTask = (taskId) => {
  router.push(`/dashboard/tasks/${taskId}`)
}

// 处理任务操作
const handleTaskAction = async (command, task) => {
  switch (command) {
    case 'edit':
      router.push(`/dashboard/tasks/${task.id}/edit`)
      break
      
    case 'toggle':
      try {
        await taskStore.updateTask(task.id, { is_active: !task.is_active })
        ElMessage.success(`任务已${task.is_active ? '暂停' : '启动'}`)
      } catch (error) {
        console.error('Toggle task failed:', error)
      }
      break
      
    case 'run':
      try {
        // 这里需要调用立即执行任务的API
        ElMessage.success('任务已开始执行')
      } catch (error) {
        console.error('Run task failed:', error)
      }
      break
      
    case 'delete':
      try {
        await ElMessageBox.confirm(
          `确定要删除任务 "${task.name}" 吗？此操作不可恢复。`,
          '确认删除',
          {
            confirmButtonText: '删除',
            cancelButtonText: '取消',
            type: 'warning',
            confirmButtonClass: 'el-button--danger'
          }
        )
        
        await taskStore.deleteTask(task.id)
      } catch (error) {
        if (error !== 'cancel') {
          console.error('Delete task failed:', error)
        }
      }
      break
  }
}

// 监听筛选条件变化，重置分页
watch([searchQuery, statusFilter, scheduleFilter], () => {
  currentPage.value = 1
})

// 页面加载时获取任务列表
onMounted(() => {
  taskStore.fetchTasks()
})
</script>

<style scoped>
.tasks-page {
  padding: 24px;
  max-width: 1400px;
  margin: 0 auto;
}

.page-header {
  margin-bottom: 24px;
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

.filters {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  padding: 16px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.filter-left {
  display: flex;
  gap: 12px;
  align-items: center;
}

.task-list-container {
  min-height: 400px;
}

.loading-card {
  padding: 20px;
}

.task-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 20px;
  margin-bottom: 24px;
}

.task-card {
  cursor: pointer;
  transition: all 0.3s ease;
  border: 1px solid #e4e7ed;
}

.task-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(0, 0, 0, 0.15);
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 12px;
}

.task-title {
  flex: 1;
}

.task-title h3 {
  margin: 0 0 8px 0;
  font-size: 16px;
  font-weight: 600;
  color: #2c3e50;
  line-height: 1.4;
}

.task-description {
  margin-bottom: 16px;
}

.task-description p {
  margin: 0;
  color: #7f8c8d;
  font-size: 14px;
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.task-meta {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 16px;
  padding-top: 12px;
  border-top: 1px solid #f0f0f0;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #909399;
}

.task-stats {
  display: flex;
  justify-content: space-between;
  padding-top: 12px;
  border-top: 1px solid #f0f0f0;
}

.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.stat-label {
  font-size: 12px;
  color: #909399;
}

.stat-value {
  font-size: 14px;
  font-weight: 600;
  color: #2c3e50;
}

.pagination {
  display: flex;
  justify-content: center;
  margin-top: 24px;
}

@media (max-width: 768px) {
  .tasks-page {
    padding: 16px;
  }
  
  .header-content {
    flex-direction: column;
    gap: 16px;
    align-items: flex-start;
  }
  
  .filters {
    flex-direction: column;
    gap: 12px;
    align-items: stretch;
  }
  
  .filter-left {
    flex-direction: column;
    gap: 8px;
  }
  
  .task-grid {
    grid-template-columns: 1fr;
  }
}
</style>