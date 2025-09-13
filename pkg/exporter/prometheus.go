package exporter

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"monitor/pkg/storage"
)

type PrometheusExporter struct {
	store storage.Store
}

func NewPrometheusExporter(store storage.Store) *PrometheusExporter {
	return &PrometheusExporter{store: store}
}

func (p *PrometheusExporter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	results, err := p.store.GetLatestResults(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	
	// Write metrics in Prometheus format
	fmt.Fprintln(w, "# HELP monitor_service_state Current state of the service (0=OK, 1=WARNING, 2=CRITICAL, 3=UNKNOWN)")
	fmt.Fprintln(w, "# TYPE monitor_service_state gauge")
	
	fmt.Fprintln(w, "# HELP monitor_service_duration_ms Last check duration in milliseconds")
	fmt.Fprintln(w, "# TYPE monitor_service_duration_ms gauge")
	
	fmt.Fprintln(w, "# HELP monitor_service_last_check_timestamp Timestamp of last check")
	fmt.Fprintln(w, "# TYPE monitor_service_last_check_timestamp gauge")
	
	for _, result := range results {
		serviceName := sanitizeMetricName(result.Service)
		
		// Service state
		fmt.Fprintf(w, "monitor_service_state{service=\"%s\"} %d\n", serviceName, result.State)
		
		// Duration
		fmt.Fprintf(w, "monitor_service_duration_ms{service=\"%s\"} %d\n", serviceName, result.DurationMS)
		
		// Last check timestamp
		fmt.Fprintf(w, "monitor_service_last_check_timestamp{service=\"%s\"} %d\n", serviceName, result.TS.Unix())
		
		// Parse and export performance data if available
		if metrics := parsePerformanceData(result.Output); len(metrics) > 0 {
			for metric, value := range metrics {
				metricName := sanitizeMetricName(metric)
				fmt.Fprintf(w, "monitor_service_%s{service=\"%s\"} %s\n", metricName, serviceName, value)
			}
		}
	}
}

func sanitizeMetricName(name string) string {
	// Replace non-alphanumeric characters with underscores
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, ".", "_")
	return strings.ToLower(name)
}

func parsePerformanceData(output string) map[string]string {
	metrics := make(map[string]string)
	
	// Split on pipe to get performance data section
	parts := strings.Split(output, "|")
	if len(parts) < 2 {
		return metrics
	}
	
	// Parse performance data (format: metric=value[unit])
	perfData := strings.TrimSpace(parts[1])
	for _, metric := range strings.Fields(perfData) {
		if kv := strings.Split(metric, "="); len(kv) == 2 {
			key := kv[0]
			value := kv[1]
			
			// Remove unit suffixes (%, ms, GB, etc)
			value = strings.TrimSuffix(value, "%")
			value = strings.TrimSuffix(value, "ms")
			value = strings.TrimSuffix(value, "GB")
			value = strings.TrimSuffix(value, "MB")
			
			metrics[key] = value
		}
	}
	
	return metrics
}

// StartMetricsServer starts a Prometheus metrics endpoint
func StartMetricsServer(addr string, store storage.Store) error {
	exporter := NewPrometheusExporter(store)
	http.Handle("/metrics", exporter)
	return http.ListenAndServe(addr, nil)
}
