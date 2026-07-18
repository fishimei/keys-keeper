# Keys Keeper

自托管 API Key 库存柜：按平台入库，按数量取出并复制。单管理员，SQLite，Gin 后端，单二进制部署。

## 快速开始

```bash
# 1. 构建前端
cd web && npm install && npm run build && cd ..

# 2. 配置
cp config.example.json config.json
# 编辑 password / listen

# 3. 运行
go run ./cmd/server -config config.json
# 或
go build -o keys_keeper ./cmd/server
./keys_keeper -config config.json
```

浏览器打开 `http://127.0.0.1:8787`，用 `config.json` 里的密码登录。

## 配置

见 `config.example.json`：

| 字段 | 说明 |
|------|------|
| `password` | 登录密码（明文或 bcrypt 哈希 `$2a$...`） |
| `listen` | 监听地址，生产建议 `127.0.0.1:8787` |
| `dataDir` | 数据目录，内含 `keys.db` |
| `sessionHours` | Session 有效小时数 |
| `lowStockThreshold` | 低库存阈值 |

## 管理员 API Key

登录后在「设置」生成。请求头：

```http
Authorization: Bearer kk_admin_xxx
```

也支持 `X-Api-Key`。

### 示例

```bash
# 创建平台
curl -s -X POST http://127.0.0.1:8787/api/platforms \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"name":"OpenAI"}'

# 入库
curl -s -X POST http://127.0.0.1:8787/api/platforms/1/keys/import \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"text":"k1\nk2\nk3"}'

# 取出
curl -s -X POST http://127.0.0.1:8787/api/platforms/1/take \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"count":2,"format":"lines"}'
```

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/login` | `{ "password" }` |
| POST | `/api/logout` | |
| GET | `/api/me` | 登录状态 / API Key 是否启用 |
| GET/POST | `/api/platforms` | 列表 / 创建 |
| PATCH/DELETE | `/api/platforms/:id` | 更新 / 删除（有 key 时禁止删） |
| POST | `/api/platforms/:id/keys/import` | `{ "text" }` |
| POST | `/api/platforms/:id/take` | `{ "count", "format" }` format: `lines`/`csv`/`json` |
| GET | `/api/stats` | 报告 |
| POST/DELETE | `/api/settings/api-key` | 生成或轮换 / 清除（需网页 Session） |

鉴权：Session Cookie **或** API Key。

## 部署（HTTPS）

对外只暴露反代 443，Go 监听本机。

### systemd

`/etc/systemd/system/keys-keeper.service`：

```ini
[Unit]
Description=Keys Keeper
After=network.target

[Service]
Type=simple
User=keyskeeper
WorkingDirectory=/opt/keys_keeper
ExecStart=/opt/keys_keeper/keys_keeper -config /opt/keys_keeper/config.json
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
```

### Caddy

```
keys.example.com {
  reverse_proxy 127.0.0.1:8787
}
```

### Nginx

```nginx
server {
  listen 443 ssl http2;
  server_name keys.example.com;
  # ssl_certificate ...;
  location / {
    proxy_pass http://127.0.0.1:8787;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto https;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
  }
}
```

定期备份 `data/`。禁止公网无 TLS 裸奔。

## 目录

```
cmd/server/        入口
internal/          auth / config / db / handlers / model
web/               Vue3 前端（构建产物 embed）
config.example.json
```
