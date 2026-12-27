package resource

import "testing"

func discoveryResource(id string, tags ...*Tag) *Resource {
	r := NewDefaultResource(TYPE_HOST)
	r.Meta.Id = id
	r.Meta.Domain = "default"
	r.Meta.Namespace = "default"
	r.Meta.Env = "prod"
	r.Spec.Vendor = VENDOR_TENCENT
	r.Spec.Region = "ap-guangzhou"
	r.Spec.Owner = "acc-1"
	r.Status.PrivateAddress = []string{"10.0.0.5"}
	r.Spec.Tags = tags
	return r
}

func TestPrometheusDiscovery(t *testing.T) {
	enabled := discoveryResource("ins-1",
		&Tag{Key: "prometheus.io/node/enabled", Value: "true"},
		&Tag{Key: "prometheus.io/node/port", Value: "9101"},
		&Tag{Key: "prometheus.io/node/path", Value: "/metrics"},
	)
	if !enabled.IsPrometheusScrapeEnabled() {
		t.Fatal("expected scrape enabled")
	}
	target, err := enabled.PrometheusTarget()
	if err != nil {
		t.Fatalf("build target error: %s", err)
	}
	if len(target.Targets) != 1 || target.Targets[0] != "10.0.0.5:9101" {
		t.Fatalf("targets = %v, want [10.0.0.5:9101]", target.Targets)
	}
	if target.Labels["account"] != "acc-1" || target.Labels["vendor"] != "TENCENT" ||
		target.Labels["instance_id"] != "ins-1" || target.Labels["__metrics_path__"] != "/metrics" {
		t.Fatalf("unexpected labels: %+v", target.Labels)
	}

	// 未配置 port 时按资源类型使用默认端口: HOST=9100, RDS=6221
	host := discoveryResource("ins-2", &Tag{Key: "prometheus.io/node/enabled", Value: "true"})
	hostTarget, err := host.PrometheusTarget()
	if err != nil || hostTarget.Targets[0] != "10.0.0.5:9100" {
		t.Fatalf("host default target = %+v (err=%v)", hostTarget, err)
	}
	rds := discoveryResource("ins-3", &Tag{Key: "prometheus.io/appv1/enabled", Value: "true"})
	rds.Spec.ResourceType = TYPE_RDS
	rdsTarget, err := rds.PrometheusTarget()
	if err != nil || rdsTarget.Targets[0] != "10.0.0.5:6221" {
		t.Fatalf("rds default target = %+v (err=%v)", rdsTarget, err)
	}

	// 未开启或缺少私网地址的资源不输出
	disabled := discoveryResource("ins-4", &Tag{Key: "prometheus.io/node/enabled", Value: "false"})
	if disabled.IsPrometheusScrapeEnabled() {
		t.Fatal("disabled resource should not be enabled")
	}
	noIP := discoveryResource("ins-5", &Tag{Key: "prometheus.io/node/enabled", Value: "true"})
	noIP.Status.PrivateAddress = nil

	set := NewResourceSet()
	set.Add(enabled)
	set.Add(disabled)
	set.Add(noIP)
	targets := set.PrometheusFormat()
	if len(targets) != 1 || targets[0].Labels["instance_id"] != "ins-1" {
		t.Fatalf("targets = %+v, want only ins-1", targets)
	}

	// 通配匹配 "*" 不应命中
	wildcard := discoveryResource("ins-6", &Tag{Key: "prometheus.io/*/enabled", Value: "true"})
	if wildcard.IsPrometheusScrapeEnabled() {
		t.Fatal("wildcard key should not be treated as a concrete tag")
	}
}

func TestPrometheusScrapeSelector(t *testing.T) {
	sel := NewPrometheusScrapeTag()
	if sel.Key != "prometheus.io/.*/enabled" {
		t.Fatalf("selector key = %q", sel.Key)
	}
	if PROMETHEUS_SCRAPE != "prometheus.io/.*/enabled" {
		t.Fatalf("PROMETHEUS_SCRAPE = %q", PROMETHEUS_SCRAPE)
	}
	if len(sel.Values) != 1 || sel.Values[0] != "true" {
		t.Fatalf("selector values = %v", sel.Values)
	}
}
