<template>
  <div class="task-edit-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <div class="header-left">
          <el-button text @click="$router.back()">
            <el-icon><ArrowLeft /></el-icon>
            返回
          </el-button>
          <h1>编辑任务</h1>
        </div>
      </div>
    </div>

    <!-- 加载状态 -->
    <div v-if="taskStore.loading && !taskForm.name" class="loading-container">
      <el-skeleton :rows="8" animated />
    </div>

    <!-- 编辑表单 -->
    <div v-else class="form-container">
      <el-form
        ref="taskFormRef"
        :model="taskForm"
        :rules="formRules"
        label-width="120px"
        class="task-form"
      >
        <!-- 基本信息 -->
        <div class="form-section">
          <div class="section-title">
            <h2>基本信息</h2>
          </div>
          
          <el-form-item label="任务名称" prop="name">
            <el-input
              v-model="taskForm.name"
              placeholder="请输入任务名称"
              maxlength="100"
              show-word-limit
            />
          </el-form-item>
          
          <el-form-item label="任务描述" prop="description">
            <el-input
              v-model="taskForm.description"
              type="textarea"
              :rows="4"
              placeholder="请输入任务描述（可选）"
              maxlength="500"
              show-word-limit
            />
          </el-form-item>
          
          <el-form-item label="任务状态">
            <el-switch
              v-model="taskForm.status"
              active-value="active"
              inactive-value="inactive"
              active-text="启用"
              inactive-text="暂停"
            />
          </el-form-item>
        </div>

        <!-- 信息获取配置 -->
        <div class="form-section">
          <div class="section-title">
            <h2>信息获取</h2>
          </div>
          
          <el-form-item label="RSS源URL" prop="configuration.rss_url">
            <el-input
              v-model="taskForm.configuration.rss_url"
              placeholder="请输入RSS源URL，如：https://example.com/rss.xml"
            />
          </el-form-item>
          
          <el-form-item label="筛选关键词">
            <el-input
              v-model="filterKeywordsStr"
              placeholder="请输入筛选关键词，多个关键词用逗号分隔（可选）"
            />
          </el-form-item>
          
          <el-form-item label="排除关键词">
            <el-input
              v-model="excludeKeywordsStr"
              placeholder="请输入排除关键词，多个关键词用逗号分隔（可选）"
            />
          </el-form-item>
          
          <el-form-item label="获取数量限制">
            <el-input-number
              v-model="taskForm.configuration.max_items"
              :min="1"
              :max="100"
              placeholder="每次获取的最大条目数"
            />
          </el-form-item>
        </div>

        <!-- 内容处理配置 -->
        <div class="form-section">
          <div class="section-title">
            <h2>内容处理</h2>
          </div>
          
          <el-form-item label="LLM模型" prop="configuration.llm_model">
            <el-select
              v-model="taskForm.configuration.llm_model"
              placeholder="请选择LLM模型"
              style="width: 100%"
            >
              <el-option label="GPT-3.5 Turbo" value="gpt-3.5-turbo" />
              <el-option label="GPT-4" value="gpt-4" />
              <el-option label="GPT-4 Turbo" value="gpt-4-turbo" />
              <el-option label="Claude-3 Haiku" value="claude-3-haiku" />
              <el-option label="Claude-3 Sonnet" value="claude-3-sonnet" />
            </el-select>
          </el-form-item>
          
          <el-form-item label="处理提示词" prop="configuration.llm_prompt">
            <el-input
              v-model="taskForm.configuration.llm_prompt"
              type="textarea"
              :rows="6"
              placeholder="请输入LLM处理提示词，用于指导AI如何处理内容"
            />
          </el-form-item>
          
          <el-form-item label="温度参数">
            <el-slider
              v-model="taskForm.configuration.llm_temperature"
              :min="0"
              :max="2"
              :step="0.1"
              show-input
              :format-tooltip="(val) => `${val} (${val < 0.5 ? '保守' : val < 1 ? '平衡' : '创新'})`"
            />
          </el-form-item>
        </div>

        <!-- 输出发布配置 -->
        <div class="form-section">
          <div class="section-title">
            <h2>输出发布</h2>
          </div>
          
          <el-form-item label="输出格式" prop="configuration.output_format">
            <el-radio-group v-model="taskForm.configuration.output_format">
              <el-radio label="markdown">Markdown</el-radio>
              <el-radio label="html">HTML</el-radio>
              <el-radio label="pdf">PDF</el-radio>
              <el-radio label="json">JSON</el-radio>
            </el-radio-group>
          </el-form-item>
          
          <el-form-item label="发布方式">
            <el-checkbox-group v-model="taskForm.configuration.publish_methods">
              <el-checkbox label="email">邮件发送</el-checkbox>
              <el-checkbox label="webhook">Webhook</el-checkbox>
              <el-checkbox label="file">文件保存</el-checkbox>
            </el-checkbox-group>
          </el-form-item>
          
          <el-form-item
            v-if="taskForm.configuration.publish_methods.includes('email')"
            label="邮件地址"
          >
            <el-input
              v-model="emailRecipientsStr"
              placeholder="请输入邮件地址，多个地址用逗号分隔"
            />
          </el-form-item>
          
          <el-form-item
            v-if="taskForm.configuration.publish_methods.includes('webhook')"
            label="Webhook URL"
          >
            <el-input
              v-model="taskForm.configuration.webhook_url"
              placeholder="请输入Webhook URL"
            />
          </el-form-item>
          
          <el-form-item
            v-if="taskForm.configuration.publish_methods.includes('file')"
            label="文件路径"
          >
            <el-input
              v-model="taskForm.configuration.file_path"
              placeholder="请输入文件保存路径"
            />
          </el-form-item>
        </div>

        <!-- 调度配置 -->
        <div class="form-section">
          <div class="section-title">
            <h2>调度设置</h2>
          </div>
          
          <el-form-item label="调度类型" prop="configuration.schedule_type">
            <el-radio-group v-model="taskForm.configuration.schedule_type">
              <el-radio label="interval">间隔执行</el-radio>
              <el-radio label="cron">Cron表达式</el-radio>
            </el-radio-group>
          </el-form-item>
          
          <el-form-item
            v-if="taskForm.configuration.schedule_type === 'interval'"
            label="执行间隔"
            prop="configuration.schedule_value"
          >
            <el-input-number
              v-model="taskForm.configuration.schedule_value"
              :min="1"
              :max="1440"
              placeholder="分钟"
            />
            <span style="margin-left: 8px; color: #909399;">分钟</span>
          </el-form-item>
          
          <el-form-item
            v-if="taskForm.configuration.schedule_type === 'cron'"
            label="Cron表达式"
            prop="configuration.schedule_value"
          >
            <el-input
              v-model="taskForm.configuration.schedule_value"
              placeholder="如：0 */6 * * * 表示每6小时执行一次"
            />
            <div class="cron-help">
              <el-text size="small" type="info">
                格式：秒 分 时 日 月 周，例如：0 0 9 * * * 表示每天9点执行
              </el-text>
            </div>
          </el-form-item>
        </div>
      </el-form>
    </div>

    <!-- 操作按钮 -->
    <div class="actions">
      <el-button @click="$router.back()">
        取消
      </el-button>
      <el-button
        type="primary"
        :loading="taskStore.loading"
        @click="updateTask"
      >
        保存更改
      </el-button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useTaskStore } from '@/stores/task'

