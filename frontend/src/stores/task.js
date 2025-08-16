import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { taskAPI } from '@/api/task'
import { ElMessage } from 'element-plus'

export const useTaskStore = defineStore('task', () => {
  // 状态
  const tasks = ref([])
  const currentTask = ref(null)
  const taskRuns = ref([])
  const loading = ref(false)
  const pagination = ref({
    page: 1,
    limit: 10,
    total: 0
  })

  // 计算属性
  const activeTasks = computed(() => tasks.value.filter(task => task.is_active))
  const inactiveTasks = computed(() => tasks.value.filter(task => !task.is_active))

  // 获取任务列表
  const fetchTasks = async (page = 1, limit = 10) => {
    try {
      loading.value = true
      const response = await taskAPI.getTasks({ page, limit })
      
      tasks.value = response.data.tasks
      pagination.value = {
        page: response.data.page,
        limit: response.data.limit,
        total: response.data.total
      }
      
      return response.data
    } catch (error) {
      const message = error.response?.data?.error || '获取任务列表失败'
      ElMessage.error(message)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取单个任务
  const fetchTask = async (id) => {
    try {
      loading.value = true
      const response = await taskAPI.getTask(id)
      currentTask.value = response.data
      return response.data
    } catch (error) {
      const message = error.response?.data?.error || '获取任务详情失败'
      ElMessage.error(message)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 创建任务
  const createTask = async (taskData) => {
    try {
      loading.value = true
      const response = await taskAPI.createTask(taskData)
      
      // 添加到任务列表
      tasks.value.unshift(response.data)
      pagination.value.total += 1
      
      ElMessage.success('任务创建成功')
      return response.data
    } catch (error) {
      const message = error.response?.data?.error || '创建任务失败'
      ElMessage.error(message)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 更新任务
  const updateTask = async (id, taskData) => {
    try {
      loading.value = true
      const response = await taskAPI.updateTask(id, taskData)
      
      // 更新任务列表中的任务
      const index = tasks.value.findIndex(task => task.id === id)
      if (index !== -1) {
        tasks.value[index] = response.data
      }
      
      // 更新当前任务
      if (currentTask.value && currentTask.value.id === id) {
        currentTask.value = response.data
      }
      
      ElMessage.success('任务更新成功')
      return response.data
    } catch (error) {
      const message = error.response?.data?.error || '更新任务失败'
      ElMessage.error(message)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 删除任务
  const deleteTask = async (id) => {
    try {
      loading.value = true
      await taskAPI.deleteTask(id)
      
      // 从任务列表中移除
      const index = tasks.value.findIndex(task => task.id === id)
      if (index !== -1) {
        tasks.value.splice(index, 1)
        pagination.value.total -= 1
      }
      
      // 清除当前任务（如果是被删除的任务）
      if (currentTask.value && currentTask.value.id === id) {
        currentTask.value = null
      }
      
      ElMessage.success('任务删除成功')
    } catch (error) {
      const message = error.response?.data?.error || '删除任务失败'
      ElMessage.error(message)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取任务运行历史
  const fetchTaskRuns = async (taskId, page = 1, limit = 20) => {
    try {
      loading.value = true
      const response = await taskAPI.getTaskRuns(taskId, { page, limit })
      taskRuns.value = response.data.runs
      return response.data
    } catch (error) {
      const message = error.response?.data?.error || '获取任务运行历史失败'
      ElMessage.error(message)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 切换任务状态
  const toggleTaskStatus = async (id) => {
    const task = tasks.value.find(t => t.id === id)
    if (!task) return

    try {
      await updateTask(id, { is_active: !task.is_active })
    } catch (error) {
      // 错误已在updateTask中处理
      throw error
    }
  }

  // 清除当前任务
  const clearCurrentTask = () => {
    currentTask.value = null
  }

  // 清除任务运行历史
  const clearTaskRuns = () => {
    taskRuns.value = []
  }

  return {
    // 状态
    tasks,
    currentTask,
    taskRuns,
    loading,
    pagination,
    
    // 计算属性
    activeTasks,
    inactiveTasks,
    
    // 方法
    fetchTasks,
    fetchTask,
    createTask,
    updateTask,
    deleteTask,
    fetchTaskRuns,
    toggleTaskStatus,
    clearCurrentTask,
    clearTaskRuns
  }
})