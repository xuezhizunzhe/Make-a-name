const req = require('../../utils/request')

Page({
  data: {
    questions: [],
    total: 0,
    index: 0,
    current: null,    // 当前题
    selectedOid: 0,   // 当前题已选项（高亮）
    answers: [],      // 已收集的选项 id
    anim: 'q-in'      // 卡片动画状态
  },

  locked: false,

  onLoad() {
    req.get('/questions')
      .then(qs => {
        qs = qs || []
        this.setData({ questions: qs, total: qs.length, current: qs[0] || null })
      })
      .catch(() => wx.showToast({ title: '题目加载失败', icon: 'none' }))
  },

  choose(e) {
    if (this.locked) return
    this.locked = true
    const oid = Number(e.currentTarget.dataset.oid)
    const answers = this.data.answers.concat(oid)

    // 1) 先高亮所选
    this.setData({ selectedOid: oid })

    // 2) 短暂停留后淡出当前题
    setTimeout(() => {
      this.setData({ anim: 'q-out' })

      // 3) 淡出结束后切下一题或提交
      setTimeout(() => {
        const next = this.data.index + 1
        if (next >= this.data.questions.length) {
          this.submit(answers)
          return
        }
        this.setData({
          index: next,
          current: this.data.questions[next],
          selectedOid: 0,
          answers: answers,
          anim: 'q-pre' // 先置于"入场前"位置（透明、下移）
        })
        // 4) 下一帧淡入
        setTimeout(() => {
          this.setData({ anim: 'q-in' })
          this.locked = false
        }, 40)
      }, 300)
    }, 200)
  },

  submit(answers) {
    const app = getApp()
    const form = app.globalData.form
    if (!form) {
      wx.reLaunch({ url: '/pages/home/home' })
      return
    }
    form.answers = answers

    wx.showLoading({ title: '正在测算…', mask: true })
    req.post('/divine', {
      surname_a: form.surnameA,
      name_a: form.nameA,
      surname_b: form.surnameB,
      name_b: form.nameB,
      answers: answers,
      child_surname: form.childSurname
    }).then(res => {
      wx.hideLoading()
      app.globalData.lastResult = res
      wx.redirectTo({ url: '/pages/result/result' })
    }).catch(err => {
      wx.hideLoading()
      wx.showToast({ title: (err && err.msg) || '测算失败', icon: 'none' })
      this.locked = false
    })
  }
})
