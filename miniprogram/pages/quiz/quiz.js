const req = require('../../utils/request')

Page({
  data: {
    questions: [],
    selected: {} // { 题id: 选项id }
  },

  onLoad() {
    // 暂取全部题目（含深度题），让各档位都可触达；渐进式「先3后3」留待后续
    req.get('/questions?scope=full')
      .then(qs => this.setData({ questions: qs || [] }))
      .catch(() => wx.showToast({ title: '题目加载失败', icon: 'none' }))
  },

  choose(e) {
    const qid = Number(e.currentTarget.dataset.qid)
    const oid = Number(e.currentTarget.dataset.oid)
    const selected = Object.assign({}, this.data.selected)
    selected[qid] = oid
    this.setData({ selected })
  },

  submit() {
    const app = getApp()
    const form = app.globalData.form
    if (!form) {
      wx.reLaunch({ url: '/pages/home/home' })
      return
    }

    // 收集答案（要求每题都答）
    const answers = []
    for (const q of this.data.questions) {
      const oid = this.data.selected[q.id]
      if (!oid) {
        wx.showToast({ title: '还有题没答哦', icon: 'none' })
        return
      }
      answers.push(oid)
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
    })
  }
})
