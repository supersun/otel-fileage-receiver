package fileagereceiver

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.opentelemetry.io/collector/receiver"
	"go.opentelemetry.io/collector/scraper/scrapererror"
	"go.uber.org/multierr"
	"go.uber.org/zap"

	"github.com/supersun/otel-fileage-receiver/internal/metadata"
)

type fileAgeScraper struct {
	config *Config
	logger *zap.Logger
	mb     *metadata.MetricsBuilder
}

func (s *fileAgeScraper) scrape(_ context.Context) (pmetric.Metrics, error) {
	s.logger.Info(
		"about starting file aging receiver with Interval",
		zap.Float64("Interval", s.config.CollectionInterval.Seconds()),
	)

	var scrapeErrors []error

	now := pcommon.NewTimestampFromTime(time.Now())

	for _, cfg := range s.config.Targets {
		l := s.logger.With(
			zap.String("directory", cfg.Directory), zap.String("regexPattern", cfg.RegexPattern),
			zap.Int64("ageMinutes", cfg.AgeMinutes), zap.Any("tags", cfg.Tags),
		)
		l.Info("about checking for aged files")

		files, err := filepath.Glob(filepath.Join(cfg.Directory, cfg.RegexPattern))
		if err != nil {
			l.Error("error while checking for aged files", zap.Error(err))
			scrapeErrors = append(scrapeErrors, err)
			continue
		}

		for _, file := range files {
			fileinfo, err := os.Stat(file)
			if err != nil {
				l.Error("error while checking for aged files", zap.Error(err))
				scrapeErrors = append(scrapeErrors, err)
				continue
			}
			l.Info("about checking file age", zap.String("file", file), zap.Time("modTime", fileinfo.ModTime()))
			fileAgeSecs := float64(0)
			fileAge := time.Since(fileinfo.ModTime())
			if fileAge.Minutes() > float64(cfg.AgeMinutes) {
				l.Info("file is aged", zap.String("file", file), zap.Float64("ageMinutes", fileAge.Minutes()))
				fileAgeSecs = fileAge.Seconds()
			}

			s.mb.RecordFileAgeDataPoint(
				now, fileAgeSecs, fileinfo.Name(), cfg.Directory, cfg.RegexPattern, cfg.Tags, cfg.AgeMinutes,
			)

			rb := s.mb.NewResourceBuilder()
			rb.SetFileName(fileinfo.Name())
			rb.SetFilePath(file)
			s.mb.EmitForResource(metadata.WithResource(rb.Emit()))
		}
	}

	if len(scrapeErrors) > 0 {
		return s.mb.Emit(), scrapererror.NewPartialScrapeError(multierr.Combine(scrapeErrors...), len(scrapeErrors))
	}
	return s.mb.Emit(), nil
}

func newScraper(
	cfg *Config,
	settings receiver.Settings,
) *fileAgeScraper {
	return &fileAgeScraper{
		config: cfg,
		logger: settings.Logger,
		mb:     metadata.NewMetricsBuilder(cfg.MetricsBuilderConfig, settings),
	}
}
