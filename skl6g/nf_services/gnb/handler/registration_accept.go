package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
	models2 "source/skl6g/nf_services/amf/models"
)

func HandleRegistrationAccept(c echo.Context) error {
	req, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		fmt.Println("ioutil readall err", err)
		return c.String(http.StatusNotFound, "Gnb accept registration accept failed")
	}

	var registrationAccept models2.RegistrationAccept
	err = json.Unmarshal(req, &registrationAccept)
	if err != nil {
		fmt.Println("json unmarshal err", err)
		return c.String(http.StatusNotFound, "Gnb accept registration accept failed")
	}
	c.String(http.StatusOK, "Gnb accept registration accept succeed")

	//将Registration Accept Message原封不动转发到UE
	registrationAcceptMessageJson, err := json.Marshal(registrationAccept)
	if err != nil {
		fmt.Println("json marshal err", err)
		return err
	}
	reader := bytes.NewReader(registrationAcceptMessageJson)
	gnbServiceAddress := fmt.Sprintf("http://%s:%s/ue/RegistrationAccept", config2.Ip, config2.UePort)
	resp, err := http.Post(gnbServiceAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil || resp.StatusCode != http.StatusOK {
		fmt.Println("Gnb send registration accept failed")
		return err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("ioutil readall err", err)
		return err
	}
	fmt.Println(string(body))
	return nil
}
