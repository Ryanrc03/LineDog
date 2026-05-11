# 线条小狗 Mac MVP 方案

## 1. MVP 目标

做一个 **只支持 macOS 的最小可用版本**：

- 两个用户分别选择自己的角色：`小白` / `小鸡毛`
- 每个人都能在自己的 dashboard 里设置当前状态：
  - `sleeping`
  - `working`
  - `eating`
  - `walking`
- 状态修改后，另一方 Mac 桌面上的小狗会**实时切换动图**
- 默认界面先做成：
  - **我选择小鸡毛 → 我的桌面主要显示小白在干什么**
  - **小白那边主要显示小鸡毛在干什么**
- 后续再加一个切换项：
  - `只显示对方`
  - `同时显示两只小狗`

这个 MVP 的核心不是聊天，而是验证：

> 对方的状态以一只会动的小狗的形式常驻在桌面上，是否真的会带来陪伴感。

---

## 2. 平台范围

### 第一版只做

- **macOS 桌面端**

### 第一版不做

- iPhone / Android
- Windows
- 聊天
- 图片分享
- 自动识别状态
- 复杂账号系统

先把最核心的 `状态设置 → 实时同步 → 桌面展示` 跑通。

---

## 3. 技术选型

## 3.1 桌面端

### 推荐：Wails + React + TypeScript

- **Wails**：负责把 Go 和 Web 前端打包成 macOS 桌面 App
- **React + TypeScript**：负责 dashboard、设置页、桌面小狗 UI
- **CSS / Tailwind**：做简单样式

选择它的原因：

- 你本来就想用 **Go**
- Wails 本身就是“用 Go + Web 技术写桌面应用”的框架，适合做轻量 Mac App
- 后续可以做透明窗口、无边框窗口、菜单栏、桌面常驻等能力

---

## 3.2 后端

### 推荐：Go + PostgreSQL + WebSocket

- **Go**：REST API + WebSocket 服务
- **PostgreSQL**：存用户、配对关系、当前状态
- **WebSocket**：做状态实时同步

WebSocket 的作用：

- 小白把状态从 `sleeping` 改成 `working`
- 服务器立刻把这个变更推给小鸡毛
- 小鸡毛桌面的狗立刻从睡觉 GIF 切到工作 GIF

---

## 3.3 素材格式

### MVP 阶段可以先用 GIF

例如：

```text
assets/
  xiaobai/
    sleeping.gif
    working.gif
    eating.gif
    walking.gif
  xiaojimao/
    sleeping.gif
    working.gif
    eating.gif
    walking.gif
```

### 后续更推荐

- `APNG / WebP`：更轻
- `Lottie / Rive`：更适合做可交互、可扩展的桌面宠物

MVP 先用 GIF 是为了最快验证产品感觉。

---

## 4. 核心交互流程

## 4.1 首次进入

1. 用户打开 App
2. 选择自己的角色：
   - 小白
   - 小鸡毛
3. 输入一个配对码，和另一个用户绑定
4. 绑定后进入 dashboard

---

## 4.2 Dashboard

Dashboard 中只保留最基本功能：

### 我的信息

- 我的角色：小鸡毛
- 当前状态：`working`

### 设置我的状态

按钮：

- 睡觉
- 工作
- 吃饭
- 散步

点击后：

1. 前端调用后端 API 更新我的状态
2. 后端写入数据库
3. 后端通过 WebSocket 推送给已绑定的另一方
4. 对方桌面小狗切换动画

---

## 4.3 桌面展示

### MVP 默认模式：只显示对方

举例：

- 我是小鸡毛
- 我桌面上显示的是：`小白正在工作`
- 对方是小白
- 对方桌面上显示的是：`小鸡毛正在睡觉`

### 后续可扩展模式：同时显示两只

比如右下角：

```text
小白：working
小鸡毛：sleeping
```

或者两只狗一起待在桌面上。

### MVP 建议

第一版先做：

> **默认只显示对方**

因为这样产品概念最纯，视觉也最不乱。`同时显示两只` 可以放在设置项里作为第二阶段功能。

---

## 5. 是否需要服务器？

## 5.1 如果只是你自己本地做 demo

### 不需要真正的远程服务器

你可以：

- 在自己电脑上同时开两个客户端窗口
- 或者一个客户端 + 一个本地 dashboard 页面
- 后端也跑在本机 `localhost`

这样就能演示：

> 小白在 dashboard 里改状态，小鸡毛桌面的狗立刻变化。

这种方式适合：

- 开发
- 自己看效果
- 做第一版演示视频

---

## 5.2 如果两个人真的在两台不同电脑上使用

### 需要服务器

原因很简单：

