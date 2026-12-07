//go:build !android

package mobile

import "net"

func configureLocalSocket(*net.UDPConn) error { return nil }
