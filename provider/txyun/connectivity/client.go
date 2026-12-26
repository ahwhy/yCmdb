package connectivity

import (
	billing "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/billing/v20180709"
	cdb "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cdb/v20170320"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	cvm "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cvm/v20170312"
)

// NewTencentCloudClient client
func NewTencentCloudClient(secretID, secretKey, region string) *TencentCloudClient {
	return &TencentCloudClient{
		Region:    region,
		SecretID:  secretID,
		SecretKey: secretKey,
	}
}

// TencentCloudClient client for all TencentCloud service
type TencentCloudClient struct {
	Region    string
	SecretID  string
	SecretKey string
	cvmConn   *cvm.Client
	cdbConn   *cdb.Client
	billConn  *billing.Client
}

// UseCvmClient cvm客户端
func (me *TencentCloudClient) CvmClient() (*cvm.Client, error) {
	if me.cvmConn != nil {
		return me.cvmConn, nil
	}

	credential := common.NewCredential(
		me.SecretID,
		me.SecretKey,
	)

	cpf := profile.NewClientProfile()
	cpf.HttpProfile.ReqMethod = "POST"
	cpf.HttpProfile.ReqTimeout = 300
	cpf.Language = "en-US"

	cvmConn, err := cvm.NewClient(credential, me.Region, cpf)
	if err != nil {
		return nil, err
	}
	me.cvmConn = cvmConn
	return me.cvmConn, nil
}

// CDBClient cdb客户端
func (me *TencentCloudClient) CDBClient() (*cdb.Client, error) {
	if me.cdbConn != nil {
		return me.cdbConn, nil
	}

	credential := common.NewCredential(
		me.SecretID,
		me.SecretKey,
	)

	cpf := profile.NewClientProfile()
	cpf.HttpProfile.ReqMethod = "POST"
	cpf.HttpProfile.ReqTimeout = 300
	cpf.Language = "en-US"

	cdbConn, err := cdb.NewClient(credential, me.Region, cpf)
	if err != nil {
		return nil, err
	}
	me.cdbConn = cdbConn
	return me.cdbConn, nil
}

// UseBillingClient billing客户端
func (me *TencentCloudClient) BillingClient() (*billing.Client, error) {
	if me.billConn != nil {
		return me.billConn, nil
	}
	credential := common.NewCredential(
		me.SecretID,
		me.SecretKey,
	)

	cpf := profile.NewClientProfile()
	cpf.HttpProfile.ReqMethod = "POST"
	cpf.HttpProfile.ReqTimeout = 300
	cpf.Language = "en-US"

	billConn, err := billing.NewClient(credential, me.Region, cpf)
	if err != nil {
		return nil, err
	}
	me.billConn = billConn
	return me.billConn, nil
}
