package router

import (
	"github.com/lihongsheng/go-admin/server/log"
	"github.com/lihongsheng/go-admin/server/plugin"
	"github.com/lihongsheng/go-admin/server/utils/response"

	"github.com/gin-gonic/gin"
)

func pluginRouter(p *gin.RouterGroup) {
	p.GET("/list", pluginList)
	for _, pl := range plugin.All() {
		group := p.Group("/" + pl.Name())
		pl.RegisterRoute(group)
		log.Global().Info("plugin route mounted: " + group.BasePath())
	}
}

// pluginList 已装插件
// @Summary 获取已安装插件
// @Tags 插件
// @Produce json
// @Success 200 {object} response.Body
// @Security BearerAuth
// @Router /private/v1/plugin/list [get]
func pluginList(c *gin.Context) {
	type item struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	out := []item{}
	for _, pl := range plugin.All() {
		out = append(out, item{pl.Name(), pl.Version()})
	}
	response.OK(c, gin.H{"list": out, "total": len(out)})
}
