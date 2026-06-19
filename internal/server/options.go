package server

import "time"

type Options struct {
	ShutdownTimeout time.Duration
	MaxRecvMsgSize  int
	EnableReflect   bool
}

func DefaultOptions() Options {
	return Options{
		ShutdownTimeout: 10 * time.Second,
		MaxRecvMsgSize:  4 * 1024 * 1024,
		EnableReflect:   true,
	}
}
