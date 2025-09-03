package models

import (
	"encoding/json"
	"io/ioutil"
	"time"
)

type Configuration struct {
	BackendUrl string   `json:"backendUrl"`
	Env        string   `json:"env"`
	Database   DataBase `json:"database"`
	ShowLogs   bool     `json:"show_logs"`
}

type DataBase struct {
	Username          string        `json:"username"`
	Password          string        `json:"password"`
	Host              string        `json:"host"`
	Port              string        `json:"port"`
	DatabaseName      string        `json:"databaseName"`
	MaxConnections    int32         `json:"maxConn"`
	ConnectionTimeout time.Duration `json:"connTimeout"`
}

var Config Configuration

func LoadConfig(filename string) error {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return err
	}

	err = json.Unmarshal(data, &Config)
	if err != nil {
		return err
	}

	return nil
}
