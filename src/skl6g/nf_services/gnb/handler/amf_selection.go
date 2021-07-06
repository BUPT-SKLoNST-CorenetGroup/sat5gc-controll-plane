package handler

import (
	"fmt"
)

func AMFSelection() string {
	AmfAddress := fmt.Sprintf("%s:%s", config.Ip, config.NewAmf)
	return AmfAddress
}
