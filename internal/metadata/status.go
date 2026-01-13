package metadata

import (
	"go.opentelemetry.io/collector/component"
)

var Type = component.MustNewType("fileage")

const (
	MetricsStability = component.StabilityLevelDevelopment
)
