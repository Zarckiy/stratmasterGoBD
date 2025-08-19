package gas

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"runtime/debug"
	"stratmastergodb/internal/api"
	"stratmastergodb/internal/common"
	"stratmastergodb/internal/config"
)

func GetGasData(apcl *api.APIClient, cfg *config.Config, log *slog.Logger) (*ResponseGasData, error) {
	// Обработка паники
	defer func() {
		if r := recover(); r != nil {
			// Зарегистрировать панику с уровнем "error"
			log.Error("Программа вызвала панику:",
				"recovered", r,
				"stack_trace", string(debug.Stack()),
			)
		}
	}()
	rg := &ResponseGasData{}
	if apcl.Token != "" {
		url, err := common.GenerateURL(apcl.URL, "gas", apcl.Https)
		if err != nil {
			return nil, err
		}
		respBody, err := api.MakeGetRequest(apcl, url, cfg)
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
