package fileagereceiver

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/collector/component"

	"github.com/stretchr/testify/require"

	"go.opentelemetry.io/collector/component/componenttest"
	"go.opentelemetry.io/collector/otelcol/otelcoltest"

	"github.com/supersun/otel-fileage-receiver/internal/metadata"
)

func TestDefaultConfig(t *testing.T) {
	factory := NewFactory()
	cfg := factory.CreateDefaultConfig()
	require.NotNil(t, cfg, "failed to create default config")
	require.NoError(t, componenttest.CheckConfigStruct(cfg))
}

func TestLoadConfig(t *testing.T) {
	factories, err := otelcoltest.NopFactories()
	require.NoError(t, err)

	factory := NewFactory()
	factories.Receivers[metadata.Type] = factory

	cfg, err := otelcoltest.LoadConfigAndValidate(filepath.Join("testdata", "config.yaml"), factories)
	require.NoError(t, err)
	require.NotNil(t, cfg)

	assert.Len(t, cfg.Receivers, 1)

	r0 := cfg.Receivers[component.NewID(metadata.Type)].(*Config)

	assert.Equal(t, 5*time.Second, r0.CollectionInterval)
	assert.Equal(t, 1*time.Second, r0.InitialDelay)

	assert.True(t, r0.Metrics.FileAge.Enabled)
	assert.True(t, r0.ResourceAttributes.FileName.Enabled)
	assert.True(t, r0.ResourceAttributes.FilePath.Enabled)

	expectedTargets := testDataConfigYamlTargets()
	assert.Equal(t, expectedTargets, r0.Targets)
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      Config
		expectError string
	}{
		{
			name: "valid config",
			config: Config{
				Targets: []Target{
					{Directory: "/var/log", RegexPattern: ".*\\.log", AgeMinutes: 10},
					{Directory: "/tmp", RegexPattern: "fake.*\\.log", AgeMinutes: 5},
				},
			},
			expectError: "",
		},
		{
			name: "duplicate targets",
			config: Config{
				Targets: []Target{
					{Directory: "/var/log", RegexPattern: "*.log", AgeMinutes: 10},
					{Directory: "/var/log", RegexPattern: "*.log", AgeMinutes: 10},
				},
			},
			expectError: "duplicate target configuration",
		},
		{
			name: "negative age_minutes",
			config: Config{
				Targets: []Target{
					{Directory: "/tmp", RegexPattern: "foo.log", AgeMinutes: -1},
				},
			},
			expectError: "age_minutes for '/tmp' must be greater than 0",
		},
		{
			name: "empty directory",
			config: Config{
				Targets: []Target{
					{Directory: "", RegexPattern: "bar.log", AgeMinutes: 5},
				},
			},
			expectError: "directory for target must not be empty",
		},
		{
			name: "empty regex_pattern",
			config: Config{
				Targets: []Target{
					{Directory: "/tmp", RegexPattern: "", AgeMinutes: 5},
				},
			},
			expectError: "regex_pattern for target must not be empty",
		},
		{
			name: "short regex_pattern",
			config: Config{
				Targets: []Target{
					{Directory: "/tmp", RegexPattern: ".*", AgeMinutes: 5},
				},
			},
			expectError: "regex_pattern for target '/tmp' must be at least 3 characters long",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				err := tt.config.Validate()
				if tt.expectError == "" {
					assert.NoError(t, err)
				} else {
					assert.ErrorContains(t, err, tt.expectError)
				}
			},
		)
	}
}

func testDataConfigYamlTargets() []Target {
	targets := []Target{
		{
			Directory:    "/tmp/",
			RegexPattern: "fake.log",
			AgeMinutes:   1,
		},
		{
			Directory:    "/tmp/",
			RegexPattern: "fake2.log",
			AgeMinutes:   1,
			Tags:         map[string]string{"tag20": "value20", "tag21": "value21"},
		},
		{
			Directory:    "/tmp/",
			RegexPattern: "fake3.log",
			AgeMinutes:   1,
			Tags:         map[string]string{"tag30": "value30", "tag31": "value31", "tag32": "value32"},
		},
	}
	return targets
}
