package api

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"stratmastergodb/internal/config"
	"stratmastergodb/internal/logger"
	"sync"
	"time"
)

// структура для работы с API клиентом
// заполнение данной структуры происходит из конфига
// в файле config.yaml
// и в процессе выполнения программы
type APIClient struct {
	NameMine     string     // Название объекта
	URL          string     // URL для запросов
	Login        string     // Логин
	Password     string     // Пароль
	Token        string     // Токен авторизации
	ExpiresAt    time.Time  // Время истечения токена
	RefreshToken string     // Токен обновления
	Mutex        sync.Mutex // Мьютекс для безопасного доступа к данным
	BufferTime   int        // Время буфера для токена (в секундах)
	Https        bool       // Использовать HTTPS
}

// структура токена для авторизации
type AuthResponse struct {
	AccessToken      string `json:"access_token"`
	IdToken          string `json:"id_token"`
	ExpiresIn        int    `json:"expires_in"`
	RefreshExpiresIn int    `json:"refresh_expires_in"`
	RefreshToken     string `json:"refresh_token"`
	TokenType        string `json:"token_type"`
	NotBeforePolicy  int    `json:"not_before_policy"`
	SessionState     string `json:"session_state"`
	Scope            string `json:"scope"`
}

// NewAPIClient инициализирует и возвращает новый экземпляр APIClient.
func NewAPIClient(name, url, login, password string, https bool) *APIClient {
	return &APIClient{
		NameMine: name,
		URL:      url,
		Login:    login,
		Password: password,
		Https:    https,
	}
}

// GetToken возвращает токен авторизации для клиента. добавляет в структуру токен и время его получения
func (c *APIClient) GetToken(cfg *config.Config) error {

	// c.Mutex.Lock()
	// defer c.Mutex.Unlock()
	log := logger.GetLogger()
	// Если токен еще не истек, возвращаем егоsss
	// log.Info("Выполняется проверка токена ")
	// if c.ExpiresAt.After(time.Now().Add(time.Duration(c.BufferTime) * time.Second)) {
	// 	slog.Info("Токен не истек")
	// 	return nil
	// }

	// обновляем токен
	if c.Token != "" {
		log.Info("Токен истек начинается обновление токена")
		token, err := c.RefreshTokens()
		if err != nil {
			for i := range cfg.Api {
				if cfg.Api[i].Name == c.NameMine {
					cfg.Api[i].Connected = false
				}
			}
			return err
		}
		c.Token = token.AccessToken

		for i := range cfg.Api {
			if cfg.Api[i].Name == c.NameMine {
				cfg.Api[i].Connected = true
			}
		}
		return nil
	}
	// Получаем новый токен
	log.Info("Токен истек начинается получение нового токена")
	token, err := c.Auth()
	if err != nil {
		log.Info("Ошибка при получении токена")
		for i := range cfg.Api {
			if cfg.Api[i].Name == c.NameMine {
				cfg.Api[i].Connected = false
			}
		}
		return err
	}
	c.Token = token.AccessToken
	c.ExpiresAt = time.Now().Add(time.Duration(token.ExpiresIn-100) * time.Second)
	c.RefreshToken = token.RefreshToken

	for i := range cfg.Api {
		if cfg.Api[i].Name == c.NameMine {
			cfg.Api[i].Connected = true
		}
	}
	log.Info("Токен получен")
	return nil
}

