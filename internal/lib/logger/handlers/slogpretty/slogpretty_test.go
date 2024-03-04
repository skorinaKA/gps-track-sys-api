package slogpretty

import (
	"testing"
)

func TestSetupLogger(t *testing.T) {

	logger := SetupLogger("local")
	logger.Info("local-logger Info Test")
	logger.Debug("local-logger Debug Test")
	logger.Warn("local-logger Warning Test")
	logger.Error("local-logger Error Test")

	logger = SetupLogger("dev")
	logger.Info("dev-logger Info Test")
	logger.Debug("dev-logger Debug Test")
	logger.Warn("dev-logger Warning Test")
	logger.Error("dev-logger Error Test")

	logger = SetupLogger("prod")
	logger.Info("prod-logger Info Test")
	logger.Debug("prod-logger Debug Test")
	logger.Warn("prod-logger Warning Test")
	logger.Error("prod-logger Error Test")
}
