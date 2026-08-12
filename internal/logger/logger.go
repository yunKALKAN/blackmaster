package logger

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

type Logger struct {
	mu sync.Mutex
	l  *log.Logger
}

var instance *Logger
var once sync.Once

func Get() *Logger {
	once.Do(func() {

		_ = os.MkdirAll("logs", 0755)

		file, err := os.OpenFile(
			"logs/blackmaster.log",
			os.O_CREATE|os.O_WRONLY|os.O_APPEND,
			0644,
		)

		if err != nil {
			panic(err)
		}

		instance = &Logger{
			l: log.New(file, "", log.LstdFlags),
		}
	})

	return instance
}

func (l *Logger) Info(msg string) {

	l.mu.Lock()
	defer l.mu.Unlock()

	line := fmt.Sprintf("[INFO] %s %s",
		time.Now().Format(time.RFC3339),
		msg)

	fmt.Println(line)

	l.l.Println(line)
}

func (l *Logger) Error(msg string) {

	l.mu.Lock()
	defer l.mu.Unlock()

	line := fmt.Sprintf("[ERROR] %s %s",
		time.Now().Format(time.RFC3339),
		msg)

	fmt.Println(line)

	l.l.Println(line)
}
