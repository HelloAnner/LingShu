<template>
  <div id="app">
    <router-view />
  </div>
</template>

<script setup>
// 应用根组件
</script>

<style>
* {
  box-sizing: border-box;
}

body {
  margin: 0;
  padding: 0;
  background-color: #f5f7fa;
}

#app {
  min-height: 100vh;
}

/* 全局样式 */
.page-container {
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.content-wrapper {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.card-container {
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .content-wrapper {
    padding: 10px;
  }
}

/* Element Plus 样式覆盖 */
.el-button--primary {
  background-color: #667eea;
  border-color: #667eea;
}

.el-button--primary:hover {
  background-color: #5a6fd8;
  border-color: #5a6fd8;
}

.el-menu--horizontal .el-menu-item.is-active {
  border-bottom-color: #667eea;
  color: #667eea;
}

.el-steps .el-step__head.is-process {
  color: #667eea;
  border-color: #667eea;
}

.el-steps .el-step__head.is-finish {
  color: #67c23a;
  border-color: #67c23a;
}
</style>