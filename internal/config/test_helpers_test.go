package config

import "gopkg.in/yaml.v3"

func yamlMarshal(values map[string]any) ([]byte, error) {
	return yaml.Marshal(values)
}
