package logging

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// logger 全局日志器，使用 SugaredLogger，支持 printf 风格和结构化字段两种写法
var logger *zap.SugaredLogger

// Init 初始化全局 zap 日志
// dev=true  开发模式：控制台彩色输出，Debug 级别起打，便于本地调试
// dev=false 生产模式：JSON 输出，Info 级别起打，同时写入 logs/app.log 便于采集
func Init(dev bool) {
	// 1. 日志级别
	level := zapcore.InfoLevel
	if dev {
		level = zapcore.DebugLevel
	}

	// 2. 编码器：开发用 console（人读），生产用 json（机器采集）
	var encoderConfig zapcore.EncoderConfig
	if dev {
		encoderConfig = zap.NewDevelopmentEncoderConfig()
	} else {
		encoderConfig = zap.NewProductionEncoderConfig()
	}
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder // 时间格式 2026-12-06T10:00:00.000+0800
	var encoder zapcore.Encoder
	if dev {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	// 3. 输出目的地
	var writeSyncer zapcore.WriteSyncer
	if dev {
		writeSyncer = zapcore.AddSync(os.Stdout)
	} else {
		// 生产模式：同时输出到文件和控制台
		if err := os.MkdirAll(logDir, 0755); err != nil {
			panic("创建日志目录失败: " + err.Error())
		}
		file, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			panic("打开日志文件失败: " + err.Error())
		}
		writeSyncer = zapcore.NewMultiWriteSyncer(zapcore.AddSync(file), zapcore.AddSync(os.Stdout))
	}

	// 4. 组装 Core 与 Logger
	core := zapcore.NewCore(encoder, writeSyncer, level)
	zapLogger := zap.New(core,
		zap.AddCaller(),                       // 显示调用位置 文件:行号
		zap.AddCallerSkip(1),                  // 跳过本包装层，定位到业务实际调用处
		zap.AddStacktrace(zapcore.ErrorLevel), // Error 及以上自动打印堆栈
	)

	logger = zapLogger.Sugar()
	// 替换全局 zap.L()/zap.S()，其他包不经过本包也能直接使用全局日志器
	zap.ReplaceGlobals(zapLogger)
}

// Sync 刷写缓冲中的日志，程序退出前调用（defer logging.Sync()）
func Sync() {
	if logger != nil {
		_ = logger.Sync()
	}
}

// L 返回全局日志器；未初始化时兜底为开发模式，避免空指针
func L() *zap.SugaredLogger {
	if logger == nil {
		Init(true)
	}
	return logger
}

// ---- 各级别快捷方法，业务代码直接 logging.Infof(...) ----

func Debug(args ...any) { L().Debug(args...) }

func Debugf(template string, args ...any) { L().Debugf(template, args...) }

func Info(args ...any) { L().Info(args...) }

func Infof(template string, args ...any) { L().Infof(template, args...) }

func Warn(args ...any) { L().Warn(args...) }

func Warnf(template string, args ...any) { L().Warnf(template, args...) }

func Error(args ...any) { L().Error(args...) }

func Errorf(template string, args ...any) { L().Errorf(template, args...) }

func Fatal(args ...any) { L().Fatal(args...) } // 记录后 os.Exit(1)，defer 不会执行

func Fatalf(template string, args ...any) { L().Fatalf(template, args...) }
