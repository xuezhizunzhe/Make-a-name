// app.js
App({
  globalData: {
    // 本地联调：微信开发者工具需勾选「不校验合法域名」
    baseUrl: 'http://localhost:8090/api',
    token: '',
    form: null,       // 首页录入的双方信息 + 答案
    lastResult: null  // 最近一次测算结果
  },

  onLaunch() {
    this.login()
  },

  // 静默登录：wx.login 拿 code → 后端换 token
  login() {
    const that = this
    wx.login({
      success(res) {
        if (!res.code) return
        wx.request({
          url: that.globalData.baseUrl + '/login',
          method: 'POST',
          data: { code: res.code },
          success(r) {
            if (r.data && r.data.code === 0) {
              that.globalData.token = r.data.data.token
              wx.setStorageSync('token', r.data.data.token)
            }
          }
        })
      }
    })
  }
})
