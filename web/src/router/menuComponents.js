// 菜单选择器和动态路由共用同一组懒加载组件。
const modules = import.meta.glob(['/src/views/**/*.vue', '/src/plugin/**/*.vue'])

// 保持后台已保存的路径格式，例如 system/user/index 和 plugin/mch/view/index。
export const menuComponents = new Map()
for (const [file, load] of Object.entries(modules)) {
  const path = file.replace(/^\/src\/(views\/)?/, '').replace(/\.vue$/, '')
  menuComponents.set(path, load)
}

export function buildComponentTree() {
  const views = { label: 'views', value: 'views/', children: [] }
  const plugin = { label: 'plugin', value: 'plugin/', children: [] }

  for (const path of [...menuComponents.keys()].sort()) {
    const parts = path.split('/')
    let parent = views
    if (path.startsWith('plugin/')) {
      parent = plugin
      parts.shift()
    }
    const label = parts.pop()
    for (const part of parts) {
      const value = parent.value + part + '/'
      let dir = parent.children.find(node => node.value === value)
      if (!dir) {
        dir = { label: part, value, children: [] }
        parent.children.push(dir)
      }
      parent = dir
    }
    parent.children.push({ label, value: path })
  }

  return [{ label: 'Layout', value: 'Layout' }, views, plugin]
}
