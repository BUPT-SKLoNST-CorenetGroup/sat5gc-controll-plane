package handler
import (
	"../../config"
	"fmt"
)
func AMFSelection()string{
	AmfAddress := fmt.Sprintf("%s:%s",config.Ip,config.AmfPort)
	return AmfAddress
}