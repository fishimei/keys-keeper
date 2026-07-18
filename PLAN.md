# Keys Keeper 实现计划

## 1. 产品定位

自托管的 **API Key 库存柜**：按平台存 key，需要时选平台、输入数量、一键领走并复制。领走即从可用库存移除。

部署目标：Linux 服务器，公网 HTTPS 访问，手机优先使用。

---

## 2. 已定规则

| 项 | 定案 |
|----|------|
| 平台 | 用户手动创建，无内置列表 |
| 取出 | 选平台 → 输入数量 N → 领走 N 条 → 复制 |
| 扣减 | 可用库存 −N；key 状态变为已领用 |
| 额度 / 账号 | 不做 |
| 形态 | Web，手机优先 |
| 技术 | Go 后端 + TypeScript 前端 |
| 存储 | SQLite |
| 认证 | `config.json` 登录密码 + 登录后可设置管理员 API Key |
| 部署 | 服务器单二进制 + 反代 HTTPS |

### 取出语义（consume）

- 一次 take N = 从该平台 `available` 池取出 N 条
- 事务内完成：不足 N 则整单失败，一条都不扣
- 返回 N 条 key，前端按格式复制
- 默认策略：FIFO（先入库先领）

---

## 3. 技术选型

| 层 | 选择 | 说明 |
|----|------|------|
| 后端 | Go 1.22+ | 单二进制，部署简单 |
| 路由 | Gin | |
| DB | SQLite | 几百～几千 key 足够；单管理员 |
| 前端 | Vue 3 + Vite + TypeScript | 移动优先 UI |
| 样式 | Tailwind 或 UnoCSS | 自研组件，不做笨重后台风 |
| 静态资源 | Go `embed` | 部署尽量「一个二进制 + config + data」 |
| 反代 | Caddy 或 Nginx | TLS 终止 |

不选 Postgres/Redis/多用户体系。除非明确要多实例水平扩展，否则不升级数据库。

---

## 4. 认证与管理员 API Key

### 4.1 浏览器登录（人用）

- 密码配置在 `config.json`
- 建议存哈希（argon2/bcrypt）；若配置为明文，启动时读入比对，文档提醒生产环境改强密码
- 登录成功后发 `HttpOnly; Secure; SameSite=Lax` Cookie Session
- 除登录外，页面相关 API 均需有效 Session

### 4.2 管理员 API Key（程序 / 脚本用）

登录进入 Web 后，可在「设置」中：

1. **生成**管理员 API Key（只在生成时完整展示一次）
2. **轮换**（作废旧 key，生成新 key）
3. **清除**（禁用 API 访问，仅保留网页登录）

用途：注册机、脚本、curl 通过 HTTP Header 调用导入 / 取出 / 查询等接口，无需走浏览器 Cookie。

#### 存储

- DB 或独立表只存 **哈希**，不存明文
- 可存 `prefix`（如前 8 位）便于界面识别「当前是哪把」
- 字段示例：`api_key_hash`、`api_key_prefix`、`api_key_created_at`

#### 请求方式

```http
Authorization: Bearer <admin_api_key>
```

或：

```http
X-Api-Key: <admin_api_key>
```

二选一即可，实现时统一一种并写进 README；推荐 `Authorization: Bearer`。

#### 鉴权优先级

1. 有效 Session Cookie → 视为已登录管理员
2. 否则校验 API Key
3. 都失败 → 401

网页登录与 API Key **权限相同**（单管理员模型，不做 RBAC）。

#### 安全

- 生成后明文只显示一次；之后界面仅显示 prefix
- 登录限速；API Key 校验失败也限速
- 日志禁止打印完整密码或完整 API Key / 完整业务 key
- 必须 HTTPS 部署

---

## 5. 数据模型

### `platforms`

| 字段 | 说明 |
|------|------|
| id | 主键 |
| name | 唯一名称 |
| note | 可选备注 |
| color | 可选卡片颜色 |
| created_at | |

### `keys`

| 字段 | 说明 |
|------|------|
| id | 主键 |
| platform_id | 外键 |
| value | key 正文 |
| status | `available` / `taken` |
| created_at | 入库时间 |
| taken_at | 领用时间，可空 |
| take_batch_id | 所属取出批次，可空 |

