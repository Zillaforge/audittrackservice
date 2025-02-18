package translation

import (
	"encoding/json"
	"fmt"
	"os"

	"pegasus-cloud.com/aes/toolkits/mviper"
)

var _translationMap map[string]map[string]string

func Init() {
	translations, ok := mviper.Get("AuditTrackService.translation_list").([]interface{})
	if ok {
		_translationMap = make(map[string]map[string]string)
		for _, translation := range translations {
			if translationMap, ok := translation.(map[string]interface{}); ok {
				name, ok := translationMap["name"].(string)
				if !ok {
					continue
				}
				path, ok := translationMap["path"].(string)
				if !ok {
					continue
				}
				content, readFileErr := os.ReadFile(path)
				if readFileErr != nil {
					fmt.Println(readFileErr.Error())
					os.Exit(1)
				}
				items := []item{}
				if unmarshalErr := json.Unmarshal(content, &items); unmarshalErr != nil {
					fmt.Println(unmarshalErr.Error())
					os.Exit(1)
				}
				if len(items) != 0 {
					_translationMap[name] = make(map[string]string)
				}
				for _, item := range items {
					_translationMap[name][item.Key] = item.Value
				}
			}
		}
	}
}

func Convert(language, key string) (value string) {
	if value, ok := _translationMap[language][key]; ok {
		return value
	}
	return key
}
