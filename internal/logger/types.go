// internal/logger/types.go

package logger

type Statement struct {
	Q      string        `json:"q"`
	Params []interface{} `json:"params"`
}

type TursoRequest struct {
	Statements []Statement `json:"statements"`
}

type LogLevel string

const (
	LogLevelInfo    LogLevel = "info"
	LogLevelSuccess LogLevel = "success"
	LogLevelWarning LogLevel = "warning"
	LogLevelError   LogLevel = "error"
)