const route = useRoute()
const router = useRouter()
const taskStore = useTaskStore()
const taskFormRef = ref()

const taskId = route.params.id

// 表单数据
const taskForm = reactive({
  name: '',
  description: '',
  status: 'active',
  configuration: {
    rss_url: '',
    filter_keywords: [],
    exclude_keywords: [],
    max_items: 10,
    llm_model: 'gpt-3.5-turbo',
    llm_prompt: '',
    llm_temperature: 0.7,
    output_format: 'markdown',
    publish_methods: ['file'],
    email_recipients: [],
    webhook_url: '',
    file_path: '',
    schedule_type: 'interval',
    schedule_value: 60
  }
})

// 字符串形式的关键词（用于表单输入）
const filterKeywordsStr = ref('')
const excludeKeywordsStr = ref('')
const emailRecipientsStr = ref('')

// 验证规则
const formRules = {
  name: [
    { required: true, message: '请输入任务名称', trigger: 'blur' },
    { min: 1, max: 100, message: '任务名称长度在 1 到 100 个字符', trigger: 'blur' }
  ],
  'configuration.rss_url': [
    { required: true, message: '请输入RSS源URL', trigger: 'blur' },
    { type: 'url', message: '请输入有效的URL', trigger: 'blur' }
  ],
  'configuration.llm_model': [
    { required: true, message: '请选择LLM模型', trigger: 'change' }
  ],
  'configuration.llm_prompt': [
    { required: true, message: '请输入处理提示词', trigger: 'blur' },
    { min: 10, message: '提示词长度不能少于10个字符', trigger: 'blur' }
  ],
  'configuration.output_format': [
    { required: true, message: '请选择输出格式', trigger: 'change' }
  ],
  'configuration.schedule_type': [
    { required: true, message: '请选择调度类型', trigger: 'change' }
  ],
  'configuration.schedule_value': [
    { required: true, message: '请设置调度值', trigger: 'blur' }
  ]
}

