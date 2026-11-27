package test

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/ma-vin/testutil-go"
	"github.com/ma-vin/typewriter/common"
	"github.com/ma-vin/typewriter/logger"
)

const (
	minutesToRun   int = 2
	goRoutineCount int = 30

	testResourceTarget = "genTestResources"
)

func TestFileAppenderCronRenameLongRun(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test in short mode.")
	}

	logFilePath := testutil.DetermineTestCaseFilePathAt("cronLongRun", "log", true, true, testResourceTarget)

	os.Clearenv()
	logger.Reset()
	os.Setenv("TYPEWRITER_LOG_LEVEL", "DEBUG")
	os.Setenv("TYPEWRITER_LOG_APPENDER_TYPE", "FILE")
	os.Setenv("TYPEWRITER_LOG_APPENDER_FILE", logFilePath)
	os.Setenv("TYPEWRITER_LOG_APPENDER_CRON_RENAMING", "* * * * *")

	c := make(chan []int, goRoutineCount)

	waitForStartTime()
	fmt.Println("start go routines")
	for i := range goRoutineCount {
		go logForFileAppenderCronRename(i, c)
	}

	var logEntryCount int
	for i := range goRoutineCount {
		r := <-c
		fmt.Println(i, ": thread", r[0], "with", r[1], "log entries done")
		logEntryCount += r[1]
	}

	logFilePaths := testutil.DetermineExistingTestCaseFilePathsAt("cronLongRun", testResourceTarget)

	testutil.AssertEquals(minutesToRun+1, len(logFilePaths), t, "len(logFilePaths)")

	lineCount := 0
	for _, filePath := range logFilePaths {
		file, err := os.Open(filePath)
		testutil.AssertNil(err, t, "os.Open(filePath)")
		fileScanner := bufio.NewScanner(file)
		lineCountPerFile := 0
		for fileScanner.Scan() {
			lineCountPerFile++
		}
		testutil.AssertNil(fileScanner.Err(), t, "fileScanner.Err()")
		testutil.AssertTrue(lineCountPerFile > 0, t, "lineCount positive at "+filePath)
		lineCount += lineCountPerFile
	}

	testutil.AssertEquals(logEntryCount, lineCount, t, "lineCount")
}

func TestFileAppenderSizeRenameLongRun(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test in short mode.")
	}

	logFilePath := testutil.DetermineTestCaseFilePathAt("sizeLongRun", "log", true, true, testResourceTarget)
	renamingKiloByteSize := 4
	renamingByteSize := renamingKiloByteSize * 1000

	os.Clearenv()
	logger.Reset()
	os.Setenv("TYPEWRITER_LOG_LEVEL", "DEBUG")
	os.Setenv("TYPEWRITER_LOG_APPENDER_TYPE", "STDOUT")
	os.Setenv("TYPEWRITER_PACKAGE_FULL_QUALIFIED", "TRUE")
	os.Setenv("TYPEWRITER_PACKAGE_LOG_PACKAGE_IT", "github.com/ma-vin/typewriter/logger/test")
	os.Setenv("TYPEWRITER_PACKAGE_LOG_LEVEL_IT", "INFO")
	os.Setenv("TYPEWRITER_PACKAGE_LOG_APPENDER_TYPE_IT", "FILE")
	os.Setenv("TYPEWRITER_PACKAGE_LOG_APPENDER_FILE_IT", logFilePath)
	os.Setenv("TYPEWRITER_PACKAGE_LOG_APPENDER_SIZE_RENAMING_IT", strconv.Itoa(renamingKiloByteSize)+"kb")
	os.Setenv("TYPEWRITER_PACKAGE_LOG_FORMATTER_TYPE_IT", "JSON")
	os.Setenv("TYPEWRITER_PACKAGE_LOG_FORMATTER_PARAMETER_IT_TIME_LAYOUT", "2006-01-02T15:04:05")
	os.Setenv("TYPEWRITER_PACKAGE_LOG_FORMATTER_PARAMETER_IT_SEQUENCE_ACTIVE", "false")

	c := make(chan []int, goRoutineCount)

	for i := range goRoutineCount {
		go logForFileAppenderSizeRename(i, c)
	}

	logSize := int64(0)
	for i := range goRoutineCount {
		r := <-c
		fmt.Println(i, ": thread", r[0], "with", r[1], "log entries and", r[2], "written bytes done")
		logSize += int64(r[2])
	}

	logFilePaths := testutil.DetermineExistingTestCaseFilePathsAt("sizeLongRun", testResourceTarget)
	expectedFileCount := (int(logSize) + renamingByteSize - 1) / renamingByteSize
	testutil.AssertEquals(expectedFileCount, len(logFilePaths), t, "len(logFilePaths)")

	expectedLogSize := int64(0)
	for _, filePath := range logFilePaths {
		stat, err := os.Stat(filePath)
		testutil.AssertNil(err, t, "err of os.Stat(filePath)")
		testutil.AssertTrue(stat.Size() <= int64(renamingByteSize), t, "max size of "+filePath)
		expectedLogSize += stat.Size()
	}
	testutil.AssertEquals(expectedLogSize, logSize, t, "logSize")
}

