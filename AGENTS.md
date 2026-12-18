# go-admin 开发规范

## 前端插件目录

每个插件放在 `web/src/plugin/<插件名>/` 下。新增或调整插件文件时，按职责使用以下四个同级目录，按需创建。

| 目录 | 存放内容 | 文件示例 |
| --- | --- | --- |
| `api/` | 请求后端接口的 `.js` 文件，封装接口地址、请求方式和参数 | `api/merchant.js` |
| `view/` | 用于展示的 Vue 页面，如列表页、详情页和菜单入口页 | `view/index.vue` |
| `form/` | 新增、编辑等表单及其输入校验逻辑 | `form/merchant-form.vue` |
| `components/` | 可在多个页面或表单中复用的 Vue 组件 | `components/status-tag.vue` |

- 插件专用接口在 `api/` 中使用 `@/utils/request` 封装并导出函数。页面、表单和组件调用这些函数，避免在 Vue 文件中直接拼接接口地址。
- 页面在 `view/` 中组合表单和可复用组件。即使多个页面共用同一个表单，表单仍放在 `form/` 中。
- 需要注册插件时，在插件根目录的 `index.js` 中默认导出 `install(app, ctx)`，由 `web/src/plugin/index.js` 自动加载。

## 菜单组件路径

后台菜单选择器和动态路由通过 `web/src/router/menuComponents.js` 共同扫描 `web/src/views/` 和 `web/src/plugin/`。

- 新增插件菜单时，选择 `view/` 下的页面。组件路径保留 `plugin/` 前缀，省略 `web/src/` 和 `.vue`。例如 `web/src/plugin/mch/view/index.vue` 对应 `plugin/mch/view/index`。
- 普通页面沿用相对于 `web/src/views/` 的路径，例如 `system/user/index`。
- 迁移已有插件页面时，同步检查前端引用、后端菜单定义和已保存的菜单路径，确保原有菜单仍可打开。
