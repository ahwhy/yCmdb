package rest

import (
	"github.com/infraboard/mcube/client/rest"
)

func NewClient(conf *Config) *ClientSet {
	c := rest.NewRESTClient()
	c.SetBearerTokenAuth(conf.Token)
	c.SetBaseURL(conf.Address + conf.PathPrefix)
	return &ClientSet{
		c: c,
	}
}

type ClientSet struct {
	c *rest.RESTClient
}

// Resource 资源检索服务客户端
func (c *ClientSet) Resource() ResourceService {
	return &resourceImpl{client: c.c}
}
