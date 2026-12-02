package types

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Log struct {
	ID             int    `json:"id"`
	Time           string `json:"time"`
	Level          string `json:"level"`
	Prefix         string `json:"prefix"`
	Mapping        string `json:"mapping"`
	URL            string `json:"url"`
	RequestMethod  string `json:"requestMethod"`
	RequestBody    string `json:"requestBody"`
	ResponseBody   string `json:"responseBody"`
	ResponseStatus string `json:"responseStatus"`
}

type LogColumn struct {
	ID             int    `json:"id"`
	Time           string `json:"time"`
	Level          string `json:"level"`
	Prefix         string `json:"prefix"`
	Mapping        string `json:"mapping"`
	RequestMethod  string `json:"requestMethod"`
	ResponseStatus string `json:"responseStatus"`
}

const maxLogs = 500

var Logs []Log
var logId int
var mu sync.Mutex

func GetLogColumns() []LogColumn {
	mu.Lock()
	defer mu.Unlock()
	logColumns := make([]LogColumn, 0, len(Logs))
	for i := len(Logs) - 1; i >= 0; i-- { // 新的在前，避免每次全量 sort
		log := Logs[i]
		logColumns = append(logColumns, LogColumn{
			ID:             log.ID,
			Time:           log.Time,
			Level:          log.Level,
			Prefix:         log.Prefix,
			Mapping:        log.Mapping,
			RequestMethod:  log.RequestMethod,
			ResponseStatus: log.ResponseStatus,
		})
	}
	return logColumns
}

func Info(log Log) {
	mu.Lock()
	logId++
	log.ID = logId
	if Logs == nil {
		Logs = make([]Log, 0, 100)
	}
	if log.Time == "" {
		log.Time = time.Now().Format("2006-01-02 15:04:05")
	}
	column := LogColumn{
		ID:             log.ID,
		Time:           log.Time,
		Level:          log.Level,
		Prefix:         log.Prefix,
		Mapping:        log.Mapping,
		RequestMethod:  log.RequestMethod,
		ResponseStatus: log.ResponseStatus,
	}
	Logs = append(Logs, log)
	if len(Logs) > maxLogs {
		Logs = Logs[len(Logs)-maxLogs:]
	}
	mu.Unlock()
	if app := application.Get(); app != nil {
		app.Event.Emit("log:updated", column)
	}
}

func DetailInfo(id int) (Log, error) {
	mu.Lock()
	defer mu.Unlock()
	for _, log := range Logs {
		if log.ID == id {
			return log, nil
		}
	}
	return Log{}, fmt.Errorf("log with id %d not found", id)
}

func LevelDispatch(code int) string {
	switch {
	case code >= 500:
		return "ERROR"
	case code >= 400:
		return "WARN"
	default:
		return "INFO"
	}
}

func FullRequestURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		scheme = strings.Split(p, ",")[0]
		scheme = strings.TrimSpace(scheme)
	}
	host := r.Host
	if h := r.Header.Get("X-Forwarded-Host"); h != "" {
		host = strings.Split(h, ",")[0]
		host = strings.TrimSpace(host)
	}
	return scheme + "://" + host + r.RequestURI
}
