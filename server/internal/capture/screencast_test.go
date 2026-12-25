package capture

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/rs/zerolog"

	"github.com/m1k1o/neko/server/pkg/types"
)

type fakeScreencastPipeline struct {
	samples   chan types.Sample
	destroyed bool
}

func (p *fakeScreencastPipeline) Sample() chan types.Sample { return p.samples }
func (p *fakeScreencastPipeline) AttachAppsink(string)      {}
func (p *fakeScreencastPipeline) Play()                     {}
func (p *fakeScreencastPipeline) Destroy() {
	p.destroyed = true
	close(p.samples)
}

func TestScreencastRecoversFromMissingFirstImage(t *testing.T) {
	var pipelines []*fakeScreencastPipeline

	// the metrics are not registered, because that can be done only once
	manager := &ScreencastManagerCtx{
		logger: zerolog.Nop(),
		pipelineFactory: func(string) (screencastPipeline, error) {
			pipeline := &fakeScreencastPipeline{samples: make(chan types.Sample, 1)}
			// only the first pipeline does not deliver any image
			if len(pipelines) > 0 {
				pipeline.samples <- types.Sample{Data: []byte("image")}
			}
			pipelines = append(pipelines, pipeline)
			return pipeline, nil
		},
		tickerStop:       make(chan struct{}),
		enabled:          true,
		imagesCounter:    prometheus.NewCounter(prometheus.CounterOpts{Name: "test_images_total"}),
		pipelinesCounter: prometheus.NewCounter(prometheus.CounterOpts{Name: "test_pipelines_total"}),
		pipelinesActive:  prometheus.NewGauge(prometheus.GaugeOpts{Name: "test_pipelines_active"}),
	}
	t.Cleanup(manager.shutdown)

	if _, err := manager.Image(); err == nil {
		t.Fatal("got an image from a pipeline that did not deliver any")
	}
	if manager.Started() {
		t.Fatal("screencast is started without an image")
	}
	if !pipelines[0].destroyed {
		t.Error("pipeline without an image was not destroyed")
	}

	image, err := manager.Image()
	if err != nil {
		t.Fatalf("could not get an image from the next pipeline: %v", err)
	}
	if string(image) != "image" {
		t.Errorf("image = %q, want %q", image, "image")
	}
	if !manager.Started() {
		t.Error("screencast is not started")
	}
}
