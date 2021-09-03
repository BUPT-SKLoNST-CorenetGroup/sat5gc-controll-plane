package main

import "C"
import (
	"fmt"
	"github.com/labstack/echo"
	"source/skl6g/nf_services/amf/models"
	handler2 "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas"
	"unsafe"
)

//这里的Common Procedure是排除了Auth和SecurityMode的，特指Registered之后的CommonProcedure
func transfer(str string)[]byte{
	result := []byte{}
	for i:=0;i<len(str);i+=2{
		var x,y uint8
		if str[i] >= '0' && str[i] <= '9'{
			x = str[i] - '0'
		}else if str[i] >= 'a' && str[i] <= 'f'{
			x = str[i] - 'a' + 10
		}
		if str[i+1] >= '0' && str[i+1] <= '9'{
			y = str[i+1] - '0'
		}else if str[i+1] >= 'a' && str[i+1] <= 'f'{
			y = str[i+1] - 'a' + 10
		}
		result = append(result,x << 4 | y)
	}
	return result
}
func main() {
	e := echo.New()
	handler2.Init(e.Group(""), "8081")
	ue := models.AMFUe{
		SmContextList: make(map[int32]*models.SmContext),
		AccessType:    map[models.AccessType]bool{models.G3PP_ACCESS: true, models.NON_3_GPP_ACCESS: false},
	}
	nas.InitUEFSM(&ue)
	if ue.NASFSM == nil{
		fmt.Println("ue.NASFSM is nil")
		return
	}
	fmt.Println(ue.NASFSM.Current())
	str1 := "7e02bf790734027e00670100152e0101c1ffff91a12801007b000780000a00000d00120181220401010203250908696e7465726e6574"
	str := transfer(str1)
	x := C.long(1)
	nas.HandleNAS(&ue,unsafe.Pointer(&x),str)
}

