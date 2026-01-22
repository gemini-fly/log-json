# log-json

一个高性能、易用的 Go 语言 JSON 格式日志包，支持多级别日志记录和分布式追踪。

## 特性

- ✅ JSON 格式输出，便于日志收集和分析
- ✅ 支持多个日志级别（DEBUG, INFO, WARN, ERROR, FATAL）
- ✅ 自动记录文件名和行号
- ✅ 支持分布式追踪（traceid, pspanid, spanid）
- ✅ 错误时自动添加 err 字段
- ✅ 线程安全
- ✅ 支持全局和实例两种使用方式
- ✅ 可配置日志级别和输出目标

## 安装

```bash
go get github.com/geminifly/log-json
```

## 快速开始

### 文件输出

日志包支持按日期自动创建日志文件，文件名格式为：`{appid}.log-json.{日期}`

例如：`go_weiai_order.log-json.2026-01-22`

```go
package main

import (
    "github.com/geminifly/log-json"
)

func main() {
    // 初始化并启用文件输出
    logjson.Init("go_weiai_order")
    logjson.SetLevel(logjson.INFO)
    
    // 启用文件输出，日志将保存到 ./logs 目录
    if err := logjson.EnableFileOutput("./logs"); err != nil {
        panic(err)
    }
    
    // 日志会自动写入文件
    logjson.Info("更新信息:释放分布式锁成功")
}
```

**注意**：
- 如果不指定目录，日志文件将保存在当前目录
- 日志文件会**按天自动切割**，每天 00:00 自动切换到新文件
- 后台 goroutine 每分钟检查一次日期变化，确保及时切换
- 文件以追加模式打开，不会覆盖已有日志
- 程序退出时建议调用 `Close()` 方法释放资源

### 方式一：使用全局日志记录器

```go
package main

import (
    "errors"
    "github.com/geminifly/log-json"
)

func main() {
    // 初始化全局日志记录器
    logjson.Init("go_weiai_order")
    
    // 设置日志级别
    logjson.SetLevel(logjson.INFO)
    
    // 设置追踪信息
    logjson.SetTraceInfo("trace-123", "pspan-456", "span-789")
    
    // 记录日志
    logjson.Info("更新信息:释放分布式锁成功")
    
    // 记录错误日志
    err := errors.New("连接数据库失败")
    logjson.Error("数据库操作失败", err)
    
    // 格式化日志
    logjson.Infof("用户 %s 登录成功", "张三")
}
```

### 方式二：使用日志实例

```go
package main

import (
    "errors"
    "github.com/geminifly/log-json"
)

func main() {
    // 创建日志实例
    logger := logjson.NewLogger("go_weiai_order")
    logger.SetLevel(logjson.INFO)
    logger.SetTraceInfo("trace-123", "pspan-456", "span-789")
    
    // 记录日志
    logger.Info("更新信息:释放分布式锁成功")
    
    // 记录错误日志
    err := errors.New("连接数据库失败")
    logger.Error("数据库操作失败", err)
    
    // 格式化日志
    logger.Infof("用户 %s 登录成功", "张三")
}
```

## 日志级别

```go
logger.Debug("调试信息")
logger.Info("一般信息")
logger.Warn("警告信息")
logger.Error("错误信息", err)
logger.Fatal("致命错误", err) // 会调用 os.Exit(1)
```

## 日志格式

日志输出为 JSON 格式，包含以下字段：

```json
{
  "appid": "go_weiai_order",
  "level": "INFO",
  "cur_time": "2026-01-22T00:12:56.219293158+08:00",
  "file": "common_mysql/monitor.go",
  "line": 32,
  "traceid": "trace-123",
  "pspanid": "pspan-456",
  "spanid": "span-789",
  "msg": "更新信息:释放分布式锁成功"
}
```

当有错误时，会自动添加 `err` 字段：

```json
{
  "appid": "go_weiai_order",
  "level": "ERROR",
  "cur_time": "2026-01-22T00:12:56.219293158+08:00",
  "file": "common_mysql/monitor.go",
  "line": 45,
  "traceid": "trace-123",
  "pspanid": "pspan-456",
  "spanid": "span-789",
  "msg": "数据库操作失败",
  "err": "连接数据库失败"
}
```

## API 文档

### Logger 结构体

#### 创建日志记录器

```go
logger := logjson.NewLogger(appID string) *Logger
```

#### 设置日志级别

```go
logger.SetLevel(level logjson.Level)
```

可用级别：`DEBUG`, `INFO`, `WARN`, `ERROR`, `FATAL`

#### 设置追踪信息

```go
logger.SetTraceID(traceID string)
logger.SetPSpanID(pspanID string)
logger.SetSpanID(spanID string)
logger.SetTraceInfo(traceID, pspanID, spanID string) // 批量设置
```

#### 设置输出目标

```go
logger.SetOutput(w *os.File)
```

#### 启用文件输出（按日期自动创建）

```go
err := logger.EnableFileOutput(logDir string) error
```

- `logDir`: 日志文件目录，如果为空则使用当前目录
- 日志文件名格式：`{appid}.log-json.{日期}`，例如 `go_weiai_order.log-json.2026-01-22`
- 日期格式：`YYYY-MM-DD`
- **按天自动切割**：后台 goroutine 每分钟检查日期变化，当日期变化时自动关闭旧文件并创建新文件
- 即使没有日志写入，也会在新的一天自动切换文件

#### 关闭日志记录器

```go
err := logger.Close() error
```

释放资源，包括：
- 停止日志切割检查 goroutine
- 关闭日志文件

#### 日志记录方法

```go
logger.Debug(msg string)
logger.Debugf(format string, args ...interface{})
logger.Info(msg string)
logger.Infof(format string, args ...interface{})
logger.Warn(msg string)
logger.Warnf(format string, args ...interface{})
logger.Error(msg string, err error)
logger.Errorf(format string, err error, args ...interface{})
logger.Fatal(msg string, err error)
logger.Fatalf(format string, err error, args ...interface{})
```

### 全局方法

如果使用全局日志记录器，可以直接调用包级别的函数：

```go
logjson.Init(appID string)
logjson.Debug(msg string)
logjson.Info(msg string)
logjson.Warn(msg string)
logjson.Error(msg string, err error)
logjson.Fatal(msg string, err error)
// ... 其他方法类似
```

## 最佳实践

1. **初始化**：在应用启动时初始化日志记录器
2. **文件输出**：启用文件输出后，日志会自动按天切割，无需手动管理
3. **资源释放**：程序退出时调用 `Close()` 方法释放资源（可选，但推荐）
4. **追踪信息**：在请求处理开始时设置追踪信息，处理结束时清除
5. **日志级别**：生产环境建议设置为 INFO 或 WARN
6. **错误处理**：使用 `Error` 或 `Errorf` 方法记录错误，会自动添加 err 字段

## 示例

完整示例请参考 `example/main.go` 文件。

## 许可证

MIT License
