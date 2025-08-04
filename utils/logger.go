package utils

import (
	"os"
	"io"

	"github.com/sirupsen/logrus"
)

var Log = logrus.New()

func InitLogger() {
	_ = os.Mkdir("logs", os.ModePerm)
	// Nivel de log
	Log.SetLevel(logrus.InfoLevel)

	// Formato JSON
	Log.SetFormatter(&logrus.JSONFormatter{})

	// Crear archivos de log
	errorFile, _ := os.OpenFile("logs/error.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	infoFile, _ := os.OpenFile("logs/info.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	allFile, _ := os.OpenFile("logs/combined.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)

	// Múltiples destinos
	Log.SetOutput(io.Discard) // Desactiva salida por consola

	Log.AddHook(&writerHook{
		Writer:    infoFile,
		LogLevels: []logrus.Level{logrus.InfoLevel},
	})
	Log.AddHook(&writerHook{
		Writer:    errorFile,
		LogLevels: []logrus.Level{logrus.ErrorLevel, logrus.FatalLevel, logrus.PanicLevel},
	})
	Log.AddHook(&writerHook{
		Writer:    allFile,
		LogLevels: logrus.AllLevels,
	})
}

type writerHook struct {
	Writer    *os.File
	LogLevels []logrus.Level
}

func (hook *writerHook) Fire(entry *logrus.Entry) error {
	line, err := entry.String()
	if err != nil {
		return err
	}
	_, err = hook.Writer.Write([]byte(line))
	return err
}

func (hook *writerHook) Levels() []logrus.Level {
	return hook.LogLevels
}
