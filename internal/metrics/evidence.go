package metrics

import (
	_ "embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

//go:embed evidence.yaml
var evidenceYAML []byte

type EvidenceItem struct {
	URL         string `yaml:"url"`
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
}

type evidenceConfig struct {
	Evidence map[string][]EvidenceItem `yaml:"evidence"`
}

var eConfig evidenceConfig

func init() {
	// The file is embedded at build time, so a parse error is a packaging
	// bug: fail loudly instead of running with no data.
	if err := yaml.Unmarshal(evidenceYAML, &eConfig); err != nil {
		panic(fmt.Sprintf("spectra: embedded evidence.yaml is invalid: %v", err))
	}
}

// GetEvidence returns a list of evidence items for a given algorithm.
func GetEvidence(algorithm string) []EvidenceItem {
	// Simple matching, could be extended to prefix matching like in compliance
	items, ok := eConfig.Evidence[algorithm]
	if !ok {
		return nil
	}
	return items
}
