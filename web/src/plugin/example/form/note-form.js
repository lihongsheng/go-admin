import { ElMessageBox } from 'element-plus'

export async function promptNote() {
  const { value } = await ElMessageBox.prompt('请输入笔记标题', '新增笔记', {
    confirmButtonText: '确定',
    cancelButtonText: '取消'
  })
  return value ? { title: value, content: value } : null
}
