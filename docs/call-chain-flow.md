# 项目调用链流程图示

## 一、启动阶段（程序初始化）

```
┌─────────────────────────────────────────────────────────────────────────────────────────┐
│                              程序启动  →  路由注册（一次性）                                │
└─────────────────────────────────────────────────────────────────────────────────────────┘

     main.go                    routers                      routers/auth                  controllers
         │                         │                              │                            │
         │  1. r := gin.Default()  │                              │                            │
         │ ──────────────────────▶│                              │                            │
         │                         │                              │                            │
         │  2. RegisterRouters(r)  │                              │                            │
         │ ──────────────────────▶│                              │                            │
         │                         │  3. apiGroup := r.Group("/api")                          │
         │                         │ ────────────┐               │                            │
         │                         │             │               │                            │
         │                         │ ◀────────────┘               │                            │
         │                         │                              │                            │
         │                         │  4. auth.RegisterSubRouter(apiGroup)                       │
         │                         │ ───────────────────────────▶│                            │
         │                         │                              │  5. authGroup := g.Group("/auth") │
         │                         │                              │ ────────────┐              │
         │                         │                              │             │              │
         │                         │                              │  6. POST /login  ──────────┼──▶ (待绑定 Login Handler)
         │                         │                              │  7. POST /logout ──────────┼──▶ (待绑定 Logout Handler)
         │                         │                              │ ◀────────────┘              │
         │                         │ ◀───────────────────────────│                            │
         │                         │                              │                            │
         │  8. r.Run(config.Port)  │                              │                            │
         │ ──────────────────────▶│     Gin 监听端口，等待请求    │                            │
         │                         │                              │                            │
```

---

## 二、请求阶段（HTTP 请求处理）

```
┌─────────────────────────────────────────────────────────────────────────────────────────┐
│                          客户端请求  →  响应返回（每次请求）                                │
└─────────────────────────────────────────────────────────────────────────────────────────┘

    客户端               Gin 路由引擎            routers/auth            controllers
       │                      │                      │                      │
       │  POST /api/auth/login                         │                      │
       │ ────────────────────▶│                      │                      │
       │                      │  匹配已注册的路由      │                      │
       │                      │ ───────────┐         │                      │
       │                      │            │         │                      │
       │                      │ ◀───────────         │                      │
       │                      │                      │                      │
       │                      │  调用绑定的 Handler   │                      │
       │                      │ ──────────────────────────────────────────▶│
       │                      │                      │      controllers.Login(c)  │
       │                      │                      │      - 解析请求参数    │
       │                      │                      │      - 业务逻辑验证    │
       │                      │                      │      - 查库/写库      │
       │                      │                      │      - 生成 JWT      │
       │                      │                      │      - 返回 JSON     │
       │                      │ ◀──────────────────────────────────────────│
       │  { "token": "..." }  │                      │                      │
       │ ◀───────────────────│                      │                      │
       │                      │                      │                      │
```

---

## 三、完整层级结构图（Mermaid）

```mermaid
flowchart TB
    subgraph 起点
        A[main.go<br/>程序入口]
    end

    subgraph 路由层
        B[routers/routers.go<br/>RegisterRouters]
        C[routers/auth/auth.go<br/>RegisterSubRouter]
    end

    subgraph 业务层
        D[controllers<br/>Login / Logout 等 Handler]
    end

    subgraph 路由路径
        E["/api"]
        F["/api/auth"]
        G["/api/auth/login"]
        H["/api/auth/logout"]
    end

    A -->|"1. 创建 r = gin.Default()"| B
    B -->|"2. 传递 r"| B
    B -->|"3. apiGroup = r.Group('/api')"| E
    B -->|"4. 调用"| C
    C -->|"5. authGroup = apiGroup.Group('/auth')"| F
    C -->|"6. 注册路由"| G
    C -->|"7. 注册路由"| H
    G -.->|"8. 绑定 Handler（待实现）"| D
    H -.->|"9. 绑定 Handler（待实现）"| D

    style A fill:#e1f5fe
    style B fill:#fff3e0
    style C fill:#fff3e0
    style D fill:#e8f5e9
```

---

## 四、目录与职责对应表

| 层级 | 路径 | 职责 | 关键函数/行为 |
|------|------|------|---------------|
| 入口 | `main.go` | 启动、初始化、注册路由、监听端口 | `routers.RegisterRouters(r)` |
| 路由中枢 | `routers/routers.go` | 组织子模块、创建 API 前缀 | `apiGroup := r.Group("/api")` |
| 功能子路由 | `routers/auth/auth.go` | 认证相关路由 | `RegisterSubRouter` → `POST /login`, `POST /logout` |
| 业务逻辑 | `controllers/` | 处理请求、业务逻辑、返回响应 | `Login`, `Logout`（待实现） |

---

## 五、扩展新模块时的流程

以新增 `user` 模块为例：

```
routers/routers.go
    └── apiGroup := r.Group("/api")
            ├── auth.RegisterSubRouter(apiGroup)   → /api/auth/*
            └── user.RegisterSubRouter(apiGroup)   → /api/user/*  （新增）

routers/user/user.go
    └── RegisterSubRouter(apiGroup)
            └── userGroup := apiGroup.Group("/user")
                    ├── GET  /profile  → controllers.GetProfile
                    └── PUT  /profile  → controllers.UpdateProfile
```
