package domain

import (
	"fmt"
	"strings"
)

type TracerPanel struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Elements  []string          `json:"elements"`
	Version   int               `json:"version"`
	Sources   []SourceSignature `json:"sources"`
	CreatedAt string            `json:"created_at"`
}

type SourceSignature struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Medium      string             `json:"medium"`
	Values      map[string]float64 `json:"values"`
	Uncertainty map[string]float64 `json:"uncertainty"`
}

func ValidatePanel(panel TracerPanel) error {
	if strings.TrimSpace(panel.ID) == "" || strings.TrimSpace(panel.Name) == "" {
		return fmt.Errorf("panel identity is required")
	}
	if len(panel.Elements) < 2 {
		return fmt.Errorf("at least two tracers are required")
	}
	seen := map[string]bool{}
	for _, element := range panel.Elements {
		name := strings.TrimSpace(element)
		if len(name) < 2 || seen[name] {
			return fmt.Errorf("tracer names must be distinct")
		}
		seen[name] = true
	}
	return nil
}

func ValidateSource(source SourceSignature, elements []string) error {
	if strings.TrimSpace(source.ID) == "" || strings.TrimSpace(source.Name) == "" || strings.TrimSpace(source.Medium) == "" {
		return fmt.Errorf("source identity and medium are required")
	}
	for _, element := range elements {
		value, ok := source.Values[element]
		if !ok || value != value {
			return fmt.Errorf("source %s misses tracer %s", source.ID, element)
		}
		if source.Uncertainty[element] < 0 {
			return fmt.Errorf("source uncertainty cannot be negative")
		}
	}
	return nil
}

func ClonePanel(panel TracerPanel) TracerPanel {
	copyPanel := panel
	copyPanel.Elements = append([]string(nil), panel.Elements...)
	copyPanel.Sources = make([]SourceSignature, len(panel.Sources))
	for index, source := range panel.Sources {
		copyPanel.Sources[index] = CloneSource(source)
	}
	return copyPanel
}

func CloneSource(source SourceSignature) SourceSignature {
	copySource := source
	copySource.Values = map[string]float64{}
	copySource.Uncertainty = map[string]float64{}
	for key, value := range source.Values {
		copySource.Values[key] = value
	}
	for key, value := range source.Uncertainty {
		copySource.Uncertainty[key] = value
	}
	return copySource
}

func (panel *TracerPanel) AddSource(source SourceSignature) error {
	if err := ValidateSource(source, panel.Elements); err != nil {
		return err
	}
	for _, existing := range panel.Sources {
		if existing.ID == source.ID {
			return fmt.Errorf("source %s already exists", source.ID)
		}
	}
	panel.Sources = append(panel.Sources, CloneSource(source))
	panel.Version++
	return nil
}

func (panel TracerPanel) SourceIndex() map[string]SourceSignature {
	result := make(map[string]SourceSignature, len(panel.Sources))
	for _, source := range panel.Sources {
		result[source.ID] = CloneSource(source)
	}
	return result
}
