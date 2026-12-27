package resource

import (
	"fmt"
	"strings"
)

// Prometheus 发现标签的约定: key 形如 prometheus.io/<name>/enabled|port|path,
// 其中 <name> 为自定义标识(如 node、appv1)。检索时使用 ".*" 作为通配匹配 <name>。
const (
	PROMETHEUS_TAG_PREFIX = "prometheus.io/"
	PROMETHEUS_SCRAPE     = "prometheus.io/.*/enabled"
	PROMETHEUS_PORT       = "prometheus.io/.*/port"
	PROMETHEUS_PATH       = "prometheus.io/.*/path"
)

func NewPrometheusScrapeTag() *TagSelector {
	return &TagSelector{
		Key:    PROMETHEUS_SCRAPE,
		Values: []string{"true"},
	}
}

// GetPrometheusTagValue 按后缀读取 prometheus.io/<name>/<suffix> 形式的标签值。
func (r *Resource) GetPrometheusTagValue(suffix string) string {
	if r == nil || r.Spec == nil {
		return ""
	}
	return matchPrometheusTag(r.Spec.Tags, suffix)
}

func matchPrometheusTag(tags []*Tag, suffix string) string {
	suffixPart := "/" + suffix
	for _, t := range tags {
		if t == nil || !strings.HasPrefix(t.Key, PROMETHEUS_TAG_PREFIX) || !strings.HasSuffix(t.Key, suffixPart) {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(t.Key, PROMETHEUS_TAG_PREFIX), suffixPart)
		if name != "" && name != "*" {
			return t.Value
		}
	}
	return ""
}

func (r *Resource) PrometheusEndpont() (string, error) {
	if r == nil || r.Status == nil || len(r.Status.PrivateAddress) == 0 {
		return "", fmt.Errorf("instance no private ip")
	}

	ip := r.Status.PrivateAddress[0]
	port := r.GetPrometheusTagValue("port")
	if port == "" {
		switch r.Spec.GetResourceType() {
		case TYPE_RDS:
			port = "6221"
		default:
			port = "9100"
		}
	}

	return fmt.Sprintf("%s:%s", ip, port), nil
}

func (r *Resource) PrometheusTarget() (*PrometheusTarget, error) {
	ep, err := r.PrometheusEndpont()
	if err != nil {
		return nil, err
	}

	t := &PrometheusTarget{
		Targets: []string{ep},
		Labels: map[string]string{
			"domain":      r.GetMeta().GetDomain(),
			"namespace":   r.GetMeta().GetNamespace(),
			"env":         r.GetMeta().GetEnv(),
			"account":     r.GetSpec().GetOwner(),
			"vendor":      r.GetSpec().GetVendor().String(),
			"region":      r.GetSpec().GetRegion(),
			"instance_id": r.GetMeta().GetId(),
		},
	}

	// 重写metric path
	path := r.GetPrometheusTagValue("path")
	if path != "" {
		t.Labels["__metrics_path__"] = path
	}

	return t, nil
}

// IsPrometheusScrapeEnabled 判断资源是否通过 prometheus.io/<name>/enabled=true 开启了采集。
func (r *Resource) IsPrometheusScrapeEnabled() bool {
	return strings.EqualFold(r.GetPrometheusTagValue("enabled"), "true")
}

type PrometheusTarget struct {
	Targets []string          `json:"targets"`
	Labels  map[string]string `json:"labels"`
}
