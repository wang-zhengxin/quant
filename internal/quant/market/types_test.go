package market

import (
	"reflect"
	"testing"
	"time"
)

func TestToClosesAndTimestamps(t *testing.T) {
	first := time.Unix(60, 0).UTC()
	second := time.Unix(120, 0).UTC()
	closes, timestamps := ToClosesAndTimestamps([]KLine{
		{OpenTime: first, Close: 101.5},
		{OpenTime: second, Close: 102.25},
	})
	if !reflect.DeepEqual(closes, []float64{101.5, 102.25}) {
		t.Fatalf("unexpected closes: %+v", closes)
	}
	if !reflect.DeepEqual(timestamps, []int64{60, 120}) {
		t.Fatalf("unexpected timestamps: %+v", timestamps)
	}
}

func TestToClosesAndTimestampsEmpty(t *testing.T) {
	closes, timestamps := ToClosesAndTimestamps(nil)
	if len(closes) != 0 || len(timestamps) != 0 {
		t.Fatalf("expected empty slices, got %+v %+v", closes, timestamps)
	}
}
