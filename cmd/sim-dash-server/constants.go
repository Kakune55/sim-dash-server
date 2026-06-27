package main

import "time"

const (
	internalQuotaRefreshCommand = "__quota-refresh"

	defaultBaudRate          = 115200
	defaultPollInterval      = 250 * time.Millisecond
	defaultHeartbeatInterval = 60 * time.Second
	defaultSerialTimeout     = 1200 * time.Millisecond
	defaultStateMaxAge       = 300 * time.Second
	defaultQuotaTTL          = 60 * time.Second
	defaultIdleSleepDelay    = 15 * time.Second

	defaultDisplayBrightness         = 16
	defaultMeterSmoothMS             = 450
	defaultDeviceSleepTimeoutSeconds = 180
)
