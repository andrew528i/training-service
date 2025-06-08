package shared

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

var Logger zerolog.Logger

func init() {
	zerolog.TimeFieldFormat = time.DateTime
	Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()
}
