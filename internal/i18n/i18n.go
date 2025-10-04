package i18n

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

var (
	translations map[string]map[string]string
	once         sync.Once
)

func LoadTranslation() error {
	var Error error
	once.Do(func() {
		translations = make(map[string]map[string]string)

		if ruData, err := os.ReadFile("locale/ru.json"); err == nil {
			ruMap := make(map[string]string)
			json.Unmarshal(ruData, &ruMap)
			translations["ru"] = ruMap
		} else {
			Error = fmt.Errorf("failed to load ru translation: %w", err)
			return
		}

		if enData, err := os.ReadFile("locale/en.json"); err == nil {
			enMap := make(map[string]string)
			json.Unmarshal(enData, &enMap)
			translations["en"] = enMap
		} else {
			Error = fmt.Errorf("Failed to load english translation: %w", err)
		}
	})
	return Error
}

func GetTranslation(lang, key string) string {
	if TranslMap, exist := translations[lang]; exist {
		if answ, exist := TranslMap[key]; exist {
			return answ
		}
	}

	if TranslMap, exist := translations["en"]; exist {
		if answ, exist := TranslMap[key]; exist {
			return answ
		}
	}

	return key
}

func GetAllTranslation(lang string) map[string]string {
	if TranslMap, exists := translations[lang]; exists {
		return TranslMap
	}
	return translations["en"]
}