唯一约束：`(platform_id, value)`。

### `take_batches`

| 字段 | 说明 |
|------|------|
| id | 批次主键 |
| platform_id | |
| count | 取出数量 |
| format | 复制格式快照 |
| created_at | |
| via | `web` / `api`（可选） |

### `admin_settings`（或单行配置表）

| 字段 | 说明 |
|------|------|
| api_key_hash | 可空；空表示未启用 API Key |
| api_key_prefix | 展示用 |
| api_key_created_at | 可空 |

不做：email、password、remaining 额度等字段。

---

## 6. 功能范围

### 6.1 一期（上线可用）

**后端**

- [ ] 读取 `config.json`，初始化 SQLite
- [ ] 登录 / 登出 / Session
- [ ] 管理员 API Key：生成 / 轮换 / 清除 / 鉴权中间件
- [ ] 平台：创建、列表、改名/备注、删除（有 key 时需确认策略：禁止删或级联）
- [ ] 入库：按平台批量粘贴（一行一个），去重统计
- [ ] 取出：事务 take N，支持格式参数
- [ ] 统计：各平台可用/已取/总计；近 7 日取出量；低库存阈值

**前端（手机优先）**

- [ ] 登录页
- [ ] 首页：平台卡片（大数字可用库存）
- [ ] 取出页：选平台 → 输数量 → 选格式 → 取出并复制 → 结果页
- [ ] 入库页：选平台 → 大文本框 → 预览行数 → 导入结果
- [ ] 设置页：退出登录；生成/轮换/清除 API Key；展示 prefix
- [ ] 报告入口（可放首页下方或设置旁）
- [ ] 复制失败兜底：可全选文本框

**复制格式（一期）**

- 一行一个（默认）
- 逗号分隔
- JSON 数组

**部署**

- [ ] 单二进制构建
- [ ] `config.example.json`
- [ ] README：systemd + Caddy/Nginx HTTPS
- [ ] `data/` 与真实 config 进 `.gitignore`

### 6.2 二期

- 取出历史（按批次；列表默认打码，仅显示前后缀）
- 最近一批「放回库存」
- 平台排序 / 置顶
- 导出备份（available / 全量）
- 低库存高亮更醒目

### 6.3 三期（按需）

- TOTP 二次验证
- Docker 包装
- Webhook / 通知低库存
- 最小 CLI（可选，非主路径）

---

## 7. API 设计

鉴权：Session **或** 管理员 API Key。

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/login` | body: `{ password }` |
| POST | `/api/logout` | |
| GET | `/api/me` | 登录状态；可返回是否已配置 api key（仅 prefix/布尔） |
| GET | `/api/platforms` | 列表（含 available/taken 计数） |
| POST | `/api/platforms` | `{ name, note?, color? }` |
| PATCH | `/api/platforms/:id` | 更新 |
| DELETE | `/api/platforms/:id` | 删除 |
| POST | `/api/platforms/:id/keys/import` | `{ text }` 多行 key |
| POST | `/api/platforms/:id/take` | `{ count, format }` |
| GET | `/api/stats` | 报告数据 |
| POST | `/api/settings/api-key` | 生成或轮换，响应含一次性明文 |
| DELETE | `/api/settings/api-key` | 清除 |

### 取出请求示例

```http
POST /api/platforms/1/take
Authorization: Bearer kk_admin_xxx
Content-Type: application/json

{ "count": 10, "format": "lines" }
```

### 取出响应示例

```json
{
  "batchId": 42,
  "count": 10,
  "format": "lines",
  "keys": ["k1", "k2"],
  "text": "k1\nk2"
}
```

`text` 为已按 format 拼好的字符串，方便客户端直接复制。

### 导入响应示例

```json
{
  "added": 95,
  "skippedDuplicate": 5,
  "invalid": 0
}
```

---

## 8. UI 信息架构

```
底部导航：
  首页(库存) | 取出 | 入库 | 设置
