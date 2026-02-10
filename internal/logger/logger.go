package logger

import (
	"log/slog"
	"os"

	"github.com/lmittmann/tint"
)

var Logger *slog.Logger

func InitLogger() {
	Logger = slog.New(tint.NewHandler(os.Stdout, nil))
}
