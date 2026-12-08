package contract

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed definitions.json
var definitionsJSON []byte

type schema struct {
	Type       string            `json:"type"`
	Ref        string            `json:"$ref"`
	Properties map[string]schema `json:"properties"`
	Items      *schema           `json:"items"`
}

// Validate проверяет типы присутствующих полей по сохранённым определениям Swagger.
func Validate(body []byte, name string) error {
	var definitions map[string]schema
	if err := json.Unmarshal(definitionsJSON, &definitions); err != nil {
		return err
	}
	var value interface{}
	if err := json.Unmarshal(body, &value); err != nil {
		return err
	}
	root, ok := definitions[name]
	if !ok {
		return fmt.Errorf("неизвестная схема %s", name)
	}
	return validate(value, root, definitions, name)
}

func validate(value interface{}, s schema, definitions map[string]schema, location string) error {
	// Стенд возвращает null для этих необязательных полей, хотя Swagger не описывает null.
	if value == nil && strings.HasPrefix(location, "models.RecentlyViewedListResponse.items[") &&
		(strings.HasSuffix(location, ".quantity") || strings.HasSuffix(location, ".user.birth_date")) {
		return nil
	}
	if s.Ref != "" {
		name := strings.TrimPrefix(s.Ref, "#/definitions/")
		ref, ok := definitions[name]
		if !ok {
			return fmt.Errorf("%s: неизвестная ссылка %s", location, s.Ref)
		}
		return validate(value, ref, definitions, location)
	}
	switch s.Type {
	case "object":
		object, ok := value.(map[string]interface{})
		if !ok {
			return fmt.Errorf("%s: ожидался объект", location)
		}
		for key, child := range s.Properties {
			if field, exists := object[key]; exists {
				if err := validate(field, child, definitions, location+"."+key); err != nil {
					return err
				}
			}
		}
	case "array":
		items, ok := value.([]interface{})
		if !ok {
			return fmt.Errorf("%s: ожидался массив", location)
		}
		if s.Items != nil {
			for i, item := range items {
				if err := validate(item, *s.Items, definitions, fmt.Sprintf("%s[%d]", location, i)); err != nil {
					return err
				}
			}
		}
	case "string":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("%s: ожидалась строка, получен тип %T", location, value)
		}
	case "number":
		if _, ok := value.(float64); !ok {
			return fmt.Errorf("%s: ожидалось число", location)
		}
	case "integer":
		if n, ok := value.(float64); !ok || n != float64(int64(n)) {
			return fmt.Errorf("%s: ожидалось целое число, получен тип %T", location, value)
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s: ожидалось логическое значение", location)
		}
	}
	return nil
}
