<template>
  <div class="tags-page">
    <div class="toolbar">
      <el-button type="primary" @click="showDialog = true">
        <el-icon><Plus /></el-icon>新建标签
      </el-button>
    </div>

    <el-table :data="tags" v-loading="loading" style="width: 100%">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="slug" label="别名" />
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'">{{ row.status === 1 ? '启用' : '禁用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="150" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="editTag(row)">编辑</el-button>
          <el-button type="danger" link @click="deleteTag(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="showDialog" :title="editingTag ? '编辑标签' : '新建标签'" width="500px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="名称">
          <el-input v-model="form.name" placeholder="标签名称" />
        </el-form-item>
        <el-form-item label="别名">
          <el-input v-model="form.slug" placeholder="URL别名" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="saveTag" :loading="saving">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { adminAPI } from '@/api'
import { ElMessage, ElMessageBox } from 'element-plus'

const loading = ref(false)
const tags = ref([])
const showDialog = ref(false)
const saving = ref(false)
const editingTag = ref(null)

const form = reactive({
  name: '',
  slug: '',
  status: 1
})

onMounted(() => {
  loadTags()
})

const loadTags = async () => {
  loading.value = true
  try {
    const res = await adminAPI.getTags()
    tags.value = res || []
  } catch (e) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

const editTag = (row) => {
  editingTag.value = row
  Object.assign(form, {
    name: row.name,
    slug: row.slug,
    status: row.status
  })
  showDialog.value = true
}

const saveTag = async () => {
  if (!form.name) {
    ElMessage.warning('请输入名称')
    return
  }
  
  saving.value = true
  try {
    if (editingTag.value) {
      await adminAPI.updateTag(editingTag.value.id, form)
    } else {
      await adminAPI.createTag(form)
    }
    ElMessage.success('保存成功')
    showDialog.value = false
    loadTags()
    editingTag.value = null
    resetForm()
  } catch (e) {
    ElMessage.error(e.error || '保存失败')
  } finally {
    saving.value = false
  }
}

const deleteTag = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除这个标签吗？', '提示', { type: 'warning' })
    await adminAPI.deleteTag(id)
    ElMessage.success('删除成功')
    loadTags()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const resetForm = () => {
  Object.assign(form, {
    name: '',
    slug: '',
    status: 1
  })
}
</script>

<style scoped>
.tags-page {
  padding: 20px;
}

.toolbar {
  margin-bottom: 20px;
}
</style>
