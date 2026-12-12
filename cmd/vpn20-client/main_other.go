//go:build !windows && !linux && !darwin

package main

import "fmt"

func main() {
	fmt.Println("VPN20 Client service is currently supported on Windows; Android uses the APK.")
}
