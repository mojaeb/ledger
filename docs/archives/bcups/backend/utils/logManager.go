package utils

import (
	"fmt"
	"github.com/amoghe/distillog"
	"gopkg.in/natefinch/lumberjack.v2"
	"strings"
	"time"
)

// write log messages to log file in logs directory .
func Log(level string, message interface{}) {
	t := time.Now()

	fmt.Printf("[%s] %s > %v \n", level, t.Format(time.RFC3339), message)

	logHandler := &lumberjack.Logger{
		// If there is no log file, it automatically creates the log file.
		Filename:   "logs/application.log",
		MaxSize:    10, // megabytes
		MaxBackups: 10,
		//MaxAge:     30, // days
		Compress: false,
	}

	logger := distillog.NewStreamLogger(level, logHandler)
	defer logger.Close()

	distillog.SetOutput(logHandler)

	// write logs by given log level .
	switch strings.TrimSpace(level) {
	case "error":
		logger.Errorf("%s", message)
		break
	case "info":
		logger.Infof("%s", message)
		break
	case "warning":
		logger.Warningf("%s", message)
		break
	case "debug":
		logger.Debugf("%s", message)
		break
	default:
		logger.Errorf("%s", message)
		break
	}

}
