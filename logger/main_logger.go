package logger

import (
	"context"
	"runtime"
	"strings"
)

// Main logger which delegates messages to default or package specific general loggers
type MainLogger struct {
	generalLogger           *GeneralLogger
	existPackageLogger      bool
	useFullQualifiedPackage bool
	packageLoggers          map[string]*GeneralLogger
}

// Determines which logger is relevant. If der exists a logger for a package equal to the callers package, this logger will be return, else the general logger.
func (l *MainLogger) determineLogger() *GeneralLogger {
	if l.existPackageLogger {
		function, ok := determineCallerFunction()
		if !ok {
			return l.generalLogger
		}

		pl, found := l.packageLoggers[determinePackageName(function, l.useFullQualifiedPackage)]
		if found {
			return pl
		}
	}
	return l.generalLogger
}

func determineCallerFunction() (string, bool) {
	rpc := make([]uintptr, 2)
	callersCount := runtime.Callers(4, rpc)

	if callersCount < 1 {
		return "", false
	}
	frames := runtime.CallersFrames(rpc)
	frame, more := frames.Next()
	if isRelevantCaller(&frame) {
		return frame.Function, true
	}
	if more {
		frame, _ = frames.Next()
		if isRelevantCaller(&frame) {
			return frame.Function, true
		}
	}
	return "", false
}

// extracts the package name from a given function name. E.g. the result with parameter "github.com/ma-vin/typewriter/logger.determinePackageName" would be "logger"
func determinePackageName(functionName string, useFullQualifiedName bool) string {
	functionNameSuffix := functionName
	if !useFullQualifiedName {
		packageBegin := strings.LastIndex(functionName, "/") + 1
		if packageBegin > 0 {
			functionNameSuffix = functionName[packageBegin:]
		}
	}
	packageEnd := strings.LastIndex(functionNameSuffix, ".")
	if packageEnd > -1 {
		return functionNameSuffix[:packageEnd]
	}
	return functionNameSuffix

}

// Logs a message if debug level is enabled.
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) Debug(args ...any) {
	l.determineLogger().Debug(args...)
}

// Logs a message together with a correlation id if debug level is enabled.
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) DebugWithCorrelation(correlationId string, args ...any) {
	l.determineLogger().DebugWithCorrelation(correlationId, args...)
}

// Logs a message together with custom values if debug level is enabled.
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) DebugCustom(customValues map[string]any, args ...any) {
	l.determineLogger().DebugCustom(customValues, args...)
}

// Logs a message together with a correlation id from context if debug level is enabled.
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) DebugCtx(context context.Context, args ...any) {
	l.determineLogger().DebugCtx(context, args...)
}

// Logs a message derived from format if debug level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) Debugf(format string, args ...any) {
	l.determineLogger().Debugf(format, args...)
}

// Logs a message derived from format together with a correlation id if debug level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) DebugWithCorrelationf(correlationId string, format string, args ...any) {
	l.determineLogger().DebugWithCorrelationf(correlationId, format, args...)
}

// Logs a message derived from format together with custom values if debug level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) DebugCustomf(customValues map[string]any, format string, args ...any) {
	l.determineLogger().DebugCustomf(customValues, format, args...)
}

// Logs a message derived from format together with a correlation id from context if debug level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) DebugCtxf(context context.Context, format string, args ...any) {
	l.determineLogger().DebugCtxf(context, format, args...)
}

// Logs a message if information level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) Information(args ...any) {
	l.determineLogger().Information(args...)
}

// Logs a message together with a correlation id if information level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) InformationWithCorrelation(correlationId string, args ...any) {
	l.determineLogger().InformationWithCorrelation(correlationId, args...)
}

// Logs a message together with custom values if information level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) InformationCustom(customValues map[string]any, args ...any) {
	l.determineLogger().InformationCustom(customValues, args...)
}

// Logs a message together with a correlation id from context if information level is enabled.
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) InformationCtx(context context.Context, args ...any) {
	l.determineLogger().InformationCtx(context, args...)
}

// Logs a message derived from format if information level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) Informationf(format string, args ...any) {
	l.determineLogger().Informationf(format, args...)
}

// Logs a message derived from format together with a correlation id if information level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) InformationWithCorrelationf(correlationId string, format string, args ...any) {
	l.determineLogger().InformationWithCorrelationf(correlationId, format, args...)
}

// Logs a message derived from format together with custom values if information level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) InformationCustomf(customValues map[string]any, format string, args ...any) {
	l.determineLogger().InformationCustomf(customValues, format, args...)
}

