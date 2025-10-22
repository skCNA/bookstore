package opentelemtry

import (
	"context"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"

	"go.opentelemetry.io/otel/sdk/metric"
	"log"
	"time"
)

func InitOTelMetrics(ctx context.Context, endpoint, serviceName, authHeader string) func() {
	// 创建 OTLP exporter
	metricExporter, err := otlpmetricgrpc.New(
		ctx,
		otlpmetricgrpc.WithEndpoint(endpoint),
		otlpmetricgrpc.WithInsecure(), // 使用不安全的连接
		otlpmetricgrpc.WithHeaders(map[string]string{
			"Authorization": authHeader,
		}))
	if err != nil {
		log.Fatalf("Failed to create OTel metrics exporter: %v", err)
	}

	//_, err := stdoutmetric.New()
	//if err != nil {
	//	log.Fatalf("Failed to create OTel metrics exporter: %v", err)
	//}

	// 创建 MeterProvider
	mp := metric.NewMeterProvider(
		metric.WithReader(metric.NewPeriodicReader(metricExporter, metric.WithInterval(3*time.Second))),
		metric.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion("0.1.0"),
		)),
	)

	otel.SetMeterProvider(mp)
	log.Println("✅ OpenTelemetry Metrics initialized")
	return func() {
		_ = mp.Shutdown(ctx)
	}
}
