package config

import (
	"os"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Api      []ApiConfig    `yaml:"api_clients"`
	DataBase DataBaseConfig `yaml:"database"`
	App      AppConfig      `yaml:"app"`
}

type DataBaseConfig struct {
	DbName   string `yaml:"name"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Driver   string `yaml:"driver"`
}

type ApiConfig struct {
	Name       string             `yaml:"name"`
	NameRus    string             `yaml:"name_rus"`
	Adress     string             `yaml:"adress"`
	Https      bool               `yaml:"https"`
	User       string             `yaml:"user"`
	Password   string             `yaml:"password"`
	Cma        map[string]float32 `yaml:"cma_val"`
	TimeZone   string             `yaml:"timezone"`
	Connected  bool               `yaml:"connected"`
	Many       bool               `yaml:"many"`      // флаг для работы с несколькими шахтами
	ManyName   []ManyName         `yaml:"many_name"` // список шахт для работы с несколькими шахтами
	Zabbix     ZabbixConfig       `yaml:"zabbix"`
	ZabbixMany []ZabbixConfig     `yaml:"zabbix_many"`
}

type ManyName struct {
	Id      int    `yaml:"id"`
	Name    string `yaml:"name"`
	NameRus string `yaml:"name_rus"`
}

type AppConfig struct {
	Mode           string `yaml:"mode"`
	LogLevel       string `yaml:"log_level"`
	TimeOut        int    `yaml:"timeout"`
	LogFormat      string `yaml:"log_format"`
	LogFile        string `yaml:"log_file"`
	BatVolt        int    `yaml:"bat_volt"`
	TimeOutToken   int    `yaml:"timeout_token"`
	TimeOutBat     string `yaml:"time_for_bat"`
	Port           int    `yaml:"port"`
	MyIP           string `yaml:"my_ip"`
	TimeHistoryGas int    `yaml:"time_history_gas"`
	ReportGas      int    `yaml:"report_gas"`
}

// TODO Дополнить пои необходимости конфигурацию по zabbix
type ZabbixConfig struct {
	Host         string `yaml:"host"`
	Version      string `yaml:"version"` // получим в процессе работы
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	UpsGroupId   int    `yaml:"ups_group_id"`
	UpsGroupName string `yaml:"ups_group_name"`
	Token        string
}

// type Cma struct {
// 	CH4 int `yaml:"CH4"`
// 	CO  int `yaml:"CO"`
// 	CO2 int `yaml:"CO2"`
// 	O2  int `yaml:"O2"`
// }

func NewConfig(path string) (*Config, error) {

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg Config
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, err
	}
	cfg.App.TimeHistoryGas = daysToSeconds(cfg.App.TimeHistoryGas) // Конвертируем дни в миллисекунды
	cfg.App.ReportGas = daysToSeconds(cfg.App.ReportGas)           // Конвертируем дни в миллисекунды
	return &cfg, nil
}

func daysToSeconds(days int) int {
	return days * 24 * 60 * 60 // Конвертируем дни в ?миллисекунды
}
