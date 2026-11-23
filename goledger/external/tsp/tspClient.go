package tsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/osamingo/checkdigit"
)

const API_URL = "http://ppgs.icsdev.ir/dariksend"

const MALIAT_IDENTITY_HEX = "A1111E"

//const MALIAT_IDENTITY_HEX = "A1111D"
//const MALIAT_IDENTITY_HEX = "DEF5GH"

const MALIAT_IDENTITY = "65111169"

//const MALIAT_IDENTITY = "65111168"
//const MALIAT_IDENTITY = "68697057172"

func Send(request *TspRequest) (*TspResponse, error) {

	request.Header.Inty = "1"
	//request.Header.Inno = fmt.Sprintf("%010x", int(request.Serial))
	request.Header.Inno = fmt.Sprintf("%010d", int(request.Serial))
	request.Header.Inp = "1"
	request.Header.Ins = "1"

	taxId, err := calculateMaliatIdentity(request.Date, request.Serial)
	if err != nil {
		return nil, err
	}

	request.Header.Taxid = taxId

	json_data, err := json.Marshal(map[string]interface{}{"bill": request})

	if err != nil {
		return nil, err
	}
	var res TspResponse

	fmt.Println(string(json_data))

	client := &http.Client{
		Timeout: time.Second * 10,
	}
	req, err := http.NewRequest("POST", API_URL, bytes.NewBuffer(json_data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("X-API-KEY", "darik@NKFd7RZEC2WLtuqhMUjNDBVrsHZgDLjb")
	req.SetBasicAuth("darik", "pJKvZXFp9SA9JC3q")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func calculateMaliatIdentity(date *time.Time, serial uint64) (string, error) {

	str := ""

	t1 := Date(1970, 1, 1)
	t2 := Date(date.Year(), int(date.Month()), date.Day())
	days := int(t2.Sub(t1).Hours() / 24)
	daysHex := fmt.Sprintf("%05x", days)

	serialHex := fmt.Sprintf("%010x", int(serial))
	vh := checkdigit.NewVerhoeff()
	vInput := fmt.Sprintf("%s%06d%012d", MALIAT_IDENTITY, days, serial)
	cd, err := vh.Generate(vInput)
	if err != nil {
		return "", err
	}
	str = fmt.Sprintf("%s%s%s%d", MALIAT_IDENTITY_HEX, daysHex, serialHex, cd)
	return strings.ToUpper(str), nil
}

func Date(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}
