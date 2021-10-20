package handler

import (
	"fmt"
	config2 "source/skl6g/config"
)

func AMFSelection() string {
	AmfAddress := fmt.Sprintf("%s:%s", config2.Ip, config2.NewAmf)
	return AmfAddress
}
