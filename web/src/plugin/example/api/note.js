import request from '@/utils/request'

const base = '/api/plugin/example/v1/note'

export const noteList = () => request.get(base + '/list')
export const noteCreate = (data) => request.post(base, data)
export const noteDelete = (id) => request.delete(base + '/' + id)
