const req = require('../../utils/request')

Page({
  data: {
    result: { tier: {}, child_name: '', interpretation: '' }
  },

  onLoad() {
    const r = getApp().globalData.lastResult
    if (r) this.setData({ result: r })
  },

  // 同一组答案重抽（盲盒每次不同）
  reroll() {
    const app = getApp()
    const form = app.globalData.form
    if (!form) return
    wx.showLoading({ title: '再抽一次…', mask: true })
    req.post('/divine/reroll', {
      surname_a: form.surnameA,
      name_a: form.nameA,
      surname_b: form.surnameB,
      name_b: form.nameB,
      answers: form.answers,
      child_surname: form.childSurname
    }).then(res => {
      wx.hideLoading()
      app.globalData.lastResult = res
      this.setData({ result: res })
    }).catch(() => {
      wx.hideLoading()
      wx.showToast({ title: '抽取失败', icon: 'none' })
    })
  },

  restart() {
    wx.reLaunch({ url: '/pages/home/home' })
  },

  // 转发到微信群/好友（用户手动点）
  onShareAppMessage() {
    const r = this.data.result
    return {
      title: `我俩是「${r.tier.label}」，孩子叫${r.child_name}！你也来测测`,
      path: '/pages/home/home'
    }
  }
})
