package main

import (
	"crypto/tls"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func tlsDialOption(serverName string) grpc.DialOption {
	tlsConfig := &tls.Config{ServerName: serverName}
	return grpc.WithTransportCredentials(credentials.NewTLS(tlsConfig))
}
