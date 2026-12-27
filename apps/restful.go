package apps

import (
	"errors"
	"fmt"
	"strings"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/exception"
	"github.com/infraboard/mcube/http/request"
	"github.com/infraboard/mcube/http/restful/accessor/form"
	"github.com/infraboard/mcube/http/restful/accessor/yaml"
	"github.com/infraboard/mcube/http/restful/accessor/yamlk8s"
)

var (
	restfulApps = map[string]RESTfulApp{}
)

// HTTPService Http服务的实例
type RESTfulApp interface {
	InternalApp
	Registry(*restful.WebService)
	Version() string
}

// RegistryRESTfulApp 服务实例注册
func RegistryRESTfulApp(app RESTfulApp) {
	// 已经注册的服务禁止再次注册
	_, ok := restfulApps[app.Name()]
	if ok {
		panic(fmt.Sprintf("http app %s has registed", app.Name()))
	}

	restfulApps[app.Name()] = app
}

// LoadedRESTfulApp 查询加载成功的服务
func LoadedRESTfulApp() (apps []string) {
	for k := range restfulApps {
		apps = append(apps, k)
	}

	return
}

func GetRESTfulApp(name string) RESTfulApp {
	app, ok := restfulApps[name]
	if !ok {
		panic(fmt.Sprintf("http app %s not registed", name))
	}

	return app
}

// LoadRESTfulApp 装载所有的 restful app
func LoadRESTfulApp(pathPrefix string, root *restful.Container) {
	for _, api := range restfulApps {
		pathPrefix = strings.TrimSuffix(pathPrefix, "/")
		ws := new(restful.WebService)
		ws.
			Path(fmt.Sprintf("%s/%s/%s", pathPrefix, api.Version(), api.Name())).
			Consumes(restful.MIME_JSON, restful.MIME_XML, form.MIME_POST_FORM, form.MIME_MULTIPART_FORM, yaml.MIME_YAML, yamlk8s.MIME_YAML).
			Produces(restful.MIME_JSON, restful.MIME_XML, yaml.MIME_YAML, yamlk8s.MIME_YAML)
		api.Registry(ws)
		root.Add(ws)
	}

	// 根路径兜底 WebService(无路由): 让未命中任何模块前缀的请求也进入 go-restful 容器,
	// 从而经过访问日志/指标过滤器并返回标准 404; 否则会被 http.ServeMux 提前 404, 绕过过滤器。
	fallback := new(restful.WebService)
	fallback.Path("/")
	root.Add(fallback)
}

// DecodeJSONBody 解析 JSON 请求体, 解析失败统一转换为 BadRequest 异常
func DecodeJSONBody(r *restful.Request, v interface{}) error {
	if err := request.GetDataFromRequest(r.Request, v); err != nil {
		var apiErr exception.APIException
		if errors.As(err, &apiErr) {
			return apiErr
		}
		return exception.NewBadRequest("decode request body error, %s", err)
	}
	return nil
}
