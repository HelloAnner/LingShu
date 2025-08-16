import api from './index'

export const taskAPI = {
  // 获取任务列表
  getTasks(params = {}) {
    return api.get('/tasks', { params })
  },

  // 获取单个任务
  getTask(id) {
    return api.get(`/tasks/${id}`)
  },

  // 创建任务
  createTask(taskData) {
    return api.post('/tasks', taskData)
  },

  // 更新任务
  updateTask(id, taskData) {
    return api.put(`/tasks/${id}`, taskData)
  },

  // 删除任务
  deleteTask(id) {
    return api.delete(`/tasks/${id}`)
  },

  // 获取任务运行历史
  getTaskRuns(taskId, params = {}) {
    return api.get(`/tasks/${taskId}/runs`, { params })
  }
}