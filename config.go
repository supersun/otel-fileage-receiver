package fileagereceiver

import (
	"fmt"

	"github.com/supersun/otel-fileage-receiver/internal/metadata"

	"go.opentelemetry.io/collector/scraper/scraperhelper"
)

type Target struct {
	Directory    string            `mapstructure:"directory"`
	RegexPattern string            `mapstructure:"regex_pattern"`
	Tags         map[string]string `mapstructure:"tags,omitempty"` // optional tags for the target
	AgeMinutes   int64             `mapstructure:"age_minutes"`
}

// hash generate a hash for the target configuration to avoid duplicate targets
func (t Target) hash() string {
	return fmt.Sprintf("%s-%s-%s-%d", t.Directory, t.RegexPattern, t.Tags, t.AgeMinutes)
}

func (t Target) string() string {
	return fmt.Sprintf(
		"Target{Directory: %s, RegexPattern: %s, Tags: %s, AgeMinutes: %d}", t.Directory, t.RegexPattern, t.Tags,
		t.AgeMinutes,
	)
}

type Config struct {
	scraperhelper.ControllerConfig `mapstructure:",squash"`
	metadata.MetricsBuilderConfig  `mapstructure:",squash"`

	Targets []Target `mapstructure:"targets"`
}

func (c *Config) Validate() error {
	// ensure targets are not duplicated
	targetsMap := make(map[string]struct{})
	for _, target := range c.Targets {
		hash := target.hash()
		if _, exists := targetsMap[hash]; exists {
			return fmt.Errorf("duplicate target configuration found: [%s]", target.string())
		}
		targetsMap[hash] = struct{}{}

		if target.AgeMinutes < 0 {
			return fmt.Errorf("age_minutes for '%s' must be greater than 0", target.Directory)
		}
		if target.Directory == "" {
			return fmt.Errorf("directory for target must not be empty")
		}

		if target.RegexPattern == "" {
			return fmt.Errorf("regex_pattern for target must not be empty")
		}
		if len(target.RegexPattern) < 3 {
			return fmt.Errorf("regex_pattern for target '%s' must be at least 3 characters long", target.Directory)
		}
	}
	return nil
}
