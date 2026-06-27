// app.js
App({
  globalData: {
    // 本地联调：微信开发者工具需勾选「不校验合法域名」
    baseUrl: 'http://localhost:8090/api',
    token: '',
    loginReady: null, // 登录完成的 Promise
    form: null,       // 首页录入信息 + 答案
    lastResult: null  // 最近一次测算结果
  },

  onLaunch() {
    this.login()
  },

  // 静默登录：返回一个 Promise，请求层会等它完成
  login() {
    const that = this
    that.globalData.loginReady = new Promise((resolve) => {
      wx.login({
        success(res) {
          if (!res.code) { resolve(); return }
          wx.request({
            url: that.globalData.baseUrl + '/login',
            method: 'POST',
            data: { code: res.code },
            success(r) {
              if (r.data && r.data.code === 0) {
                that.globalData.token = r.data.data.token
                wx.setStorageSync('token', r.data.data.token)
              }
              resolve()
            },
            fail() { resolve() }
          })
        },
        fail() { resolve() }
      })
    })
    return that.globalData.loginReady
  }
})