// Logs a message derived from format together with a correlation id from context if information level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) InformationCtxf(context context.Context, format string, args ...any) {
	l.determineLogger().InformationCtxf(context, format, args...)
}

// Logs a message if warning level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) Warning(args ...any) {
	l.determineLogger().Warning(args...)
}

// Logs a message together with a correlation id if warning level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) WarningWithCorrelation(correlationId string, args ...any) {
	l.determineLogger().WarningWithCorrelation(correlationId, args...)
}

// Logs a message together with custom values if warning level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) WarningCustom(customValues map[string]any, args ...any) {
	l.determineLogger().WarningCustom(customValues, args...)
}

// Logs a message together with a correlation id from context if warning level is enabled.
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) WarningCtx(context context.Context, args ...any) {
	l.determineLogger().WarningCtx(context, args...)
}

// Logs a message derived from format if warning level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) Warningf(format string, args ...any) {
	l.determineLogger().Warningf(format, args...)
}

// Logs a message derived from format together with a correlation id if warning level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) WarningWithCorrelationf(correlationId string, format string, args ...any) {
	l.determineLogger().WarningWithCorrelationf(correlationId, format, args...)
}

// Logs a message derived from format together with custom values if warning level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) WarningCustomf(customValues map[string]any, format string, args ...any) {
	l.determineLogger().WarningCustomf(customValues, format, args...)
}

// Logs a message derived from format together with a correlation id from context if warning level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) WarningCtxf(context context.Context, format string, args ...any) {
	l.determineLogger().WarningCtxf(context, format, args...)
}

// Logs a message if warning level is enabled and calls built-in function panic to stop current goroutine (independent if warning level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) WarningWithPanic(args ...any) {
	l.determineLogger().WarningWithPanic(args...)
}

// Logs a message together with a correlation id if warning level is enabled and calls built-in function panic to stop current goroutine (independent if warning level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) WarningWithCorrelationAndPanic(correlationId string, args ...any) {
	l.determineLogger().WarningWithCorrelationAndPanic(correlationId, args...)
}

// Logs a message together with custom values if warning level is enabled and calls built-in function panic to stop current goroutine (independent if warning level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) WarningCustomWithPanic(customValues map[string]any, args ...any) {
	l.determineLogger().WarningCustomWithPanic(customValues, args...)
}

// Logs a message together with a correlation id from context if warning level is enabled and calls built-in function panic to stop current goroutine (independent if warning level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) WarningCtxWithPanic(context context.Context, args ...any) {
	l.determineLogger().WarningCtxWithPanic(context, args...)
}

// Logs a message derived from format if warning level is enabled and calls built-in function panic to stop current goroutine (independent if warning level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) WarningWithPanicf(format string, args ...any) {
	l.determineLogger().WarningWithPanicf(format, args...)
}

// Logs a message derived from format together with a correlation id if warning level is enabled and calls built-in function panic to stop current goroutine (independent if warning level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) WarningWithCorrelationAndPanicf(correlationId string, format string, args ...any) {
	l.determineLogger().WarningWithCorrelationAndPanicf(correlationId, format, args...)
}

// Logs a message derived from format together with custom values if warning level is enabled and calls built-in function panic to stop current goroutine (independent if warning level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) WarningCustomWithPanicf(customValues map[string]any, format string, args ...any) {
	l.determineLogger().WarningCustomWithPanicf(customValues, format, args...)
}

// Logs a message derived from format together with a correlation id from context if warning level is enabled and calls built-in function panic to stop current goroutine (independent if warning level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) WarningCtxWithPanicf(context context.Context, format string, args ...any) {
	l.determineLogger().WarningCtxWithPanicf(context, format, args...)
}

// Logs a message if error level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) Error(args ...any) error {
	return l.determineLogger().Error(args...)
}

// Logs a message together with a correlation id if error level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) ErrorWithCorrelation(correlationId string, args ...any) error {
	return l.determineLogger().ErrorWithCorrelation(correlationId, args...)
}

// Logs a message together with custom values if error level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) ErrorCustom(customValues map[string]any, args ...any) error {
	return l.determineLogger().ErrorCustom(customValues, args...)
}

// Logs a message together with a correlation id from context if error level is enabled.
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) ErrorCtx(context context.Context, args ...any) error {
	return l.determineLogger().ErrorCtx(context, args...)
}

// Logs a message derived from format if error level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) Errorf(format string, args ...any) error {
	return l.determineLogger().Errorf(format, args...)
}

// Logs a message derived from format together with a correlation id if error level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) ErrorWithCorrelationf(correlationId string, format string, args ...any) error {
	return l.determineLogger().ErrorWithCorrelationf(correlationId, format, args...)
}

