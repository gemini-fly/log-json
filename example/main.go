package main

import (
	"errors"

	"github.com/geminifly/log-json"
)

func main() {
	// 示例1: 使用全局日志记录器
	demonstrateGlobalLogger()

	// 示例2: 使用日志实例
	demonstrateLoggerInstance()

	// 示例3: 不同日志级别
	demonstrateLogLevels()

	// 示例4: 错误日志
	demonstrateErrorLogging()

	// 示例5: 追踪信息
	demonstrateTraceInfo()

	// 示例6: 文件输出
	demonstrateFileOutput()
}

// 示例1: 使用全局日志记录器
func demonstrateGlobalLogger() {
	logjson.Init("go_weiai_order")
	logjson.SetLevel(logjson.INFO)
	logjson.SetTraceInfo("trace-001", "pspan-001", "span-001")

	logjson.Info("更新信息:释放分布式锁成功")
	logjson.Infof("用户 %s 执行了操作 %s", "张三", "创建订单")
}

// 示例2: 使用日志实例
func demonstrateLoggerInstance() {
	logger := logjson.NewLogger("go_weiai_order")
	logger.SetLevel(logjson.INFO)
	logger.SetTraceInfo("trace-002", "pspan-002", "span-002")

	logger.Info("使用日志实例记录信息")
	logger.Infof("订单号: %s, 金额: %.2f", "ORD-12345", 99.99)
}

// 示例3: 不同日志级别
func demonstrateLogLevels() {
	logger := logjson.NewLogger("go_weiai_order")
	logger.SetLevel(logjson.DEBUG) // 设置为DEBUG以查看所有级别

	logger.Debug("这是调试信息")
	logger.Info("这是一般信息")
	logger.Warn("这是警告信息")

	err := errors.New("示例错误")
	logger.Error("这是错误信息", err)
	// logger.Fatal("这是致命错误", err) // 取消注释会导致程序退出
}

// 示例4: 错误日志
func demonstrateErrorLogging() {
	logger := logjson.NewLogger("go_weiai_order")
	logger.SetLevel(logjson.ERROR)

	// 模拟数据库错误
	dbErr := errors.New("连接数据库失败: connection timeout")
	logger.Error("数据库操作失败", dbErr)

	// 格式化错误日志
	fileErr := errors.New("文件不存在")
	logger.Errorf("无法读取文件 %s", fileErr, "config.json")
}

// 示例5: 追踪信息
func demonstrateTraceInfo() {
	logger := logjson.NewLogger("go_weiai_order")
	logger.SetLevel(logjson.INFO)

	// 模拟请求处理
	requestID := "req-12345"
	parentSpanID := "span-parent-001"
	spanID := "span-001"

	logger.SetTraceInfo(requestID, parentSpanID, spanID)
	logger.Info("开始处理请求")

	// 在子函数中继续使用追踪信息
	processOrder(logger, "ORD-67890")
}

// 示例7: 文件输出（按天自动切割）
func demonstrateFileOutput() {
	logger := logjson.NewLogger("go_weiai_order")
	logger.SetLevel(logjson.INFO)

	// 启用文件输出，日志将保存到 ./logs 目录
	// 文件名格式：go_weiai_order.log-json.2026-01-22
	// 日志会自动按天切割，每天 00:00 自动切换到新文件
	if err := logger.EnableFileOutput("./logs"); err != nil {
		logger.Error("启用文件输出失败", err)
		return
	}
	defer logger.Close() // 程序退出时释放资源

	logger.Info("这条日志会写入到文件")
	logger.Infof("日志文件会自动按天切割: %s.log-json.%s", "go_weiai_order", "2026-01-22")
	
	// 模拟长时间运行，日志会在新的一天自动切换到新文件
	// 后台 goroutine 每分钟检查一次日期变化
}

func processOrder(logger *logjson.Logger, orderID string) {
	// 可以更新span信息
	logger.SetSpanID("span-002")
	logger.Infof("处理订单: %s", orderID)

	// 模拟业务逻辑
	logger.Info("验证订单信息")
	logger.Info("扣减库存")
	logger.Info("创建支付记录")
	logger.Info("订单处理完成")
}
