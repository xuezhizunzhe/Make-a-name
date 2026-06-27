Page({
  data: {
    nameA: '', nameB: '',
    surnameA: '', surnameB: '', // 实时取首字作为姓，用于展示
    childSurname: 'A'           // A=随你 B=随TA
  },

  onInput(e) {
    const k = e.currentTarget.dataset.k
    const v = e.detail.value
    const patch = { [k]: v }
    if (k === 'nameA') patch.surnameA = v ? v.charAt(0) : ''
    if (k === 'nameB') patch.surnameB = v ? v.charAt(0) : ''
    this.setData(patch)
  },

  pickSurname(e) {
    this.setData({ childSurname: e.currentTarget.dataset.v })
  },

  start() {
    const d = this.data
    if (!d.nameA || !d.nameB) {
      wx.showToast({ title: '两边名字都要填哦', icon: 'none' })
      return
    }
    // 拆姓名：首字为姓，其余为名
    const surnameA = d.nameA.charAt(0)
    const givenA = d.nameA.slice(1)
    const surnameB = d.nameB.charAt(0)
    const givenB = d.nameB.slice(1)

    const app = getApp()
    app.globalData.form = {
      surnameA, nameA: givenA,
      surnameB, nameB: givenB,
      childSurname: d.childSurname === 'A' ? surnameA : surnameB,
      answers: []
    }
    wx.navigateTo({ url: '/pages/quiz/quiz' })
  }
})
