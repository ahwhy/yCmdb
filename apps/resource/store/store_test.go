package store

import (
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func newDryRunDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       "user:pass@tcp(127.0.0.1:3306)/cmdb?charset=utf8mb4&parseTime=True&loc=Local",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{
		DryRun:                 true,
		DisableAutomaticPing:   true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatalf("open dry-run db error: %s", err)
	}
	return db
}

func sampleResource() *resource.Resource {
	res := resource.NewDefaultResource(resource.TYPE_HOST)
	res.Meta.Id = "i-123"
	res.Meta.Domain = "default"
	res.Meta.Namespace = "default"
	res.Meta.Env = "prod"
	res.Meta.SyncAt = 123
	res.Meta.CredentialId = "sec-1"
	res.Meta.CreateAt = 100
	res.Meta.UsageMode = resource.USAGE_MODE_SHARED
	res.Meta.Extra = map[string]string{"foo": "bar"}

	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Region = "cn-hangzhou"
	res.Spec.Zone = "a"
	res.Spec.Owner = "acc-1"
	res.Spec.Name = "web-1"
	res.Spec.Description = "demo"
	res.Spec.Cpu = 4
	res.Spec.Memory = 8192
	res.Spec.Extra = map[string]string{"k": "v"}
	res.Spec.Tags = []*resource.Tag{
		{Purpose: resource.TAG_PURPOSE_THIRDPARTY, Key: "env", Value: "prod", Weight: 1},
		{Purpose: resource.TAG_PURPOSE_GROUP, Key: "app", Value: "web", Weight: 2},
	}

	res.Cost.PayMode = resource.PAY_MODE_PRE_PAY
	res.Cost.PayModeDetail = "PrePaid"
	res.Cost.SalePrice = 100.5

	res.Status.Phase = "Running"
	res.Status.Describe = "running well"
	res.Status.PublicAddress = []string{"1.2.3.4"}
	res.Status.PrivateAddress = []string{"10.0.0.1", "10.0.0.2"}
	return res
}

func TestRecordsRoundTrip(t *testing.T) {
	res := sampleResource()
	meta, spec, cost, status, tags, err := ToRecords(res)
	if err != nil {
		t.Fatalf("ToRecords error: %s", err)
	}
	if meta.Extra != `{"foo":"bar"}` {
		t.Fatalf("meta extra = %s", meta.Extra)
	}
	if status.PrivateIp != "10.0.0.1,10.0.0.2" {
		t.Fatalf("status private_ip = %s", status.PrivateIp)
	}
	if len(tags) != 2 {
		t.Fatalf("tags count = %d", len(tags))
	}

	meta.UpdateAt = 456
	meta.CreateBy = "alice"
	meta.UpdateBy = "bob"
	got := FromRecords(meta, spec, cost, status, tags)
	if got.Meta.Id != "i-123" || got.Meta.SharedPolicy != nil {
		t.Fatalf("meta not restored: %+v", got.Meta)
	}
	if got.Meta.UpdateAt != 456 || got.Meta.CreateBy != "alice" || got.Meta.UpdateBy != "bob" {
		t.Fatalf("audit fields not restored: %+v", got.Meta)
	}
	if got.Meta.Extra["foo"] != "bar" {
		t.Fatalf("meta extra not restored: %+v", got.Meta.Extra)
	}
	if got.Spec.Vendor != resource.VENDOR_ALIYUN || got.Spec.ResourceType != resource.TYPE_HOST {
		t.Fatalf("spec enums not restored: %+v", got.Spec)
	}
	if got.Spec.Cpu != 4 || got.Spec.Memory != 8192 || got.Spec.Extra["k"] != "v" {
		t.Fatalf("spec fields not restored: %+v", got.Spec)
	}
	if got.Cost.PayMode != resource.PAY_MODE_PRE_PAY || got.Cost.SalePrice != 100.5 {
		t.Fatalf("cost not restored: %+v", got.Cost)
	}
	if got.Status.Phase != "Running" || len(got.Status.PrivateAddress) != 2 || got.Status.Describe != "running well" {
		t.Fatalf("status not restored: %+v", got.Status)
	}
	if len(got.Spec.Tags) != 2 || got.Spec.Tags[0].Key != "env" {
		t.Fatalf("tags not restored: %+v", got.Spec.Tags)
	}
}

func TestApplyFiltersSQL(t *testing.T) {
	db := newDryRunDB(t)

	req := resource.NewSearchRequest()
	req.Domain = "default"
	req.Env = "prod"
	usage := resource.USAGE_MODE_SHARED
	req.UsageMode = &usage
	vendor := resource.VENDOR_ALIYUN
	req.Vendor = &vendor
	rt := resource.TYPE_HOST
	req.Type = &rt
	req.Owner = "acc-1"
	req.Status = "Running"
	req.Keywords = "web"
	selector := &resource.TagSelector{Key: "env", Opertor: "LIKE", Values: []string{"prod", "test"}}
	req.Tags = []*resource.TagSelector{selector}

	type idRow struct {
		Id string `gorm:"column:id"`
	}
	var rows []idRow
	sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return ApplyFilters(tx, req).Select("m.id AS id").Order("m.create_at DESC").Limit(10).Find(&rows)
	})

	for _, want := range []string{
		"LEFT JOIN resource_spec spsc ON spsc.resource_id = m.id",
		"LEFT JOIN resource_status st ON st.resource_id = m.id",
		"m.domain =",
		"m.usage_mode =",
		"spsc.vendor =",
		"spsc.resource_type =",
		"spsc.owner =",
		"st.phase =",
		"EXISTS (SELECT 1 FROM resource_tag t WHERE t.resource_id = m.id",
		"t.t_key LIKE",
		"t.t_value LIKE",
		"st.private_ip LIKE",
	} {
		if !strings.Contains(sql, want) {
			t.Fatalf("sql missing %q:\n%s", want, sql)
		}
	}
	for _, bad := range []string{"spec.vendor", "status.phase", "r.name", "JOIN resource_tag tag"} {
		if strings.Contains(sql, bad) {
			t.Fatalf("sql still contains wrong alias %q:\n%s", bad, sql)
		}
	}
}
