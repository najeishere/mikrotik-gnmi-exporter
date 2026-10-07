package collector

import (
	"strings"
	"testing"

	"github.com/openconfig/gnmi/proto/gnmi"
)

func TestExtractInterfaceName(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"/interfaces/interface[name=ether1]/rx-byte", "ether1"},
		{"/interfaces/interface[name=bridge1]/tx-byte", "bridge1"},
		{"/interfaces/interface[name=wlan1]/rx-byte", "wlan1"},
		{"/system/resource/cpu", "unknown"},
	}

	for _, tc := range tests {
		result := extractInterfaceName(tc.path)
		if result != tc.expected {
			t.Errorf("extractInterfaceName(%q) = %q, want %q", tc.path, result, tc.expected)
		}
	}
}

func TestGnmiPathToString(t *testing.T) {
	p := &gnmi.Path{
		Elem: []*gnmi.PathElem{
			{Name: "interfaces"},
			{Name: "interface", Key: map[string]string{"name": "ether1"}},
			{Name: "rx-byte"},
		},
	}
	result := gnmiPathToString(p)
	expected := "/interfaces/interface[name=ether1]/rx-byte"
	if result != expected {
		t.Errorf("gnmiPathToString() = %q, want %q", result, expected)
	}
}

func TestGnmiTypedValueToFloat(t *testing.T) {
	tests := []struct {
		tv       *gnmi.TypedValue
		expected float64
	}{
		{&gnmi.TypedValue{Value: &gnmi.TypedValue_IntVal{IntVal: 42}}, 42},
		{&gnmi.TypedValue{Value: &gnmi.TypedValue_UintVal{UintVal: 100}}, 100},
		{&gnmi.TypedValue{Value: &gnmi.TypedValue_DoubleVal{DoubleVal: 3.14}}, 3.14},
		{&gnmi.TypedValue{Value: &gnmi.TypedValue_FloatVal{FloatVal: 2.5}}, 2.5},
		{&gnmi.TypedValue{Value: &gnmi.TypedValue_BoolVal{BoolVal: true}}, 1},
		{&gnmi.TypedValue{Value: &gnmi.TypedValue_BoolVal{BoolVal: false}}, 0},
		{&gnmi.TypedValue{Value: &gnmi.TypedValue_AsciiVal{AsciiVal: "123.45"}}, 123.45},
	}

	for _, tc := range tests {
		result := gnmiTypedValueToFloat(tc.tv)
		if result != tc.expected {
			t.Errorf("gnmiTypedValueToFloat(%v) = %v, want %v", tc.tv, result, tc.expected)
		}
	}
}

func TestParseNotification(t *testing.T) {
	notif := &gnmi.Notification{
		Prefix: &gnmi.Path{Elem: []*gnmi.PathElem{{Name: "interfaces"}}},
		Update: []*gnmi.Update{
			{
				Path: &gnmi.Path{Elem: []*gnmi.PathElem{{Name: "interface", Key: map[string]string{"name": "ether1"}}, {Name: "rx-byte"}}},
				Val:  &gnmi.TypedValue{Value: &gnmi.TypedValue_UintVal{UintVal: 1024}},
			},
		},
	}
	result := parseNotification(notif)
	expectedPath := "/interfaces/interface[name=ether1]/rx-byte"
	if val, ok := result[expectedPath]; !ok || val != 1024 {
		t.Errorf("parseNotification() = %v, want map with %q=1024", result, expectedPath)
	}
}

func TestAllPaths(t *testing.T) {
	paths := allPaths()
	if len(paths) == 0 {
		t.Error("allPaths() returned empty slice")
	}
	foundInterface := false
	foundCPU := false
	foundMemory := false
	foundUptime := false
	for _, p := range paths {
		str := gnmiPathToString(p)
		if strings.Contains(str, "interface") {
			foundInterface = true
		}
		if strings.Contains(str, "cpu") {
			foundCPU = true
		}
		if strings.Contains(str, "memory") {
			foundMemory = true
		}
		if strings.Contains(str, "uptime") {
			foundUptime = true
		}
	}
	if !foundInterface {
		t.Error("allPaths() missing interface path")
	}
	if !foundCPU {
		t.Error("allPaths() missing cpu path")
	}
	if !foundMemory {
		t.Error("allPaths() missing memory path")
	}
	if !foundUptime {
		t.Error("allPaths() missing uptime path")
	}
}