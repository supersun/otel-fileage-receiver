package fileagereceiver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	//"strings"
	"testing"
	"time"

	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/pmetric"

	"github.com/supersun/otel-fileage-receiver/internal/metadata"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/receiver"
	"go.opentelemetry.io/collector/scraper/scraperhelper"
	"go.uber.org/zap"
)

const (
	collectionInterval = 1 * time.Second
)

var (
	testLogger, _ = zap.NewDevelopment()

	testControllerCfg = scraperhelper.ControllerConfig{
		CollectionInterval: collectionInterval,
		InitialDelay:       1 * time.Second,
	}
	testSettings = receiver.Settings{
		TelemetrySettings: component.TelemetrySettings{
			Logger: testLogger,
		},
	}
)

func formatMetricsForPrometheus(metrics pmetric.Metrics) string {
	var sb strings.Builder
	sb.WriteString("# HELP file_age Age of files in seconds, only non-zero if file is older than configured age_minutes\n")
	sb.WriteString("# TYPE file_age gauge\n")

	rm := metrics.ResourceMetrics()
	for i := 0; i < rm.Len(); i++ {
		scopeMetrics := rm.At(i).ScopeMetrics()

		for j := 0; j < scopeMetrics.Len(); j++ {
			metrics := scopeMetrics.At(j).Metrics()
			for k := 0; k < metrics.Len(); k++ {
				m := metrics.At(k)
				fmt.Println("Emitted metric:", m.Name())

				if m.Name() != "file.age" {
					continue
				}
				dp := m.Sum().DataPoints()
				for l := 0; l < dp.Len(); l++ {
					d := dp.At(l)
					value := d.DoubleValue()
					attrs := d.Attributes()

					get := func(key string) string {
						val, _ := attrs.Get(key)
						switch val.Type() {
						case pcommon.ValueTypeInt:
							fmt.Println("Attribute:", key, "Value:", val.Int())
							return strconv.FormatInt(val.Int(), 10)
						case pcommon.ValueTypeStr:
							fmt.Println("Attribute:", key, "Value:", val.Str())
							return val.Str()
						default:
							fmt.Println("Attribute:", key, "Value:", val.Str())
							return ""
						}
					}

					sb.WriteString(
						fmt.Sprintf(
							`file_age{file.name="%s",file.dir="%s",file.regex_pattern="%s",file.age_minutes="%s"} %.0f`+"\n",
							get("file.name"), get("file.dir"), get("file.regex_pattern"), get("file.age_minutes"),
							value,
						),
					)
				}
			}
		}
	}
	return sb.String()
}

func normalizePromText(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
}

func TestFileAgeScraper_Integration(t *testing.T) {
	// Set up temporary directory
	tempDir := t.TempDir()

	// Create test files
	agedFile := filepath.Join(tempDir, "aged.log")
	notAgedFile := filepath.Join(tempDir, "recent.log")

	// Create an "aged" file (mod time: 10 mins ago)
	require.NoError(t, os.WriteFile(agedFile, []byte("old"), 0644))
	require.NoError(t, os.Chtimes(agedFile, time.Now().Add(-10*time.Minute), time.Now().Add(-10*time.Minute)))

	// Create a "recent" file with mod time: 1 min ago (1 minute old)
	require.NoError(t, os.WriteFile(notAgedFile, []byte("new"), 0644))
	require.NoError(t, os.Chtimes(notAgedFile, time.Now().Add(-1*time.Minute), time.Now().Add(-1*time.Minute)))

	// Create config
	cfg := &Config{
		Targets: []Target{
			{
				Directory:    tempDir,
				RegexPattern: "*.log",
				AgeMinutes:   5,
			},
			{
				Directory:    tempDir,
				RegexPattern: "*.log",
				AgeMinutes:   6,
			},
		},
		MetricsBuilderConfig: metadata.DefaultMetricsBuilderConfig(),

		ControllerConfig: scraperhelper.ControllerConfig{
			CollectionInterval: collectionInterval,
			InitialDelay:       10 * time.Second,
		},
	}

	testSettings = receiver.Settings{
		TelemetrySettings: component.TelemetrySettings{
			Logger: testLogger,
		},
	}

	scraper := newScraper(cfg, testSettings)

	// Scrape
	metrics, err := scraper.scrape(context.Background())
	require.NoError(t, err)

	output := formatMetricsForPrometheus(metrics)
	fmt.Println(output) // Optional: to see output when test runs

	// Replace with the actual tempDir used this test run
	expected := fmt.Sprintf(
		`# HELP file_age Age of files in seconds, only non-zero if file is older than configured age_minutes
# TYPE file_age gauge
file_age{file.name="aged.log",file.dir="%s",file.regex_pattern="*.log",file.age_minutes="5"} 600
file_age{file.name="recent.log",file.dir="%s",file.regex_pattern="*.log",file.age_minutes="5"} 0
file_age{file.name="aged.log",file.dir="%s",file.regex_pattern="*.log",file.age_minutes="6"} 600
file_age{file.name="recent.log",file.dir="%s",file.regex_pattern="*.log",file.age_minutes="6"} 0
`, tempDir, tempDir, tempDir, tempDir,
	)

	if output != expected {
		fmt.Println("---- ACTUAL ----")
		fmt.Println(output)
		fmt.Println("---- EXPECTED ----")
		fmt.Println(expected)
	}

	// Normalize whitespace
	require.Equal(t, normalizePromText(expected), normalizePromText(output))
}

func TestSuccessfulFileAgeScrape(t *testing.T) {
	tempDir := t.TempDir()
	cfg := &Config{
		ControllerConfig: testControllerCfg,
		Targets: []Target{
			{
				Directory: fmt.Sprintf(
					"%s/foo.txt", tempDir,
				),
			},
		}, // Using a single target for simplicity
	}

	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "foo.txt"), []byte("foo"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "bar.txt"), []byte("bar"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "foobar.txt"), []byte("foobar"), 0o600))

	// Create the scraper
	fileAgeScraper := newScraper(cfg, testSettings)

	// Simulate a scrape
	metrics, err := fileAgeScraper.scrape(context.Background())

	// Assertions
	assert.NoError(t, err)
	assert.NotNil(t, metrics)

	resourceMetrics := metrics.ResourceMetrics()
	assert.NotNil(t, resourceMetrics)
	assert.Equal(t, 0, resourceMetrics.Len())
}