// Logs a message derived from format together with custom values if error level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) ErrorCustomf(customValues map[string]any, format string, args ...any) error {
	return l.determineLogger().ErrorCustomf(customValues, format, args...)
}

// Logs a message derived from format together with a correlation id from context if error level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) ErrorCtxf(context context.Context, format string, args ...any) error {
	return l.determineLogger().ErrorCtxf(context, format, args...)
}

// Logs a message if error level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) ErrorWithPanic(args ...any) {
	l.determineLogger().ErrorWithPanic(args...)
}

// Logs a message together with a correlation id if error level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) ErrorWithCorrelationAndPanic(correlationId string, args ...any) {
	l.determineLogger().ErrorWithCorrelationAndPanic(correlationId, args...)
}

// Logs a message together with custom values if error level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) ErrorCustomWithPanic(customValues map[string]any, args ...any) {
	l.determineLogger().ErrorCustomWithPanic(customValues, args...)
}

// Logs a message together with a correlation id from context if error level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) ErrorCtxWithPanic(context context.Context, args ...any) {
	l.determineLogger().ErrorCtxWithPanic(context, args...)
}

// Logs a message derived from format if error level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) ErrorWithPanicf(format string, args ...any) {
	l.determineLogger().ErrorWithPanicf(format, args...)
}

// Logs a message derived from format together with a correlation id if error level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) ErrorWithCorrelationAndPanicf(correlationId string, format string, args ...any) {
	l.determineLogger().ErrorWithCorrelationAndPanicf(correlationId, format, args...)
}

// Logs a message derived from format together with custom values if error level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) ErrorCustomWithPanicf(customValues map[string]any, format string, args ...any) {
	l.determineLogger().ErrorCustomWithPanicf(customValues, format, args...)
}

// Logs a message derived from format together with a correlation id from context if error level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) ErrorCtxWithPanicf(context context.Context, format string, args ...any) {
	l.determineLogger().ErrorCtxWithPanicf(context, format, args...)
}

// Logs a message if fatal level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) Fatal(args ...any) error {
	return l.determineLogger().Fatal(args...)
}

// Logs a message together with a correlation id if fatal level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalWithCorrelation(correlationId string, args ...any) error {
	return l.determineLogger().FatalWithCorrelation(correlationId, args...)
}

// Logs a message together with custom values if fatal level is enabled
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalCustom(customValues map[string]any, args ...any) error {
	return l.determineLogger().FatalCustom(customValues, args...)
}

// Logs a message together with a correlation id from context if fatal level is enabled.
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalCtx(context context.Context, args ...any) error {
	return l.determineLogger().FatalCtx(context, args...)
}

// Logs a message derived from format if fatal level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) Fatalf(format string, args ...any) error {
	return l.determineLogger().Fatalf(format, args...)
}

// Logs a message derived from format together with a correlation id if fatal level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalWithCorrelationf(correlationId string, format string, args ...any) error {
	return l.determineLogger().FatalWithCorrelationf(correlationId, format, args...)
}

// Logs a message derived from format together with custom values if fatal level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalCustomf(customValues map[string]any, format string, args ...any) error {
	return l.determineLogger().FatalCustomf(customValues, format, args...)
}

// Logs a message derived from format together with a correlation id from context if fatal level is enabled
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalCtxf(context context.Context, format string, args ...any) error {
	return l.determineLogger().FatalCtxf(context, format, args...)
}

// Logs a message if fatal level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalWithPanic(args ...any) {
	l.determineLogger().FatalWithPanic(args...)
}

// Logs a message together with a correlation id if fatal level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalWithCorrelationAndPanic(correlationId string, args ...any) {
	l.determineLogger().FatalWithCorrelationAndPanic(correlationId, args...)
}

// Logs a message together with custom values if fatal level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalCustomWithPanic(customValues map[string]any, args ...any) {
	l.determineLogger().FatalCustomWithPanic(customValues, args...)
}

// Logs a message together with a correlation id from context if fatal level is enabled  and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalCtxWithPanic(context context.Context, args ...any) {
	l.determineLogger().FatalCtxWithPanic(context, args...)
}

// Logs a message derived from format if fatal level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalWithPanicf(format string, args ...any) {
	l.determineLogger().FatalWithPanicf(format, args...)
}

// Logs a message derived from format together with a correlation id if fatal level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalWithCorrelationAndPanicf(correlationId string, format string, args ...any) {
	l.determineLogger().FatalWithCorrelationAndPanicf(correlationId, format, args...)
}

