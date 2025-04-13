package gas

import (
	"encoding/json"
	"fmt"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/common"
)

func GetGasData(apcl *api.APIClient) (*ResponseGasData, error) {
	rg := &ResponseGasData{}
	if apcl.Token != "" {
		url, err := common.GenerateURL(apcl.URL, "gas", apcl.Https)
		if err != nil {
			return nil, err
		}
		respBody, err := api.MakeGetRequest(apcl, url)
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(respBody, rg)
		if err != nil {
			return nil, err
		}
		return rg, nil
	} else {
		return nil, fmt.Errorf("токен не получен получение даных не возможно")
	}

}
