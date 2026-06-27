# 取名盲盒 · 后端

Go + Gin 分层服务。设计原则「内容即数据」：题库/名字/谐音/判词/概率全存数据库，丰富内容只改数据、不改代码。

## 目录结构

```
backend/
├── main.go              入口：读配置 → 连库 → 写种子 → 启动
├── config/              环境变量配置
├── model/               10 张表的 GORM 结构（内容表 + 业务表）
├── store/               数据库读写层
├── service/             ★评分引擎 + 抽名引擎 + 文案渲染（核心）
│   └── engine_test.go   三组 demo 场景单测
├── handler/             接口逻辑：login / questions / divine / history
├── middleware/          鉴权中间件
├── auth/                轻量签名 token（HMAC，无需 JWT 依赖）
├── wechat/              code 换 openid（未配 AppID 走 dev 模式）
├── router/              路由注册
└── seed/                首次启动写入 demo 种子数据（幂等）
```

## 本地运行

1. 确保 Docker 里 MySQL 已起，并**创建数据库**：
   ```sql
   CREATE DATABASE make_a_name DEFAULT CHARSET utf8mb4;
   ```
2. 若你的 MySQL 账号/密码不是 `root/root`，设置环境变量（否则可跳过）：
   ```bash
   export MYSQL_DSN='用户:密码@tcp(127.0.0.1:3306)/make_a_name?charset=utf8mb4&parseTime=True&loc=Local'
   ```
3. 启动（首次会自动建表 + 灌入种子数据）：
   ```bash
   go run .
   ```
4. 跑测试：
   ```bash
   go test ./...
   ```

## 接口速览

| 方法 + 路径 | 作用 | 鉴权 |
|---|---|---|
| `GET  /api/health` | 健康检查 | 否 |
| `POST /api/login` | code 换 openid → token | 否 |
| `GET  /api/questions?scope=full` | 拉题库（赋分不下发） | 是 |
| `POST /api/divine` | 核心：姓名+答案 → 档位/名字/解读 | 是 |
| `POST /api/divine/reroll` | 同输入重抽 | 是 |
| `GET  /api/history` | 历史测算记录 | 是 |

> 鉴权：请求头 `Authorization: Bearer <token>`。本地未配微信 AppID 时，`/api/login` 用任意 code 即可拿到 dev token。

## 联调示例

```bash
# 1. 拿 token（dev 模式）
curl -s localhost:8080/api/login -X POST -H 'Content-Type: application/json' -d '{"code":"test"}'

# 2. 测算（把 <TOKEN> 换成上一步返回的）
curl -s localhost:8080/api/divine -X POST \
  -H 'Authorization: Bearer <TOKEN>' -H 'Content-Type: application/json' \
  -d '{"surname_a":"王","name_a":"小明","surname_b":"刘","name_b":"亦菲","answers":[1,5,9],"child_surname":"王"}'
```
