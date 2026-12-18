import request from '@/utils/request'

export const pluginList = () => request.get('/api/plugin/list')
