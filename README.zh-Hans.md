# app

[English](README.md)

一个具有 Servlet 生命周期管理的可插拔 Web 应用框架。

## 特性

- **Servlet 生命周期管理** - 自动排序的初始化、启动、停止阶段
- **事件驱动架构** - Servlet 可以监听和响应其他 Servlet 的生命周期事件
- **依赖管理** - 使用 `Watchs()` 表达 Servlet 之间的启动依赖关系
- **优雅关闭** - 正确的清理和关闭顺序
- **路由注册** - 集中式路由注册，支持中间件
- **并发安全** - 整个框架的线程安全操作

## 安装

```bash
go get go-slim.dev/app
```

## 快速开始

```go
package main

import (
    "net"
    "go-slim.dev/app"
    "go-slim.dev/slim"
)

// 定义一个 Servlet
type MyServlet struct{}

func (s *MyServlet) Name() string     { return "my-servlet" }
func (s *MyServlet) Priority() int    { return 10 }

func (s *MyServlet) Init(ctx *app.InitialContext) error {
    // 注册路由
    ctx.Routes(app.ControllerFunc(func(r slim.RouteCollector) {
        r.GET("/hello", func(c slim.Context) error {
            return c.String(200, "你好，世界！")
        })
    }))
    return nil
}

func (s *MyServlet) Start(ctx *app.RuntimeContext) error {
    // 启动后台服务
    return nil
}

func (s *MyServlet) Stop() error {
    // 清理资源
    return nil
}

func main() {
    // 配置应用
    config := app.Config{
        Server: app.ServerConfig{
            Addr: &net.TCPAddr{Port: 8080},
        },
    }

    // 初始化
    app.Init(config)

    // 注册 Servlet
    app.Use(&MyServlet{})

    // 运行（阻塞直到终止）
    if err := app.Run(); err != nil {
        panic(err)
    }
}
```

## Servlet 生命周期

Servlet 遵循三阶段生命周期：

### 1. 初始化阶段（Init）

在应用初始化期间调用。用于：

- 注册中间件
- 定义路由
- 设置不需要其他 Servlet 的资源

```go
func (s *MyServlet) Init(ctx *app.InitialContext) error {
    ctx.Use(myMiddleware)
    ctx.Routes(app.ControllerFunc(func(r slim.RouteCollector) {
        r.GET("/api", s.handleAPI)
    }))
    return nil
}
```

### 2. 启动阶段（Start）

在所有 Servlet 初始化后调用。用于：

- 启动后台服务
- 建立连接
- 等待依赖（异步方式）

```go
func (s *MyServlet) Start(ctx *app.RuntimeContext) error {
    // 不要阻塞 Start() - 异步等待依赖
    waitChan := ctx.Watchs(app.Started, "database", "cache")

    go func() {
        select {
        case <-ctx.Done():
            return
        case <-waitChan:
            // 依赖已就绪，现在可以安全使用
            s.startWorker()
        }
    }()

    return nil
}
```

### 3. 停止阶段（Stop）

在关闭期间调用。用于：

- 关闭连接
- 停止后台服务
- 清理资源

```go
func (s *MyServlet) Stop() error {
    return s.cleanup()
}
```

## 依赖管理

Servlet 可以使用 `Watchs()` 方法表达依赖关系。**重要提示：** 不要阻塞 `Start()` - 使用异步方式等待：

```go
func (ws *WebServlet) Start(ctx *app.RuntimeContext) error {
    // 不要阻塞 - 异步等待依赖
    waitChan := ctx.Watchs(app.Started, "database", "cache")

    go func() {
        select {
        case <-ctx.Done():
            // 上下文已取消
            return
        case <-waitChan:
            // 依赖已就绪
            ws.initialize()
        }
    }()

    return nil
}
```

### 生命周期阶段

- `Unknown` - 初始状态
- `Initialized` - Init() 完成后
- `Started` - Start() 完成后
- `Stopped` - Stop() 完成后

## 基于优先级的排序

Servlet 按优先级升序启动：

```go
type DatabaseServlet struct{}
func (s *DatabaseServlet) Priority() int { return 10 }

type CacheServlet struct{}
func (s *CacheServlet) Priority() int { return 20 }

type WebServlet struct{}
func (s *WebServlet) Priority() int { return 30 }

// 启动顺序：Database -> Cache -> Web
```

## 配置

```go
config := app.Config{
    Debug: true,
    Context: context.Background(),
    Logger: customLogger,

    Server: app.ServerConfig{
        Addr:                 &net.TCPAddr{Port: 8080},
        ReadTimeout:          30 * time.Second,
        WriteTimeout:         30 * time.Second,
        MultipartMemoryLimit: 10 << 20, // 10MB
    },

    Routing: app.RoutingConfig{
        ErrorHandler: customErrorHandler,
        Middleware:   []slim.MiddlewareFunc{logger, recovery},
        Validator:    customValidator,
        Renderer:     customRenderer,
    },
}
```

## 全局 API vs 实例 API

### 全局 API（便捷方式）

```go
app.Init(config)
app.Use(&MyServlet{})
app.Run()
```

### 实例 API（更适合测试）

```go
a := app.New(config)
a.Use(&MyServlet{})
if err := a.Start(); err != nil {
    log.Fatal(err)
}
defer a.Stop()
```

## 错误处理

该包定义了几种错误类型：

- `ErrAppAlreadyStarted` - 应用已经启动
- `ErrServletAlreadyRegistered` - Servlet 名称冲突

```go
if err := app.Use(&MyServlet{}); err != nil {
    if errors.Is(err, app.ErrAppAlreadyStarted) {
        // 处理启动冲突
    }
}
```

## 测试

```go
func TestMyServlet(t *testing.T) {
    config := app.Config{
        Server: app.ServerConfig{
            Addr: &net.TCPAddr{Port: 0}, // 自动分配端口
        },
    }

    a := app.New(config)
    a.Use(&MyServlet{})

    if err := a.Start(); err != nil {
        t.Fatal(err)
    }
    defer a.Stop()

    // 测试你的 Servlet...
}
```

## 许可证

MIT
