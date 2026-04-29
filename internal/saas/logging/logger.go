package logging

import "go.uber.org/zap"

func New(appRole string) (*zap.Logger, error) {
	if appRole == "dev" {
		return zap.NewDevelopment()
	}
	return zap.NewProduction()
}
