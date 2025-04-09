package staff

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/common"
	"stratmastergodb/internal/logger"
	"time"
)

func (s *RespStaff) NotLocation(*RespStaff) error {
	dateNow := time.Now().UnixMilli()

	for _, val := range s.Data {
		if (dateNow - val.Timestamp) > 900000 {
			fmt.Println("Staff ID: ", val.SourceNodeAddress, " - not location")
		}
	}

	return nil
}

// GetDataStaff предназначена для получения данных по персоналу на данный момент зарегистрированного в системе
func GetDataStaff(apcl *api.APIClient) (*RespStaff, error) {
	resp := &RespStaff{}
	var respBody []byte
	var log = logger.GetLogger()
	log.Info("Начало получения данных по меткам на данный момент")
	if apcl.Token != "" {

		url, err := common.GenerateURL(apcl.URL, "staff", apcl.Https)
		if err != nil {
			return nil, err
		}
		log.Info(url)

		retriers := 5
		for i := 0; i < retriers; i++ {
			respBody, err = api.MakeGetRequest(apcl, url)
			if err != nil {
				log.Warn("Ошибка при получении данных по меткам: ",
					slog.String("Ошибка", err.Error()),
					slog.String("->", "выполняется повторная попытка"),
				)
				time.Sleep(2 * time.Second)
			} else {
				break
			}
		}

		//fmt.Println(string(respBody))
		err = json.Unmarshal(respBody, &resp)
		if err != nil {
			return nil, err
		}

		return resp, nil
	} else {
		return nil, fmt.Errorf("токен не получен получение даных не возможно")
	}
}

// func (s *RespStaff) GetLocOfNode(externalID int64) (*RespStaff, error){

// }

//выбрать все метки из матадмина