// Logs a message derived from format together with custom values if fatal level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalCustomWithPanicf(customValues map[string]any, format string, args ...any) {
	l.determineLogger().FatalCustomWithPanicf(customValues, format, args...)
}

// Logs a message derived from format together with a correlation id from context if fatal level is enabled and calls built-in function panic to stop current goroutine (independent if error level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalCtxWithPanicf(context context.Context, format string, args ...any) {
	l.determineLogger().FatalCtxWithPanicf(context, format, args...)
}

// Logs a message if fatal level is enabled and calls [os.Exit](1) (independent if fatal level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalWithExit(args ...any) {
	relevantLogger := l.determineLogger()
	l.closeOtherAppender(relevantLogger)
	relevantLogger.FatalWithExit(args...)
}

// Logs a message together with a correlation id if fatal level is enabled and calls [os.Exit](1) (independent if fatal level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalWithCorrelationAndExit(correlationId string, args ...any) {
	relevantLogger := l.determineLogger()
	l.closeOtherAppender(relevantLogger)
	relevantLogger.FatalWithCorrelationAndExit(correlationId, args...)
}

// Logs a message together with custom values if fatal level is enabled and calls [os.Exit](1) (independent if fatal level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalCustomWithExit(customValues map[string]any, args ...any) {
	relevantLogger := l.determineLogger()
	l.closeOtherAppender(relevantLogger)
	relevantLogger.FatalCustomWithExit(customValues, args...)
}

// Logs a message together with a correlation id from context if fatal level is enabled and calls [os.Exit](1) (independent if fatal level is enabled)
// Arguments are handled in the manner of [fmt.Sprint].
func (l MainLogger) FatalCtxWithExit(context context.Context, args ...any) {
	relevantLogger := l.determineLogger()
	l.closeOtherAppender(relevantLogger)
	relevantLogger.FatalCtxWithExit(context, args...)
}

// Logs a message derived from format if fatal level is enabled and calls [os.Exit](1) (independent if fatal level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalWithExitf(format string, args ...any) {
	relevantLogger := l.determineLogger()
	l.closeOtherAppender(relevantLogger)
	relevantLogger.FatalWithExitf(format, args...)
}

// Logs a message derived from format together with a correlation id if fatal level is enabled and calls [os.Exit](1) (independent if fatal level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalWithCorrelationAndExitf(correlationId string, format string, args ...any) {
	relevantLogger := l.determineLogger()
	l.closeOtherAppender(relevantLogger)
	relevantLogger.FatalWithCorrelationAndExitf(correlationId, format, args...)
}

// Logs a message derived from format together with custom values if fatal level is enabled and calls [os.Exit](1) (independent if fatal level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalCustomWithExitf(customValues map[string]any, format string, args ...any) {
	relevantLogger := l.determineLogger()
	l.closeOtherAppender(relevantLogger)
	relevantLogger.FatalCustomWithExitf(customValues, format, args...)
}

// Logs a message derived from format together with a correlation id from context if fatal level is enabled and calls [os.Exit](1) (independent if fatal level is enabled)
// Arguments are handled in the manner of [fmt.Sprintf].
func (l MainLogger) FatalCtxWithExitf(context context.Context, format string, args ...any) {
	relevantLogger := l.determineLogger()
	l.closeOtherAppender(relevantLogger)
	relevantLogger.FatalCtxWithExitf(context, format, args...)
}

// Indicator whether debug level is enabled or not
func (l MainLogger) IsDebugEnabled() bool {
	return l.determineLogger().IsDebugEnabled()
}

// Indicator whether information level is enabled or not
func (l MainLogger) IsInformationEnabled() bool {
	return l.determineLogger().IsInformationEnabled()
}

// Indicator whether warning level is enabled or not
func (l MainLogger) IsWarningEnabled() bool {
	return l.determineLogger().IsWarningEnabled()
}

// Indicator whether error level is enabled or not
func (l MainLogger) IsErrorEnabled() bool {
	return l.determineLogger().IsErrorEnabled()
}

// Indicator whether fatal level is enabled or not
func (l MainLogger) IsFatalEnabled() bool {
	return l.determineLogger().IsFatalEnabled()
}

func (l *MainLogger) closeOtherAppender(loggerToSkip *GeneralLogger) {
	if l.generalLogger.appender != loggerToSkip.appender {
		l.generalLogger.closeAppender()
	}
	if !l.existPackageLogger {
		// There exists only general logger: nothing to do
		return
	}
	for _, pLog := range l.packageLoggers {
		if pLog.appender != loggerToSkip.appender {
			pLog.closeAppender()
		}
	}
}
