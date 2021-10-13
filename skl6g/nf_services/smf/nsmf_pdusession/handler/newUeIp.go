package handler

import (
	"math/rand"
	"strconv"
)

func createUeIp() string {
	ueIpList := []string{strconv.Itoa(rand.Intn(100)), strconv.Itoa(rand.Intn(100)),
		strconv.Itoa(rand.Intn(100)), strconv.Itoa(rand.Intn(10)),}
	ueIp := ueIpList[0] + "." + ueIpList[1] + "." + ueIpList[2] + "." + ueIpList[3]
	return ueIp
}
