package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	InterfaceRxBytes = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "mikrotik_interface_receive_bytes_total",
		Help: "Total bytes received on interface",
	}, []string{"name"})

	InterfaceTxBytes = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "mikrotik_interface_transmit_bytes_total",
		Help: "Total bytes transmitted on interface",
	}, []string{"name"})

	CpuUsage = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "mikrotik_cpu_usage_percent",
		Help: "Current CPU usage percent",
	})

	MemoryUsage = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "mikrotik_memory_usage_bytes",
		Help: "Current memory usage in bytes",
	})

	Uptime = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "mikrotik_uptime_seconds",
		Help: "Device uptime in seconds",
	})
)

func RegisterAll(reg *prometheus.Registry) {
	reg.MustRegister(InterfaceRxBytes, InterfaceTxBytes, CpuUsage, MemoryUsage, Uptime)
}

func ResetAll() {
	InterfaceRxBytes.Reset()
	InterfaceTxBytes.Reset()
	CpuUsage.Set(0)
	MemoryUsage.Set(0)
	Uptime.Set(0)
}