package sender

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func SendData(url string, data interface{}) error {

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	fmt.Println("Data sent. Status:", resp.Status)

	return nil
}