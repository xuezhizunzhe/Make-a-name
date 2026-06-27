Page({
  data: {
    surnameA: '', nameA: '',
    surnameB: '', nameB: '',
    childSurname: 'A' // A=随你 B=随TA
  },

  onInput(e) {
    this.setData({ [e.currentTarget.dataset.k]: e.detail.value })
  },

  pickSurname(e) {
    this.setData({ childSurname: e.currentTarget.dataset.v })
  },

  start() {
    const d = this.data
    if (!d.surnameA || !d.surnameB) {
      wx.showToast({ title: '两边的姓都要填哦', icon: 'none' })
      return
    }
    const app = getApp()
    app.globalData.form = {
      surnameA: d.surnameA,
      nameA: d.nameA,
      surnameB: d.surnameB,
      nameB: d.nameB,
      childSurname: d.childSurname === 'A' ? d.surnameA : d.surnameB,
      answers: []
    }
    wx.navigateTo({ url: '/pages/quiz/quiz' })
  }
})
