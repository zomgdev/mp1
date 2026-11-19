package entities

import (
	"encoding/json"
	"math"
)

// TreeData представляет дерево меню как словарь папок и списков подписей.
type TreeData map[string]interface{}

// Scheme хранит узлы Nodes, связи Links и счётчики NextEntityID/NextLinkNo прежнего редактора.
type Scheme struct {
	Nodes        []interface{} `json:"nodes"`
	Links        []interface{} `json:"links"`
	NextEntityID int           `json:"nextEntityId"`
	NextLinkNo   int           `json:"nextLinkNo"`
}

// NewDefaultScheme создаёт и возвращает пустую схему с начальными счётчиками; параметров нет.
func NewDefaultScheme() Scheme {
	return Scheme{
		Nodes:        []interface{}{},
		Links:        []interface{}{},
		NextEntityID: 1,
		NextLinkNo:   1,
	}
}

// NormalizeScheme нормализует raw и возвращает схему; некорректные поля заменяются значениями по умолчанию.
func NormalizeScheme(raw map[string]interface{}) Scheme {
	scheme := NewDefaultScheme()
	if raw == nil {
		return scheme
	}

	if nodes, ok := raw["nodes"].([]interface{}); ok {
		scheme.Nodes = nodes
	}
	if links, ok := raw["links"].([]interface{}); ok {
		scheme.Links = links
	}
	if nextEntityID, ok := parseJSONInt(raw["nextEntityId"]); ok {
		scheme.NextEntityID = nextEntityID
	}
	if nextLinkNo, ok := parseJSONInt(raw["nextLinkNo"]); ok {
		scheme.NextLinkNo = nextLinkNo
	}

	return scheme
}

// parseJSONInt преобразует v в целое; возвращает число и признак успешного преобразования.
func parseJSONInt(v interface{}) (int, bool) {
	switch value := v.(type) {
	case int:
		return value, true
	case int8:
		return int(value), true
	case int16:
		return int(value), true
	case int32:
		return int(value), true
	case int64:
		return int(value), true
	case float32:
		if float32(math.Trunc(float64(value))) == value {
			return int(value), true
		}
	case float64:
		if math.Trunc(value) == value {
			return int(value), true
		}
	case json.Number:
		parsed, err := value.Int64()
		if err == nil {
			return int(parsed), true
		}
	}

	return 0, false
}
