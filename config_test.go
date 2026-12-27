package main

import (
	"testing"
	"time"
)

func TestConfigLocation(t *testing.T) {
	for _, tc := range []struct {
		input, name string
		minutes     int
	}{
		{"UTC", "UTC", 0},
		{"Asia/Shanghai", "Asia/Shanghai", 480},
		{" Asia/Kolkata ", "Asia/Kolkata", 330},
		{"UTC+8", "UTC+8", 480},
		{"UTC-5", "UTC-5", -300},
		{"UTC+08:00", "UTC+8", 480},
		{"UTC+5:30", "UTC+5:30", 330},
		{"UTC-03:30", "UTC-3:30", -210},
		{"GMT+8", "UTC+8", 480},
		{"  gMt+08:00  ", "UTC+8", 480},
		{"+08:00", "UTC+8", 480},
		{"+8", "UTC+8", 480},
		{"UTC+0", "UTC+0", 0},
		{"utc-00:00", "UTC+0", 0},
		{"-00:30", "UTC-0:30", -30},
		{"UTC-12:00", "UTC-12", -720},
		{"UTC+14:00", "UTC+14", 840},
		{"UTC+13:59", "UTC+13:59", 839},
	} {
		t.Run(tc.input, func(t *testing.T) {
			c := defaults()
			c.Timezone = tc.input
			loc, err := c.location()
			if err != nil {
				t.Fatal(err)
			}
			_, offset := time.Date(2026, 1, 1, 0, 0, 0, 0, loc).Zone()
			if loc.String() != tc.name || offset != tc.minutes*60 {
				t.Fatalf("location = %s with offset %ds, want %s with offset %ds", loc, offset, tc.name, tc.minutes*60)
			}
		})
	}
	for _, input := range []string{"", "Local", " local ", "UTC+25", "UTC+8:60", "UTC-12:01", "+14:01", "-13", "UTC+8:0", "UTC+0800", "UTC +8", "UTC8", "foo"} {
		t.Run(input, func(t *testing.T) {
			c := defaults()
			c.Timezone = input
			if _, err := c.location(); err == nil {
				t.Fatal("accepted invalid timezone")
			}
		})
	}
}
