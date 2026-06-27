const req = require('../../utils/request')

Page({
  data: {
    result: { tier: {}, child_name: '', interpretation: '' }
  },

  canvasNode: null,
  ctx: null,
  cw: 300,
  ch: 420,
  tempPath: '',

  onLoad() {
    const r = getApp().globalData.lastResult
    if (r) this.setData({ result: r })
  },

  onReady() {
    this.initCanvas()
  },

  // 初始化离屏画布并首绘
  initCanvas() {
    const that = this
    wx.createSelectorQuery().in(this)
      .select('#cardCanvas')
      .fields({ node: true, size: true })
      .exec((res) => {
        if (!res || !res[0] || !res[0].node) return
        const canvas = res[0].node
        const ctx = canvas.getContext('2d')
        const info = wx.getWindowInfo ? wx.getWindowInfo() : wx.getSystemInfoSync()
        const dpr = info.pixelRatio || 2
        canvas.width = res[0].width * dpr
        canvas.height = res[0].height * dpr
        ctx.scale(dpr, dpr)
        that.canvasNode = canvas
        that.ctx = ctx
        that.cw = res[0].width
        that.ch = res[0].height
        that.drawCard()
      })
  },

  // 绘制结果卡片
  drawCard() {
    const ctx = this.ctx
    if (!ctx) return
    const W = this.cw
    const H = this.ch
    const r = this.data.result || {}
    const tier = r.tier || {}

    // 背景渐变
    const g = ctx.createLinearGradient(0, 0, 0, H)
    g.addColorStop(0, '#ff8e9c')
    g.addColorStop(1, '#ff6b81')
    this.roundRect(ctx, 0, 0, W, H, 16)
    ctx.fillStyle = g
    ctx.fill()

    // 内层白卡
    const m = 14
    this.roundRect(ctx, m, m, W - 2 * m, H - 2 * m, 14)
    ctx.fillStyle = '#ffffff'
    ctx.fill()

    ctx.textAlign = 'center'

    // 档位
    ctx.fillStyle = '#ff5a72'
    ctx.font = 'bold 15px sans-serif'
    ctx.fillText((tier.emoji || '') + ' ' + (tier.label || ''), W / 2, m + 46)

    // 小标题
    ctx.fillStyle = '#aaaaaa'
    ctx.font = '13px sans-serif'
    ctx.fillText('你俩的孩子叫', W / 2, m + 94)

    // 大名字
    ctx.fillStyle = '#333333'
    ctx.font = 'bold 44px sans-serif'
    ctx.fillText(r.child_name || '', W / 2, m + 152)

    // 解读（自动换行）
    ctx.fillStyle = '#666666'
    ctx.font = '14px sans-serif'
    ctx.textAlign = 'left'
    this.wrapText(ctx, r.interpretation || '', m + 22, m + 198, W - 2 * (m + 22), 24)

    // 品牌
    ctx.textAlign = 'center'
    ctx.fillStyle = '#d8c4c8'
    ctx.font = '12px sans-serif'
    ctx.fillText('孩子叫啥 · 测测你俩的契合度', W / 2, H - m - 20)
  },

  // 圆角矩形路径
  roundRect(ctx, x, y, w, h, r) {
    ctx.beginPath()
    ctx.moveTo(x + r, y)
    ctx.arcTo(x + w, y, x + w, y + h, r)
    ctx.arcTo(x + w, y + h, x, y + h, r)
    ctx.arcTo(x, y + h, x, y, r)
    ctx.arcTo(x, y, x + w, y, r)
    ctx.closePath()
  },

  // 中文逐字换行
  wrapText(ctx, text, x, y, maxW, lh) {
    let line = ''
    let yy = y
    for (const ch of text.split('')) {
      if (ch === '\n') {
        ctx.fillText(line, x, yy)
        line = ''
        yy += lh
        continue
      }
      const test = line + ch
      if (ctx.measureText(test).width > maxW && line) {
        ctx.fillText(line, x, yy)
        line = ch
        yy += lh
      } else {
        line = test
      }
    }
    if (line) ctx.fillText(line, x, yy)
  },

  // 同一组答案重抽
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
      this.tempPath = '' // 结果变了，作废旧图
      this.setData({ result: res }, () => this.drawCard())
    }).catch(() => {
      wx.hideLoading()
      wx.showToast({ title: '抽取失败', icon: 'none' })
    })
  },

  // 生成图片并存到相册
  saveImage() {
    const that = this
    if (!this.canvasNode) {
      wx.showToast({ title: '卡片生成中…', icon: 'none' })
      return
    }
    wx.canvasToTempFilePath({
      canvas: this.canvasNode,
      success(res) {
        that.tempPath = res.tempFilePath
        wx.saveImageToPhotosAlbum({
          filePath: res.tempFilePath,
          success() {
            wx.showToast({ title: '已存相册，去朋友圈晒吧', icon: 'success' })
          },
          fail(err) {
            const msg = String(err.errMsg || '')
            if (msg.indexOf('auth') > -1 || msg.indexOf('deny') > -1) {
              wx.showModal({
                title: '需要相册权限',
                content: '请在设置里开启「保存到相册」权限',
                confirmText: '去设置',
                success(m) { if (m.confirm) wx.openSetting() }
              })
            } else {
              wx.showToast({ title: '保存失败', icon: 'none' })
            }
          }
        })
      },
      fail() {
        wx.showToast({ title: '图片生成失败', icon: 'none' })
      }
    })
  },

  restart() {
    wx.reLaunch({ url: '/pages/home/home' })
  },

  // 转发：带上生成的卡片图
  onShareAppMessage() {
    const r = this.data.result
    const share = {
      title: `我俩是「${r.tier.label}」，孩子叫${r.child_name}！你也来测测`,
      path: '/pages/home/home'
    }
    if (this.tempPath) share.imageUrl = this.tempPath
    return share
  }
})
