package metrics

import (
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestMetricsRegistration(t *testing.T) {
	ResetAll()
	reg := prometheus.NewRegistry()
	RegisterAll(reg)

	InterfaceRxBytes.WithLabelValues("ether1")
	InterfaceTxBytes.WithLabelValues("ether1")

	gatherers := prometheus.Gatherers{reg}
	metricFamilies, err := gatherers.Gather()
	if err != nil {
		t.Fatalf("Gather error: %v", err)
	}

	expectedMetrics := []string{
		"mikrotik_interface_receive_bytes_total",
		"mikrotik_interface_transmit_bytes_total",
		"mikrotik_cpu_usage_percent",
		"mikrotik_memory_usage_bytes",
		"mikrotik_uptime_seconds",
	}

	found := make(map[string]bool)
	for _, mf := range metricFamilies {
		found[mf.GetName()] = true
	}

	for _, name := range expectedMetrics {
		if !found[name] {
			t.Errorf("Metric %s not registered", name)
		}
	}
}

func TestInterfaceMetricsLabels(t *testing.T) {
	ResetAll()
	reg := prometheus.NewRegistry()
	RegisterAll(reg)

	InterfaceRxBytes.WithLabelValues("ether1").Add(100)
	InterfaceTxBytes.WithLabelValues("ether1").Add(200)

	err := testutil.CollectAndCompare(reg, strings.NewReader(`
# HELP mikrotik_interface_receive_bytes_total Total bytes received on interface
# TYPE mikrotik_interface_receive_bytes_total counter
mikrotik_interface_receive_bytes_total{name="ether1"} 100
# HELP mikrotik_interface_transmit_bytes_total Total bytes transmitted on interface
# TYPE mikrotik_interface_transmit_bytes_total counter
mikrotik_interface_transmit_bytes_total{name="ether1"} 200
`),
		"mikrotik_interface_receive_bytes_total",
		"mikrotik_interface_transmit_bytes_total",
	)
	if err != nil {
		t.Errorf("Metric mismatch: %v", err)
	}
}

func TestSystemMetrics(t *testing.T) {
	ResetAll()
	reg := prometheus.NewRegistry()
	RegisterAll(reg)

	CpuUsage.Set(45.5)
	MemoryUsage.Set(536870912)
	Uptime.Set(86400)

	err := testutil.CollectAndCompare(reg, strings.NewReader(`
# HELP mikrotik_cpu_usage_percent Current CPU usage percent
# TYPE mikrotik_cpu_usage_percent gauge
mikrotik_cpu_usage_percent 45.5
# HELP mikrotik_memory_usage_bytes Current memory usage in bytes
# TYPE mikrotik_memory_usage_bytes gauge
mikrotik_memory_usage_bytes 5.36870912e+08
# HELP mikrotik_uptime_seconds Device uptime in seconds
# TYPE mikrotik_uptime_seconds gauge
mikrotik_uptime_seconds 86400
`),
		"mikrotik_cpu_usage_percent",
		"mikrotik_memory_usage_bytes",
		"mikrotik_uptime_seconds",
	)
	if err != nil {
		t.Errorf("Metric mismatch: %v", err)
	}
}