// 监听关键词字符串变化，同步到数组
watch(filterKeywordsStr, (newVal) => {
  taskForm.configuration.filter_keywords = newVal
    ? newVal.split(',').map(k => k.trim()).filter(k => k)
    : []
})

watch(excludeKeywordsStr, (newVal) => {
  taskForm.configuration.exclude_keywords = newVal
    ? newVal.split(',').map(k => k.trim()).filter(k => k)
    : []
})

watch(emailRecipientsStr, (newVal) => {
  taskForm.configuration.email_recipients = newVal
    ? newVal.split(',').map(e => e.trim()).filter(e => e)
    : []
})

// 加载任务数据
const loadTask = async () => {
  try {
    await taskStore.fetchTask(taskId)
    const task = taskStore.currentTask
    
    if (task) {
      // 填充表单数据
      Object.assign(taskForm, {
        name: task.name,
        description: task.description || '',
        status: task.status,
        configuration: {
          ...taskForm.configuration,
          ...task.configuration
        }
      })
      
      // 转换数组为字符串
      if (task.configuration?.filter_keywords) {
        filterKeywordsStr.value = task.configuration.filter_keywords.join(', ')
      }
      if (task.configuration?.exclude_keywords) {
        excludeKeywordsStr.value = task.configuration.exclude_keywords.join(', ')
      }
      if (task.configuration?.email_recipients) {
        emailRecipientsStr.value = task.configuration.email_recipients.join(', ')
      }
    }
  } catch (error) {
    console.error('Failed to load task:', error)
    ElMessage.error('加载任务数据失败')
  }
}

// 更新任务
const updateTask = async () => {
  if (!taskFormRef.value) return
  
  try {
    await taskFormRef.value.validate()
    
    const taskData = {
      ...taskForm,
      configuration: {
        ...taskForm.configuration,
        // 确保数组字段正确
        filter_keywords: taskForm.configuration.filter_keywords || [],
        exclude_keywords: taskForm.configuration.exclude_keywords || [],
        email_recipients: taskForm.configuration.email_recipients || [],
        publish_methods: taskForm.configuration.publish_methods || ['file']
      }
    }
    
    await taskStore.updateTask(taskId, taskData)
    ElMessage.success('任务更新成功')
    router.push(`/dashboard/tasks/${taskId}`)
  } catch (error) {
    console.error('Failed to update task:', error)
    ElMessage.error('更新任务失败')
  }
}

onMounted(() => {
  loadTask()
})
</script>

<style scoped>
.task-edit-page {
  padding: 24px;
  max-width: 800px;
  margin: 0 auto;
}

.page-header {
  margin-bottom: 32px;
}

.header-content {
  display: flex;
  align-items: center;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.header-left h1 {
  font-size: 28px;
  font-weight: 600;
  color: #2c3e50;
  margin: 0;
}

.loading-container {
  background: white;
  border-radius: 12px;
  padding: 32px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.form-container {
  background: white;
  border-radius: 12px;
  padding: 32px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  margin-bottom: 24px;
}

.form-section {
  margin-bottom: 40px;
}

.form-section:last-child {
  margin-bottom: 0;
}

.section-title {
  margin-bottom: 24px;
  padding-bottom: 12px;
  border-bottom: 1px solid #f0f0f0;
}

.section-title h2 {
  font-size: 18px;
  font-weight: 600;
  color: #2c3e50;
  margin: 0;
}

.task-form .el-form-item {
  margin-bottom: 24px;
}

.cron-help {
  margin-top: 8px;
}

.actions {
  display: flex;
  justify-content: center;
  gap: 16px;
  padding: 24px;
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

@media (max-width: 768px) {
  .task-edit-page {
    padding: 16px;
  }
  
  .form-container {
    padding: 20px;
  }
  
  .task-form {
    :deep(.el-form-item__label) {
      width: 100px !important;
    }
  }
}
</style>