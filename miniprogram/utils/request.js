// 封装 wx.request：自动拼 baseUrl、带 token、确保已登录、401 自动重登重试。

function rawRequest(path, method, data) {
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
      success: (res) => resolve(res),
      fail: (err) => reject({ msg: '网络异常，请确认后端已启动', raw: err })
    })
  })
}

async function request(path, method, data) {
  const app = getApp()

  // 首次请求前，确保登录已尝试完成
  if (!app.globalData.token && app.globalData.loginReady) {
    await app.globalData.loginReady
  }

  let res = await rawRequest(path, method, data)

  // token 失效/缺失 → 重新登录后重试一次
  if (res.statusCode === 401) {
    await app.login()
    res = await rawRequest(path, method, data)
  }

  if (res.data && res.data.code === 0) {
    return res.data.data
  }
  throw res.data || { msg: '请求失败' }
}

module.exports = {
  get: (p) => request(p, 'GET'),
  post: (p, d) => request(p, 'POST', d)
}