```

### 页面要点

| 页面 | 要点 |
|------|------|
| 登录 | 单密码框，大按钮，无多余装饰 |
| 首页 | 平台卡片网格；可用数超大字号；点卡片快捷「取出/入库」 |
| 取出 | 大号数字输入；主按钮固定底部安全区；成功进结果全屏 |
| 入库 | 大文本框；显示将导入行数；结果：新增/跳过 |
| 设置 | API Key 管理、退出、简单说明部署注意 |

### 交互标准

- 主按钮高度适合拇指点击
- 取出按钮防连点（loading 禁用）
- 成功有明确 toast / 结果态
- 竖屏完整可用；适配 `safe-area-inset`
- 空状态引导：无平台时引导创建

视觉：中性/深色底 + 高对比主操作色；像库存操作台，不像企业后台表格。

---

## 9. 配置

### `config.example.json`

```json
{
  "password": "change-me",
  "listen": "127.0.0.1:8787",
  "dataDir": "./data",
  "sessionHours": 168,
  "lowStockThreshold": 5
}
```

- 对外只暴露反代 443，Go 监听本机端口
- 数据库路径：`{dataDir}/keys.db`
- 密码与 API Key 均不入库明文（API Key 必哈希；登录密码建议哈希）

---

## 10. 目录结构

```
keys_keeper/
  PLAN.md
  README.md
  config.example.json
  cmd/server/main.go
  internal/
    auth/          # session + api key
    config/
    db/
    handlers/
    model/
  web/             # Vue3 + TS
  data/            # gitignore，运行时
  .gitignore
```

---

## 11. 部署形态

```
手机/电脑 ──HTTPS──► Caddy/Nginx ──► keys_keeper (127.0.0.1:8787)
                                        │
                                   data/keys.db
                                   config.json
```

1. 构建前端 → 嵌入 Go 或放入 `static/`
2. `go build -o keys_keeper ./cmd/server`
3. systemd 保活
4. 反代 + 自动 HTTPS
5. 定期备份 `data/`

---

## 12. 明确不做（一期）

- 内置平台字典、注册机 accounts 字段、额度模型
- 多用户 / 角色权限
- 复杂 CLI 作为主产品
- Postgres、Redis、消息队列
- 公网无 TLS 裸奔部署（文档禁止）

---

## 13. 实现顺序

1. **骨架**：config、SQLite 迁移、main 启动、健康检查  
2. **鉴权**：登录 Session + 设置页 API Key 生成/校验中间件  
3. **平台 + 导入 + 取出事务**（API 用 curl/API Key 可测通）  
4. **stats**  
5. **前端四页 + 复制链路**  
6. **embed 静态资源、打磨手机 UI**  
7. **部署文档与 example config**  
8. **自测清单**（见下）后标记一期完成  

---

## 14. 验收清单（一期）

- [ ] 服务器 HTTPS 打开登录页，错误密码被拒，正确密码进入
- [ ] 创建平台 → 粘贴 100 行 key → 显示新增 100
- [ ] 取出 10 个 → 可用变 90 → 剪贴板/结果区一行一个
- [ ] 可用不足时 take 失败，库存不变
- [ ] 设置页生成 API Key → 用 `Authorization: Bearer` 调用 import/take 成功
- [ ] 轮换后旧 Key 401；清除后仅网页 Session 可用
- [ ] 未登录且无 API Key 访问业务接口 401
- [ ] 手机竖屏：底部导航、取出主路径 ≤ 3～4 步完成
- [ ] 双击取出不产生双倍扣减

---

## 15. 风险与对策

| 风险 | 对策 |
|------|------|
| 连点双 take | 前端禁用 + DB 事务 |
| API Key 泄露 | 只存哈希、可轮换、HTTPS、日志打码 |
| iOS 复制不稳 | 结果页提供全选文本 |
| 误删平台 | 有 key 禁止删除或二次确认 |
| 磁盘损坏 | 备份 `dataDir` |

---

## 16. 一句话总结

**Go 管库存与鉴权，Vue 管手机操作台；网页用密码登录，脚本用登录后下发的管理员 API Key；平台自建，取出即减数量，SQLite 单库，服务器 HTTPS 部署。**
