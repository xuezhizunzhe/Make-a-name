// Package wechat 封装微信小程序登录（code 换 openid）。
package wechat

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// Client 微信小程序客户端。
type Client struct {
	AppID  string
	Secret string
}

// New 构造客户端。
func New(appID, secret string) *Client {
	return &Client{AppID: appID, Secret: secret}
}

// Code2OpenID 用 wx.login 的 code 换 openid。
// 未配置 AppID/Secret 时走 dev 模式，返回与 code 绑定的固定 openid，便于本地联调。
func (c *Client) Code2OpenID(code string) (string, error) {
	if c.AppID == "" || c.Secret == "" {
		return "dev_openid_" + code, nil
	}
	api := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		url.QueryEscape(c.AppID), url.QueryEscape(c.Secret), url.QueryEscape(code),
	)
	resp, err := http.Get(api)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var r struct {
		OpenID  string `json:"openid"`
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", err
	}
	if r.ErrCode != 0 || r.OpenID == "" {
		return "", errors.New("wechat code2session failed: " + r.ErrMsg)
	}
	return r.OpenID, nil
}
