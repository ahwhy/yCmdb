package impl

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/apps/secret"
	"github.com/ahwhy/yCmdb/conf"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试: 需要可用的 MySQL/MariaDB, 通过 CMDB_IT_DSN 注入连接串后执行。
func openSecretITDB(t *testing.T) (*gorm.DB, string) {
	t.Helper()
	dsn := os.Getenv("CMDB_IT_DSN")
	if dsn == "" {
		t.Skip("CMDB_IT_DSN not set, skip integration test")
	}
	if os.Getenv("APP_ENCRYPT_KEY") == "" {
		os.Setenv("APP_ENCRYPT_KEY", "it-test-encrypt-key")
	}
	if err := conf.LoadConfigFromEnv(); err != nil {
		t.Fatalf("load config from env error: %s", err)
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open mysql error: %s", err)
	}
	return db, conf.C().App.EncryptKey
}

func cleanupSecretIT(t *testing.T, db *gorm.DB, apiKey string) {
	t.Helper()
	if err := db.Where("api_key = ?", apiKey).Delete(&SecretRecord{}).Error; err != nil {
		t.Fatalf("cleanup secret error: %s", err)
	}
}

func TestITSecretLifecycle(t *testing.T) {
	db, key := openSecretITDB(t)
	svc := &service{db: db}
	ctx := context.Background()
	apiKey := "it-ak-0001"
	cleanupSecretIT(t, db, apiKey)
	defer cleanupSecretIT(t, db, apiKey)

	req := &secret.CreateSecretRequest{
		Description:     "it-secret",
		Vendor:          resource.Vendor_ALIYUN,
		AllowRegions:    []string{"cn-hangzhou", "cn-beijing"},
		CrendentialType: secret.CrendentialType_API_KEY,
		ApiKey:          apiKey,
		ApiSecret:       "it-sk-plain",
		RequestRate:     10,
	}
	ins, err := svc.CreateSecret(ctx, req)
	if err != nil {
		t.Fatalf("create secret error: %s", err)
	}

	// 入库必须是密文, 不能是明文
	var raw SecretRecord
	if err := db.Where("id = ?", ins.Id).First(&raw).Error; err != nil {
		t.Fatalf("load secret record error: %s", err)
	}
	if !strings.HasPrefix(raw.ApiSecret, conf.CIPHER_TEXT_PREFIX) {
		t.Fatalf("api secret stored without encryption: %s", raw.ApiSecret)
	}
	if raw.AllowRegions != "cn-hangzhou,cn-beijing" {
		t.Fatalf("allow regions = %s", raw.AllowRegions)
	}

	// Describe 返回密文, 可被正确解密
	got, err := svc.DescribeSecret(ctx, secret.NewDescribeSecretRequest(ins.Id))
	if err != nil {
		t.Fatalf("describe secret error: %s", err)
	}
	if got.Vendor != resource.Vendor_ALIYUN {
		t.Fatalf("vendor not restored: %v", got.Vendor)
	}
	if !got.IsAllowRegion("cn-beijing") || got.IsAllowRegion("cn-shanghai") {
		t.Fatalf("allow regions not restored: %v", got.AllowRegions)
	}
	if err := got.DecryptAPISecret(key); err != nil {
		t.Fatalf("decrypt api secret error: %s", err)
	}
	if got.ApiSecret != "it-sk-plain" {
		t.Fatalf("decrypted api secret = %s", got.ApiSecret)
	}

	// Query 返回脱敏数据
	set, err := svc.QuerySecret(ctx, &secret.QuerySecretRequest{Keywords: apiKey, PageSize: 10, PageNumber: 1})
	if err != nil {
		t.Fatalf("query secret error: %s", err)
	}
	if set.Total != 1 || len(set.Items) != 1 {
		t.Fatalf("query secret expect 1, got total=%d items=%d", set.Total, len(set.Items))
	}
	if set.Items[0].ApiSecret != "******" {
		t.Fatalf("api secret not desensed: %s", set.Items[0].ApiSecret)
	}
	if set.Items[0].ApiKey != apiKey {
		t.Fatalf("api key changed: %s", set.Items[0].ApiKey)
	}

	if _, err := svc.DeleteSecret(ctx, secret.NewDeleteSecretRequestWithID(ins.Id)); err != nil {
		t.Fatalf("delete secret error: %s", err)
	}
	if _, err := svc.DescribeSecret(ctx, secret.NewDescribeSecretRequest(ins.Id)); err == nil {
		t.Fatalf("expect not found after delete")
	}
}
