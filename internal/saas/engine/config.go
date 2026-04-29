package engine

import "time"

type Config struct {
	Enabled            bool
	CronSpec           string
	BarIntervalSeconds int
	SeedBars           bool
	SeedBarCount       int
	Now                func() time.Time
}

func (c Config) normalized() Config {
	if c.CronSpec == "" {
		c.CronSpec = "*/1 * * * *"
	}
	if c.BarIntervalSeconds <= 0 {
		c.BarIntervalSeconds = 60
	}
	if c.SeedBarCount <= 0 {
		c.SeedBarCount = 60
	}
	if c.Now == nil {
		c.Now = func() time.Time { return time.Now().UTC() }
	}
	return c
}
