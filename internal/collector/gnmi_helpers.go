package collector

import (
	"fmt"
	"sort"
	"strings"

	"github.com/openconfig/gnmi/proto/gnmi"
)

func path(elems ...string) *gnmi.Path {
	p := &gnmi.Path{}
	for _, e := range elems {
		p.Elem = append(p.Elem, &gnmi.PathElem{Name: e})
	}
	return p
}

func gnmiPathToString(p *gnmi.Path) string {
	if p == nil {
		return ""
	}
	var parts []string
	for _, elem := range p.Elem {
		if elem.Name == "" {
			continue
		}
		if len(elem.Key) == 0 {
			parts = append(parts, elem.Name)
			continue
		}
		var keys []string
		for k, v := range elem.Key {
			keys = append(keys, fmt.Sprintf("%s=%s", k, v))
		}
		sort.Strings(keys)
		parts = append(parts, fmt.Sprintf("%s[%s]", elem.Name, strings.Join(keys, ",")))
	}
	return "/" + strings.Join(parts, "/")
}

func gnmiTypedValueToFloat(tv *gnmi.TypedValue) float64 {
	if tv == nil {
		return 0
	}
	switch v := tv.Value.(type) {
	case *gnmi.TypedValue_AsciiVal:
		return parseFloat(string(v.AsciiVal))
	case *gnmi.TypedValue_BytesVal:
		return parseFloat(string(v.BytesVal))
	case *gnmi.TypedValue_BoolVal:
		if v.BoolVal {
			return 1
		}
		return 0
	case *gnmi.TypedValue_IntVal:
		return float64(v.IntVal)
	case *gnmi.TypedValue_UintVal:
		return float64(v.UintVal)
	case *gnmi.TypedValue_DecimalVal:
		return float64(v.DecimalVal.Digits) / pow10(v.DecimalVal.Precision)
	case *gnmi.TypedValue_FloatVal:
		return float64(v.FloatVal)
	case *gnmi.TypedValue_DoubleVal:
		return v.DoubleVal
	case *gnmi.TypedValue_LeaflistVal:
		if len(v.LeaflistVal.Element) > 0 {
			return gnmiTypedValueToFloat(v.LeaflistVal.Element[0])
		}
	}
	return 0
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(strings.TrimSpace(s), "%f", &f)
	return f
}

func pow10(exp uint32) float64 {
	result := 1.0
	for i := uint32(0); i < exp; i++ {
		result *= 10
	}
	return result
}

func extractInterfaceName(pathStr string) string {
	parts := strings.Split(pathStr, "/")
	for _, p := range parts {
		if !strings.HasPrefix(p, "interface[") {
			continue
		}
		inner := strings.TrimPrefix(p, "interface[")
		inner = strings.TrimSuffix(inner, "]")
		for _, kv := range strings.Split(inner, ",") {
			kvp := strings.SplitN(kv, "=", 2)
			if kvp[0] == "name" && len(kvp) == 2 {
				return kvp[1]
			}
		}
	}
	return "unknown"
}

func parseNotification(notif *gnmi.Notification) map[string]float64 {
	result := make(map[string]float64)
	prefix := gnmiPathToString(notif.Prefix)
	for _, upd := range notif.Update {
		fullPath := prefix + gnmiPathToString(upd.Path)
		result[fullPath] = gnmiTypedValueToFloat(upd.Val)
	}
	return result
}

func subscribeRequest(paths []*gnmi.Path) *gnmi.SubscribeRequest {
	subs := make([]*gnmi.Subscription, len(paths))
	for i, p := range paths {
		subs[i] = &gnmi.Subscription{
			Path:         p,
			Mode:           gnmi.SubscriptionMode_SAMPLE,
			SampleInterval: 30_000_000_000,
		}
	}
	return &gnmi.SubscribeRequest{
		Request: &gnmi.SubscribeRequest_Subscribe{
			Subscribe: &gnmi.SubscriptionList{
				Mode:         gnmi.SubscriptionList_STREAM,
				Subscription: subs,
				UpdatesOnly:  true,
			},
		},
	}
}

func cpuPaths() []*gnmi.Path {
	return []*gnmi.Path{
		path("system", "resource", "cpu"),
	}
}

func memoryPaths() []*gnmi.Path {
	return []*gnmi.Path{
		path("system", "resource", "memory"),
	}
}

func uptimePaths() []*gnmi.Path {
	return []*gnmi.Path{
		path("system", "resource", "uptime"),
	}
}

func interfacePaths() []*gnmi.Path {
	return []*gnmi.Path{
		path("interfaces", "interface"),
	}
}

func allPaths() []*gnmi.Path {
	return append(
		append(
			append(interfacePaths(), cpuPaths()...),
			memoryPaths()...),
		uptimePaths()...)
}