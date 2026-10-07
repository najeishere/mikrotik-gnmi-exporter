package collector

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/openconfig/gnmi/proto/gnmi"
	"github.com/mikrotik-gnmi-exporter/internal/client"
	"github.com/mikrotik-gnmi-exporter/pkg/metrics"
)

type Collector struct {
	gnmi     *client.GNMIClient
	interval time.Duration
}

func New(c *client.GNMIClient, interval time.Duration) *Collector {
	return &Collector{gnmi: c, interval: interval}
}

func (c *Collector) Run(ctx context.Context) error {
	if err := c.collectOnce(ctx); err != nil {
		log.Printf("Initial collect error: %v", err)
	}

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := c.collectOnce(ctx); err != nil {
				log.Printf("Collect error: %v", err)
			}
		}
	}
}

func (c *Collector) collectOnce(ctx context.Context) error {
	subReq := subscribeRequest(allPaths())

	stream, err := c.gnmi.Subscribe(subReq)
	if err != nil {
		return err
	}

	for {
		resp, err := stream.Recv()
		if err != nil {
			return err
		}
		c.parseUpdate(resp)
	}
}

func (c *Collector) parseUpdate(resp *gnmi.SubscribeResponse) {
	switch upd := resp.Response.(type) {
	case *gnmi.SubscribeResponse_Update:
		values := parseNotification(upd.Update)
		for pathStr, val := range values {
			c.exportMetric(pathStr, val)
		}
	case *gnmi.SubscribeResponse_SyncResponse:
		log.Println("Sync response received")
	}
}

func (c *Collector) exportMetric(pathStr string, val float64) {
	switch {
	case strings.Contains(pathStr, "interface") && strings.Contains(pathStr, "rx-byte"):
		ifName := extractInterfaceName(pathStr)
		metrics.InterfaceRxBytes.WithLabelValues(ifName).Add(val)
	case strings.Contains(pathStr, "interface") && strings.Contains(pathStr, "tx-byte"):
		ifName := extractInterfaceName(pathStr)
		metrics.InterfaceTxBytes.WithLabelValues(ifName).Add(val)
	case strings.Contains(pathStr, "cpu"):
		metrics.CpuUsage.Set(val)
	case strings.Contains(pathStr, "memory"):
		metrics.MemoryUsage.Set(val)
	case strings.Contains(pathStr, "uptime"):
		metrics.Uptime.Set(val)
	}
}