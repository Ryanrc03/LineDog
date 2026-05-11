# LineDog Building Plan

## 0. 当前目标

先做一个能在本机跑通的最小版本，用于验证双人宠物状态同步流程。

第一步重点：

- 后端：Go 本地服务。
- 前端：Vite + React + TypeScript。
- 数据：先用内存存储，后续再接 PostgreSQL。
- 宠物资源：GIF / 图片先不用真实素材，先用文字占位。
- Git / 发布 / CI：先用文字占位记录流程，不作为第一步实现内容。
- 运行环境：全部放在 `D:\code\devapps\LineDog`，不要把项目环境配置到 C 盘。

## 1. 本地测试闭环

第一阶段只验证本地浏览器里的 A / B 两个用户是否能互相看到状态变化。

本地结构：

```text
Browser A  <----WebSocket---->  Go Server  <----WebSocket---->  Browser B
```

本地端口：

- Backend: `http://localhost:8080`
- Frontend: `http://localhost:5173`
- WebSocket: `ws://localhost:8080/ws?user_id=xxx`

第一阶段不做：

- 不做真实登录。
- 不接远程服务器。
- 不做 Wails / macOS 打包。
- 不做公网访问。
- 不强依赖 PostgreSQL。
- 不接真实 GIF 素材。

## 2. 技术栈

### Backend

- Go
- REST API
- WebSocket
- 内存 store

### Frontend

- Vite
- React
- TypeScript

前端核心类型先固定：

```ts
type Character = "xiaobai" | "xiaojimao";
type PetStatus = "sleeping" | "working" | "eating" | "walking";

type PartnerStatusUpdatedMessage = {
  type: "partner_status_updated";
  partner_character: Character;
  partner_status: PetStatus;
};
```

## 3. 目录结构

```text
LineDog/
  backend/
    cmd/server/main.go
    internal/
      api/
      realtime/
      store/
      models/
  frontend/
    src/
      pages/
        SetupPage.tsx
        DashboardPage.tsx
      components/
        PetView.tsx
        StatusButtons.tsx
      lib/
        api.ts
        websocket.ts
      types.ts
  desktop/
    README.md
  buildingplan.md
  linedog_mac_mvp.md
```

## 4. Phase 1: Go 后端本地测试

目标：先跑通用户、配对、状态更新、WebSocket 推送。

API：

```http
POST /api/users
GET  /api/users/:id
POST /api/pairs/create
POST /api/pairs/join
POST /api/status
GET  /api/partner/status?user_id=xxx
GET  /ws?user_id=xxx
```

内存数据：

- `users`: 保存用户 ID、昵称、角色。
- `pairs`: 保存两个用户的配对关系。
- `current_status`: 保存每个用户当前状态。
- `connections`: 保存在线 WebSocket 连接。

后端验收：

- `curl` 可以创建两个用户。
- A 创建 pair code，B 可以加入。
- A 调用 `POST /api/status` 修改状态。
- B 的 WebSocket 收到 `partner_status_updated`。
- B 修改状态后，A 也能收到推送。

## 5. Phase 2: React + TypeScript 前端本地测试

页面：

- `SetupPage`
  - 选择角色：`xiaobai` / `xiaojimao`
  - 创建配对码
  - 输入配对码加入
- `DashboardPage`
  - 显示自己的角色
  - 显示自己的状态按钮
  - 显示对方角色
  - 显示对方状态

组件：

- `PetView`
  - 第一阶段不用真实 GIF。
  - 用文字占位，例如：`xiaobai is working`。
  - 后续再替换成 GIF / WebP。
- `StatusButtons`
  - `sleeping`
  - `working`
  - `eating`
  - `walking`

前端验收：

- 打开两个浏览器窗口。
- A 选择 `xiaobai`。
- B 选择 `xiaojimao`。
- A 创建配对码。
- B 输入配对码加入。
- A 点击 `working`，B 页面显示 `xiaobai is working`。
- B 点击 `sleeping`，A 页面显示 `xiaojimao is sleeping`。

## 6. Phase 3: 宠物预览占位

第一阶段只用文字，不引入真实资源。

占位显示规则：

```text
{character} is {status}
```

示例：

```text
xiaobai is sleeping
xiaojimao is working
```

后续替换规则：

- `xiaobai + sleeping` -> sleeping GIF
- `xiaobai + working` -> working GIF
- `xiaojimao + eating` -> eating GIF
- `xiaojimao + walking` -> walking GIF

## 7. Phase 4: Docker / PostgreSQL

本地功能跑通后再接 PostgreSQL。

Docker 只用于本地数据库：

- 数据库：PostgreSQL
- 数据目录：`D:\code\devapps\LineDog\.data\postgres`
- 不把数据库数据放到 C 盘。

表结构后续再实现：

- `users`
- `pairs`
- `current_status`

## 8. Phase 5: 局域网 / 公网测试

本地双窗口测试通过后，再做跨设备测试。

候选方案：

- 局域网 IP
- Tailscale / ZeroTier
- Cloudflare Tunnel / ngrok

第一阶段不处理这些，只保留文字占位。

## 9. Phase 6: Wails / macOS App

Web MVP 稳定后，再考虑 Wails。

待确认：

- 是否复用同一套 React 前端。
- 后端是内嵌还是连接远端服务。
- GIF / WebP 资源如何打包。
- macOS 菜单栏 / 窗口行为。

第一阶段不实现，只保留文字占位。

## 10. Git / 发布流程占位

第一阶段先不做复杂 Git 流程。

先用文字记录：

- 本地改动完成后再确认是否初始化 Git。
- 暂不配置 GitHub Actions。
- 暂不配置自动发布。
- 暂不配置 Docker image 发布。

后续需要时再补：

- commit 规范
- branch 规范
- PR 检查
- release 流程

## 11. 第一阶段完成标准

第一阶段完成时，需要满足：

- 后端能本地启动。
- 前端能本地启动。
- 两个浏览器窗口能完成配对。
- 任一用户修改状态后，对方页面能实时更新。
- 宠物显示先用文字占位。
- 所有环境、缓存、数据都留在 `D:\code\devapps\LineDog` 下。

github：git@github.com:Ryanrc03/LineDog.git
