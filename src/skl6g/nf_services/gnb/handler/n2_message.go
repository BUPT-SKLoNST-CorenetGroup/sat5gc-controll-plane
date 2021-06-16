package handler

import (
	"../../models"
)
func TransferAnMessageToN2Message(AnMessage *models.AnMessage)models.N2Message{
	var N2Message models.N2Message

	N2Message.RegistrationRequest = AnMessage.RegistrationRequest
}

func SendN2Message(N2Message models.N2Message,AmfAddress string){

	//resp,err := http.Post(AmfAddress,)
}

