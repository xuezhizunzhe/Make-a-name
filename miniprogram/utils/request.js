// 简单封装 wx.request：自动拼 baseUrl、带 token、统一拆 code/msg。
function request(path, method, data) {
  const app = getApp()
  return new Promise((resolve, reject) => {
    wx.request({
      url: app.globalData.baseUrl + path,
      method: method || 'GET',
      data: data || {},
      header: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer ' + (app.globalData.token || wx.getStorageSync('token') || '')
      },
      success(res) {
        if (res.data && res.data.code === 0) {
          resolve(res.data.data)
        } else {
          reject(res.data || { msg: '请求失败' })
        }
      },
      fail(err) {
        reject({ msg: '网络异常，请确认后端已启动' , raw: err })
      }
    })
  })
}

module.exports = {
  get: (p) => request(p, 'GET'),
  post: (p, d) => request(p, 'POST', d)
}
