package handler

import (
	"fmt"
	"source/src/skl6g/config"
)

func AMFSelection() string {
	AmfAddress := fmt.Sprintf("%s:%s", config.Ip, config.NewAmf)
	return AmfAddress
}
