**Go 模块级别的中间件生态**，类似于：

> “客户端框架独立为核心库，各类中间件单独成模块，彼此解耦但可组合使用。”

这种模式非常专业，和 Gin + gin-contrib 或 grpc-go + interceptors 的生态设计类似。

------

## 🧭 一、总体设计目标

我们希望结构是这样：

```
github.com/iotzf/reqchain           ← 核心库：HTTP客户端 + 中间件接口定义
github.com/iotzf/reqchain-logging   ← 日志中间件库
github.com/iotzf/reqchain-header    ← Header中间件库
github.com/iotzf/reqchain-retry     ← 重试中间件库
```

业务项目使用时：

```go
import (
    "github.com/iotzf/reqchain"
    "github.com/iotzf/reqchain-logging"
    "github.com/iotzf/reqchain-header"
    "github.com/iotzf/reqchain-retry"
)
```

然后：

```go
client := httpc.New(
    logging.Middleware(),
    header.Middleware(map[string]string{"User-Agent": "GoClient/1.0"}),
    retry.Middleware(3),
)
```

------

## 🧱 二、核心库：`github.com/iotzf/reqchain`

该库只负责定义 **核心协议** 和 **客户端实现**。

### 目录结构

```
httpc/
├── go.mod
├── client.go
└── middleware.go
```

### `middleware.go`

```go
package httpc

import (
    "context"
    "net/http"
)

type HandlerFunc func(ctx context.Context, req *http.Request) (*http.Response, error)

type Middleware func(next HandlerFunc) HandlerFunc

func Chain(final HandlerFunc, mws ...Middleware) HandlerFunc {
    for i := len(mws) - 1; i >= 0; i-- {
        final = mws[i](final)
    }
    return final
}
```

------

### `client.go`

```go
package httpc

import (
    "context"
    "net/http"
)

type HttpClient struct {
    handler HandlerFunc
}

func New(middlewares ...Middleware) *HttpClient {
    base := func(ctx context.Context, req *http.Request) (*http.Response, error) {
        return http.DefaultClient.Do(req.WithContext(ctx))
    }
    return &HttpClient{
        handler: Chain(base, middlewares...),
    }
}

func (c *HttpClient) Do(req *http.Request) (*http.Response, error) {
    return c.handler(req.Context(), req)
}

func (c *HttpClient) Get(url string) (*http.Response, error) {
    req, _ := http.NewRequest(http.MethodGet, url, nil)
    return c.Do(req)
}
```

------

## 🧩 三、独立中间件库示例

### ✅ 1. `github.com/iotzf/reqchain-logging`

**go.mod**

```go
module github.com/iotzf/reqchain-logging

go 1.22

require github.com/iotzf/reqchain v0.1.0
```

**logging.go**

```go
package logging

import (
    "context"
    "log"
    "net/http"
    "time"

    "github.com/iotzf/reqchain"
)

func Middleware() httpc.Middleware {
    return func(next httpc.HandlerFunc) httpc.HandlerFunc {
        return func(ctx context.Context, req *http.Request) (*http.Response, error) {
            start := time.Now()
            log.Printf("[REQ] %s %s", req.Method, req.URL)
            resp, err := next(ctx, req)
            if resp != nil {
                log.Printf("[RESP] %s %s (%v)", req.Method, req.URL, time.Since(start))
            } else {
                log.Printf("[ERROR] %s %s: %v", req.Method, req.URL, err)
            }
            return resp, err
        }
    }
}
```

------

### ✅ 2. `github.com/iotzf/reqchain-header`

**header.go**

```go
package header

import (
    "context"
    "net/http"

    "github.com/iotzf/reqchain"
)

func Middleware(headers map[string]string) httpc.Middleware {
    return func(next httpc.HandlerFunc) httpc.HandlerFunc {
        return func(ctx context.Context, req *http.Request) (*http.Response, error) {
            for k, v := range headers {
                req.Header.Set(k, v)
            }
            return next(ctx, req)
        }
    }
}
```

------

### ✅ 3. `github.com/iotzf/reqchain-retry`

**retry.go**

```go
package retry

import (
    "context"
    "errors"
    "net/http"
    "time"

    "github.com/iotzf/reqchain"
)

func Middleware(maxRetries int) httpc.Middleware {
    return func(next httpc.HandlerFunc) httpc.HandlerFunc {
        return func(ctx context.Context, req *http.Request) (*http.Response, error) {
            var resp *http.Response
            var err error
            for i := 0; i < maxRetries; i++ {
                resp, err = next(ctx, req)
                if err == nil && resp.StatusCode < 500 {
                    return resp, nil
                }
                // 简单退避策略
                time.Sleep(time.Duration(i+1) * 200 * time.Millisecond)
            }
            if err == nil {
                err = errors.New("max retries reached")
            }
            return resp, err
        }
    }
}
```

------

## 🧠 四、业务项目使用方式

在业务项目中：

```go
package main

import (
    "log"
    "time"

    "github.com/iotzf/reqchain"
    "github.com/iotzf/reqchain-header"
    "github.com/iotzf/reqchain-logging"
    "github.com/iotzf/reqchain-retry"
)

func main() {
    client := httpc.New(
        logging.Middleware(),
        header.Middleware(map[string]string{"X-App": "MyService"}),
        retry.Middleware(3),
    )

    resp, err := client.Get("https://httpbin.org/status/500")
    if err != nil {
        log.Println("Error:", err)
        return
    }
    defer resp.Body.Close()
    log.Println("Status:", resp.Status)
}
```

------

## 🧩 五、好处

| 优点       | 描述                             |
| ---------- | -------------------------------- |
| 🧩 模块化   | 每个中间件独立维护、发布版本     |
| 🔁 可扩展   | 社区或公司内部都能写自己的中间件 |
| 🔒 低耦合   | 客户端核心与中间件完全解耦       |
| 🧪 易测试   | 各中间件库可单独测试、mock 请求  |
| 🌐 开源生态 | 用户可选择性 `go get` 所需中间件 |

------

## 🚀 六、推荐发布策略

1. 每个模块都独立 `go.mod`，版本号独立维护。

2. 在 README 中声明兼容的 `httpc` 版本：

   ```
   Compatible with github.com/iotzf/reqchain >= v0.1.0
   ```