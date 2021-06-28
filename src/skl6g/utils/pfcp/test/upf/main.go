package main

import (
	"fmt"
	"source/src/skl6g/utils/pfcp/N4/dispatcher"
	"source/src/skl6g/utils/pfcp/N4/udp"
	"time"
)

func main() {
	fmt.Println("main executed")
	udp.Run(dispatcher.Dispatch, "127.0.0.2:8805")
	time.Sleep(time.Second * 100)
}
