package fileagereceiver

import (
	"context"
	"fmt"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/receiver"
	"go.opentelemetry.io/collector/scraper"
	"go.opentelemetry.io/collector/scraper/scraperhelper"

	"github.com/supersun/otel-fileage-receiver/internal/metadata"
)

var errConfigNotFileAgeReceiver = fmt.Errorf("config is not valid for the '%s' receiver", metadata.Type)

func NewFactory() receiver.Factory {
	return receiver.NewFactory(
		metadata.Type,
		createDefaultConfig,
		receiver.WithMetrics(createMetricsReceiver, metadata.MetricsStability),
	)
}

func createDefaultConfig() component.Config {
	return &Config{
		ControllerConfig: scraperhelper.NewDefaultControllerConfig(),
		Targets:          []Target{},
	}
}

func createMetricsReceiver(
	_ context.Context,
	settings receiver.Settings,
	cfg component.Config,
	nextConsumer consumer.Metrics,
) (receiver.Metrics, error) {
	receiverCfg, ok := cfg.(*Config)
	if !ok {
		return nil, errConfigNotFileAgeReceiver
	}
	settings.Logger.Info("about initializing new file age receiver")

	var opts []scraperhelper.ControllerOption

	fileAgeScraper := newScraper(receiverCfg, settings)

	scp, err := scraper.NewMetrics(fileAgeScraper.scrape)
	if err != nil {
		return nil, err
	}

	opts = append(opts, scraperhelper.AddScraper(metadata.Type, scp))

	settings.Logger.Info("about creating file age receiver - scraperhelper.NewMetricsController")

	return scraperhelper.NewMetricsController(&receiverCfg.ControllerConfig, settings, nextConsumer, opts...)
}