// Auth выполняет аутентификацию и возвращает токен авторизации.
// Возвращает ошибку, если запрос не удался.
// Возвращает ошибку, если декодирование JSON не удалось.
// Возвращает ошибку, если токен не был получен.
func (c *APIClient) Auth() (*AuthResponse, error) {
	log := logger.GetLogger()
	var urlToken string
	log.Info("Начало аутентификации")
	fmt.Println(c.Https)
	fmt.Println(c.URL)
	if c.Https {
		urlToken = "https://identity." + c.URL + "/api/v1/identity/login"
	} else {
		urlToken = "http://identity." + c.URL + "/api/v1/identity/login"
	}
	log.Info(urlToken)
	body := []byte(`{"username":"` + c.Login + `","password":"` + c.Password + `"}`)

	log.Info(string(body))
	// Отправляем POST-запрос на URL
	//log.Info("Отправка запроса на получение токена")
	resp, err := ResponseToken(urlToken, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// // Читаем и декодируем JSON-ответ
	var token AuthResponse
	bodyToken, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	//log.Info(string(bodyToken))
	err = json.Unmarshal(bodyToken, &token)
	if err != nil {
		return nil, err
	}

	return &token, nil
}

// ResponseToken выполняет запрос на получение токена авторизации.
func ResponseToken(url string, body []byte) (*http.Response, error) {

	log := logger.GetLogger()
	log.Info("Отправка POST запроса на получение токена")
	// log.Info(url)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	return client.Do(req)
}

func (c *APIClient) RefreshTokens() (*AuthResponse, error) {
	log := logger.GetLogger()
	var urlToken string
	log.Info("Начало обновления токена")
	if c.Https {
		urlToken = "https://identity." + c.URL + "/api/v1/identity/refresh"
	} else {
		urlToken = "http://identity." + c.URL + "/api/v1/identity/refresh"
	}
	log.Info(urlToken)
	body := []byte(`{"refresh_token":"` + c.RefreshToken + `"}`)

	log.Info(string(body))
	// Отправляем POST-запрос на URL
	//log.Info("Отправка запроса на получение токена")
	// при наличии ошибок необходимо повторить запрос на получение токена n раз с промежутком в 3 секунды
	var resp *http.Response
	var err error
	for attempt := 1; attempt <= 5; attempt++ {
		resp, err = ResponseToken(urlToken, body)

		if err == nil {
			break
		}
		if attempt < 5 {
			logger.GetLogger().Warn(
				"Ошибка при выполнении POST запроса на обновление токена",
				slog.String("url", urlToken),
				slog.Int("attempt", attempt),
				slog.String("error", err.Error()),
			)
			time.Sleep(3 * time.Second)
		}
	}

	if resp == nil {
		return nil, fmt.Errorf("не удалось получить ответ от сервера при обновлении токена")
	}
	defer resp.Body.Close()

	// // Читаем и декодируем JSON-ответ
	var token AuthResponse
	bodyToken, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	//log.Info(string(bodyToken))
	err = json.Unmarshal(bodyToken, &token)
	if err != nil {
		return nil, err
	}

	return &token, nil
}

// MakeGetRequest выполняет GET-запрос к указанному URL и возвращает ответ в виде байтового среза.
func MakeGetRequest(apcl *APIClient, url string, cfg *config.Config) ([]byte, error) {

	// Обработка паники
	defer func() {
		if r := recover(); r != nil {
			// Зарегистрировать панику с уровнем "error"
			log := logger.GetLogger()
			log.Error("Программа вызвала панику:",
				"recovered", r,
				"stack_trace", string(debug.Stack()),
			)
		}
	}()
	//если токен получен больше времени чем указано в конфиге
	for _, api := range cfg.Api {
		if api.Name == apcl.NameMine {
			if !api.Connected {
				return nil, fmt.Errorf("APIClient не подключен: %s", apcl.NameMine)
			}
		}
	}

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	var response *http.Response
	for attempt := 1; attempt <= 5; attempt++ {

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Add("Authorization", "Bearer "+apcl.Token)

		response, err = client.Do(req)
		if err == nil {
			break
		}
		if attempt < 5 {
			logger.GetLogger().Warn(
				"Ошибка при выполнении GET-запроса",
				slog.String("url", url),
				slog.Int("attempt", attempt),
				slog.String("error", err.Error()),
			)
			time.Sleep(3 * time.Second)
		}
	}
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	// Проверка кода ответа
	if response.StatusCode != http.StatusOK {
		if response.StatusCode == http.StatusUnauthorized {
			return nil, fmt.Errorf("не авторизован: %d", response.StatusCode)
		}
		return nil, fmt.Errorf("ответ не 200: %d", response.StatusCode)
	}

	// Читаем тело ответа
	respBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	return respBody, nil
}
