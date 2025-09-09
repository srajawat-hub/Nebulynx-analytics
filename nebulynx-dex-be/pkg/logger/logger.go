package logger

import (
	"log"
	"os"
)

type Logger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	fatalLogger *log.Logger
}

func New() *Logger {
	return &Logger{
		infoLogger:  log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile),
		errorLogger: log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile),
		fatalLogger: log.New(os.Stderr, "FATAL: ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

func (l *Logger) Info(msg string, args ...interface{}) {
	l.infoLogger.Printf(msg+"\n", args...)
}

func (l *Logger) Error(msg string, args ...interface{}) {
	l.errorLogger.Printf(msg+"\n", args...)
}

func (l *Logger) Fatal(msg string, args ...interface{}) {
	l.fatalLogger.Fatalf(msg+"\n", args...)
}
