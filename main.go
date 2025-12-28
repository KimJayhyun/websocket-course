package main

// 모듈명/패키지명

import (
	"websocket_course/network"
)

// func init() {
// 	log.Println("먼저 시작됩니다.")
// }

func main() {
	network := network.NewServer()

	network.StartServer()
}