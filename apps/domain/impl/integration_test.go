package impl

import (
	"context"
	"os"
	"testing"

	"github.com/ahwhy/yCmdb/apps/domain"
	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/resource/store"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
func openDomainITDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("CMDB_IT_DSN")
	if dsn == "" {
		t.Skip("CMDB_IT_DSN not set, skip integration test")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open mysql error: %s", err)
	}
	return db
}

func cleanupDomainIT(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", id).Delete(&DomainDescribe{}).Error; err != nil {
			return err
		}
		return store.DeleteResources(tx, []string{id})
	})
	if err != nil {
		t.Fatalf("cleanup domain %s error: %s", id, err)
	}
}

func TestITDomainLifecycle(t *testing.T) {
	db := openDomainITDB(t)
	svc := &service{db: db}
	ctx := context.Background()
	id := "it-domain-1"
	cleanupDomainIT(t, db, id)
	defer cleanupDomainIT(t, db, id)

	d := domain.NewDefaultDomain()
	res := d.Resource
	res.Meta.Id = id
	res.Meta.CreateAt = 400
	res.Spec.Vendor = resource.VENDOR_ALIYUN
	res.Spec.Name = "it.example.com"
	res.Spec.Tags = resource.TagsFromMap(map[string]string{"env": "it"})
	res.Status.Phase = "ACTIVE"
	d.Describe.Grade = "normal"
	d.Describe.Id = "dom-it-1"
	d.Describe.Name = "it.example.com"
	d.Describe.Owner = "it@example.com"
	d.Describe.Ttl = 600
	d.Describe.MinTtl = 60
	d.Records = &domain.RecordSet{
		Total: 2,
		Items: []*domain.Record{
			{Id: "r-1", Name: "www", Type: "A", Value: "1.2.3.4", Ttl: 600, Enabled: true},
			{Id: "r-2", Name: "api", Type: "CNAME", Value: "api.example.com", Ttl: 120, Enabled: false},
		},
	}

	if _, err := svc.SaveDomain(ctx, d); err != nil {
		t.Fatalf("save domain error: %s", err)
	}

	got, err := svc.DescribeDomain(ctx, &domain.DescribeDomainRequest{Id: id})
	if err != nil {
		t.Fatalf("describe domain error: %s", err)
	}
	if got.Resource.Meta.Id != id || got.Resource.Spec.ResourceType != resource.TYPE_DOMAIN {
		t.Fatalf("domain resource not persisted: %+v", got.Resource)
	}
	if got.Resource.Meta.CreateBy == "" || got.Resource.Meta.UpdateAt == 0 {
		t.Fatalf("domain audit fields not persisted: %+v", got.Resource.Meta)
	}
	if got.Describe.Name != "it.example.com" || got.Describe.Owner != "it@example.com" || got.Describe.Ttl != 600 {
		t.Fatalf("domain describe not persisted: %+v", got.Describe)
	}
	if got.Records == nil || got.Records.Total != 2 || len(got.Records.Items) != 2 || got.Records.Items[1].Type != "CNAME" || got.Records.Items[1].Enabled {
		t.Fatalf("domain records not persisted: %+v", got.Records)
	}

	vendor := resource.VENDOR_ALIYUN
	set, err := svc.QueryDomain(ctx, &domain.QueryDomainRequest{Keywords: "it.example.com", Vendor: &vendor})
	if err != nil || set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query domain by keywords+vendor expect 1, got total=%d err=%v", set.Total, err)
	}
	otherVendor := resource.VENDOR_TENCENT
	set, err = svc.QueryDomain(ctx, &domain.QueryDomainRequest{Keywords: "it.example.com", Vendor: &otherVendor})
	if err != nil || set.Total != 0 {
		t.Fatalf("query domain by TENCENT expect 0, got total=%d err=%v", set.Total, err)
	}

	// 更新解析记录
	d.Records = &domain.RecordSet{Total: 1, Items: []*domain.Record{{Id: "r-1", Name: "www", Type: "A", Value: "5.6.7.8", Ttl: 60, Enabled: true}}}
	d.Describe.Ttl = 120
	if _, err := svc.SaveDomain(ctx, d); err != nil {
		t.Fatalf("resave domain error: %s", err)
	}
	got, err = svc.DescribeDomain(ctx, &domain.DescribeDomainRequest{Id: id})
	if err != nil {
		t.Fatalf("describe domain after update error: %s", err)
	}
	if got.Describe.Ttl != 120 || got.Records.Total != 1 || len(got.Records.Items) != 1 || got.Records.Items[0].Value != "5.6.7.8" {
		t.Fatalf("domain update not applied: %+v %+v", got.Describe, got.Records)
	}

	if _, err := svc.DeleteDomain(ctx, &domain.DeleteDomainRequest{Id: id}); err != nil {
		t.Fatalf("delete domain error: %s", err)
	}
	set, err = svc.QueryDomain(ctx, &domain.QueryDomainRequest{Keywords: "it.example.com"})
	if err != nil || set.Total != 0 {
		t.Fatalf("deleted domain still queryable: total=%d err=%v", set.Total, err)
	}
}