- 你和对方在不同网络
- 对方电脑需要随时收到你的状态变化
- 需要有一个公共中转点来保存状态、维护配对关系、转发实时消息

### MVP 最简单的线上架构

```text
Mac App A  <----WebSocket---->  Go Server  <----WebSocket---->  Mac App B
                                  |
                                  v
                              PostgreSQL
```

### 为什么不建议第一版做纯 P2P

理论上可以做 P2P，但第一版会多很多麻烦：

- NAT 穿透
- 两边都要在线
- 网络不稳定
- 断线重连更复杂
- 状态持久化麻烦

所以 MVP 最稳妥的方案是：

> **开发时本地跑服务器，真实使用时部署一个很小的线上服务器。**

---

## 6. 最小数据模型

## 6.1 users

| 字段 | 类型 | 说明 |
|---|---|---|
| id | uuid | 用户 ID |
| name | text | 昵称 |
| character | text | `xiaobai` / `xiaojimao` |
| current_status | text | `sleeping` / `working` / `eating` / `walking` |
| created_at | timestamp | 创建时间 |

## 6.2 pairs

| 字段 | 类型 | 说明 |
|---|---|---|
| id | uuid | 配对关系 ID |
| user_a_id | uuid | 用户 A |
| user_b_id | uuid | 用户 B |
| pair_code | text | 绑定码 |
| created_at | timestamp | 创建时间 |

---

## 7. 最小接口设计

## 7.1 创建 / 获取用户

```http
POST /api/users
GET  /api/users/:id
```

## 7.2 绑定关系

```http
POST /api/pairs/create
POST /api/pairs/join
```

## 7.3 更新状态

```http
POST /api/status
```

请求体：

```json
{
  "user_id": "xxx",
  "status": "working"
}
```

## 7.4 获取配对对象当前状态

```http
GET /api/partner/status?user_id=xxx
```

返回：

```json
{
  "partner_character": "xiaobai",
  "partner_status": "working"
}
```

## 7.5 WebSocket

```text
/ws?user_id=xxx
```

服务端推送消息：

```json
{
  "type": "partner_status_updated",
  "partner_character": "xiaobai",
  "partner_status": "working"
}
```

---

## 8. 前端页面结构

## 8.1 Setup Page

- 选择自己的角色
- 创建配对 / 输入配对码

## 8.2 Dashboard Page

- 展示我的角色
- 展示我的当前状态
- 4 个状态按钮
- 展示对方当前状态

## 8.3 Desktop Pet Window

- 透明背景
- 无边框
- 默认显示对方角色动图
- 收到 WebSocket 消息后立即换 GIF
- 鼠标悬浮时显示：
  - `小白正在工作`

---

## 9. 目录结构建议

```text
linedog/
  frontend/
    src/
      pages/
        SetupPage.tsx
        DashboardPage.tsx
      components/
        PetView.tsx
        StatusButtons.tsx
      assets/
        xiaobai/
          sleeping.gif
          working.gif
          eating.gif
          walking.gif
        xiaojimao/
          sleeping.gif
          working.gif
          eating.gif
          walking.gif
  backend/
    cmd/server/main.go
    internal/
      api/
      websocket/
      models/
      store/
  desktop/
    wails.json
  README.md
```

---

## 10. MVP 开发顺序

## Phase 1：纯本地演示

目标：先让你自己看到产品感觉。

- 做出 Wails Mac App
- 先不接数据库
- dashboard 中点击状态按钮
- 桌面小狗同步切换 GIF
- 本地模拟两只角色

完成标准：

> 在一台 Mac 上，点“小白工作”，另一只狗的展示立刻变成工作动画。

---

## Phase 2：本地后端 + 两个客户端

- Go 后端跑在 localhost
- 两个客户端分别以小白 / 小鸡毛身份登录
- 用 WebSocket 实时同步

完成标准：

> 在同一台 Mac 上开两个 App，A 改状态，B 实时看到变化。

---

## Phase 3：线上服务器

- 部署 Go Server
- 接 PostgreSQL
- 两台不同 Mac 真实同步

完成标准：

> 两个人在不同地方使用时，状态能实时同步。

---

## 11. 第一版明确不做的事情

- 不做聊天
- 不做好友系统
- 不做多用户群组
- 不做定位
- 不做自动状态检测
- 不做复杂登录
- 不做 iOS / Android
- 不做支付

---

## 12. 最终 MVP 定义

一个用户打开 Mac App 后：

1. 选择自己是小白还是小鸡毛
2. 和另一个用户配对
3. 在 dashboard 里点击自己的状态
4. 对方桌面上的小狗在几乎实时的情况下切换动画

只要这件事跑通，这个产品就已经有了第一版灵魂。

