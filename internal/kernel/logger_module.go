package kernel

import "github.com/mucize/mios/internal/logger"

// LoggerModule integrates the logger service into the kernel lifecycle.
type LoggerModule struct {
	log *logger.Logger
}

func NewLoggerModule() *LoggerModule {
	return &LoggerModule{}
}

func (m *LoggerModule) Name() string {
	return "Logger"
}

func (m *LoggerModule) Requires() []string {
	return nil
}

func (m *LoggerModule) Start() error {
	m.log = logger.Get()
	m.log.Info("LoggerModule started")
	return nil
}

func (m *LoggerModule) Stop() error {
	if m.log != nil {
		m.log.Info("LoggerModule stopped")
	}
	return nil
}
