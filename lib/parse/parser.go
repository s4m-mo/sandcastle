package parse

import (
	"castle/lib/logging"
	"os"

	"github.com/goccy/go-yaml"
)

type Schema struct {
	Tasks  map[string][]string `yaml:"tasks"`
	Config map[string]string   `yaml:"config"`
}

func ParseConfigFile(filename string) Schema {
	yml, err := os.ReadFile(filename)
	if err != nil {
		logging.Fatal(err.Error())
	}

	var s Schema

	if err := yaml.Unmarshal([]byte(yml), &s); err != nil {
		panic(err)
	}

	return s
}
