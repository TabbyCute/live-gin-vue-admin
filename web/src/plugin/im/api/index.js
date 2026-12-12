import request from '@/utils/request'
import { safeUrl } from '../config/fields'

export async function call(action, values = {}, pagination = {}) {
  const profile = ['self', 'updateSelf', 'changePassword'].includes(action)
  const result = await request({
    url: '/im/' + action,
    method: 'post',
    data: profile ? values : { values, ...pagination }
  })
  if (result?.code !== 0) throw new Error(result?.msg || 'IM 操作失败')
  return result.data
}
export async function upload(menu, file) {
  const ticket = await call(menu + 'Upload', {
    name: file.name,
    size: file.size,
    contentType: file.type || 'application/octet-stream'
  })
  if (!safeUrl(ticket.url)) throw new Error('对象存储地址无效')
  const data = new FormData()
  Object.entries(ticket.formData || {}).forEach(([k, v]) => data.append(k, v))
  data.append(ticket.file || 'file', file)
  const headers = new Headers()
  for (const h of ticket.header || [])
    for (const v of h.values) headers.append(h.key, v)
  const response = await fetch(ticket.url, {
    method: 'POST',
    body: data,
    headers,
    credentials: 'omit',
    redirect: 'error'
  })
  if (
    !(ticket.successCodes?.length
      ? ticket.successCodes.includes(response.status)
      : response.ok)
  )
    throw new Error('对象存储上传失败')
  const done = await call(menu + 'Complete', { id: ticket.id })
  if (!safeUrl(done.url)) throw new Error('文件访问地址无效')
  return done.url
}