func TestMultiAppender(t *testing.T) {
	logFilePath := testutil.DetermineTestCaseFilePathAt("multiAppender", "log", true, true, testResourceTarget)

	os.Clearenv()
	logger.Reset()

	os.Setenv("TYPEWRITER_LOG_LEVEL", "INFO")
	os.Setenv("TYPEWRITER_LOG_APPENDER_TYPE", "FILE,STDOUT")
	os.Setenv("TYPEWRITER_LOG_APPENDER_FILE", logFilePath)
	os.Setenv("TYPEWRITER_LOG_FORMATTER_PARAMETER_TIME_LAYOUT", time.DateTime)

	for i := 0; i < 10; i++ {
		logger.Information("some info message ", i)
	}

	stat, err := os.Stat(logFilePath)
	testutil.AssertNil(err, t, "err of os.Stat(logFilePath)")
	testutil.AssertEquals(int64(541), stat.Size(), t, "stat.Size()")
}

func waitForStartTime() {
	second := time.Now().Second()
	if second > 0 && second < 10 {
		return
	}
	fmt.Println("Wait", 70-second, "seconds for starting point of ten seconds after each minute")
	time.Sleep(time.Duration(70-second) * time.Second)
}

func logForFileAppenderCronRename(thread int, c chan []int) {
	millisPerIteration := 101 + rand.IntN(900)
	iterations := calcMillisToRun() / millisPerIteration

	fmt.Println("thread", thread, "with", iterations, "iterations every", millisPerIteration, "millis")

	for i := range iterations {
		level := rand.IntN(9) + 1
		switch level {
		case common.DEBUG_SEVERITY:
			logger.Debug("some debug message", thread, i)
		case common.INFORMATION_SEVERITY:
			logger.Information("some info message", thread, i)
		case common.WARNING_SEVERITY:
			logger.Warning("some warn message", thread, i)
		case common.ERROR_SEVERITY:
			logger.Error("some error message", thread, i)
		case common.FATAL_SEVERITY:
			logger.Fatal("some fatal message", thread, i)
		case common.DEBUG_SEVERITY + 5:
			logger.DebugWithCorrelation(strconv.Itoa(thread), "some debug message with correlation", i)
		case common.INFORMATION_SEVERITY + 5:
			logger.InformationWithCorrelation(strconv.Itoa(thread), "some info message with correlation", i)
		case common.WARNING_SEVERITY + 5:
			logger.WarningWithCorrelation(strconv.Itoa(thread), "some warn message with correlation", i)
		case common.ERROR_SEVERITY + 5:
			logger.ErrorWithCorrelation(strconv.Itoa(thread), "some error message with correlation", i)
		case common.FATAL_SEVERITY + 5:
			logger.FatalWithCorrelation(strconv.Itoa(thread), "some fatal message with correlation", i)
		}

		time.Sleep(time.Duration(millisPerIteration) * time.Millisecond)
	}

	c <- []int{thread, iterations}
}

func logForFileAppenderSizeRename(thread int, c chan []int) {
	millisPerIteration := 101 + rand.IntN(900)
	iterations := 10
	messageText := "SomeTestMessage"
	writtenSize := 0
	baseSize := len(fmt.Sprintln("{\"item\":0,\"message\":\"SomeTestMessage\",\"severity\":\"INFO\",\"thread\":0,\"time\":\"2006-01-02T15:04:05\"}"))
	if thread > 9 {
		baseSize++
	}

	fmt.Println("thread", thread, "with", iterations, "iterations every", millisPerIteration, "millis")

	customProperties := map[string]any{
		"thread": thread,
	}

	for i := range iterations {
		customProperties["item"] = i
		level := rand.IntN(4) + 1
		switch level {
		case common.DEBUG_SEVERITY:
			logger.DebugCustom(customProperties, messageText)
		case common.INFORMATION_SEVERITY:
			logger.InformationCustom(customProperties, messageText)
			writtenSize += baseSize
		case common.WARNING_SEVERITY:
			logger.WarningCustom(customProperties, messageText)
			writtenSize += baseSize
		case common.ERROR_SEVERITY:
			logger.ErrorCustom(customProperties, messageText)
			writtenSize += baseSize + 1
		case common.FATAL_SEVERITY:
			logger.FatalCustom(customProperties, messageText)
			writtenSize += baseSize + 1
		}

		time.Sleep(time.Duration(millisPerIteration) * time.Millisecond)
	}

	c <- []int{thread, iterations, writtenSize}
}

func calcMillisToRun() int {
	return minutesToRun * 60 * 1000
}
