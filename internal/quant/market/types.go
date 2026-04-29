package market

import "time"

type KLine struct {
	OpenTime  time.Time
	CloseTime time.Time
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    float64
}

func ToClosesAndTimestamps(klines []KLine) ([]float64, []int64) {
	closes := make([]float64, 0, len(klines))
	timestamps := make([]int64, 0, len(klines))
	for _, kline := range klines {
		closes = append(closes, kline.Close)
		timestamps = append(timestamps, kline.OpenTime.Unix())
	}
	return closes, timestamps
}
