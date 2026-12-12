export async function describeMedia(file) {
  const video = file.type === 'video/mp4'
  if (!video && !file.type.startsWith('image/'))
    throw new Error('请选择图片或 MP4 视频')
  const url = URL.createObjectURL(file)
  try {
    const el = video ? document.createElement('video') : new Image()
    if (video) {
      el.preload = 'auto'
      el.muted = true
    }
    await new Promise((resolve, reject) => {
      el.addEventListener(video ? 'loadeddata' : 'load', resolve, {
        once: true
      })
      el.onerror = () => reject(new Error('无法读取媒体文件'))
      el.src = url
    })
    const width = video ? el.videoWidth : el.naturalWidth,
      height = video ? el.videoHeight : el.naturalHeight
    const metadata = {
      attachmentType: video ? 'video' : 'image',
      attachmentMime: file.type,
      attachmentWidth: width,
      attachmentHeight: height,
      attachmentSize: file.size,
      attachmentDuration: video ? Math.max(1, Math.round(el.duration)) : 0
    }
    if (video) {
      const canvas = document.createElement('canvas')
      canvas.width = width
      canvas.height = height
      canvas.getContext('2d').drawImage(el, 0, 0)
      const blob = await new Promise((resolve) =>
        canvas.toBlob(resolve, 'image/jpeg', 0.82)
      )
      if (!blob) throw new Error('无法生成视频封面')
      metadata.coverFile = new File([blob], 'cover.jpg', { type: 'image/jpeg' })
    }
    return metadata
  } finally {
    URL.revokeObjectURL(url)
  }
}
