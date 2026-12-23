package main

import (
	"net/http"
	"strings"

	web "github.com/SinKingCloud/sinking-go/sinking-web"
)

// 预览接口只演示请求处理，数据不会持久化。
type book struct {
	Title string `json:"title"`
	Pages int    `json:"pages"`
}

func listBooks(c *web.Context) {
	var query struct {
		Page int `json:"page" default:"1"`
		Size int `json:"size" default:"20"`
	}
	if err := c.BindQuery(&query); err != nil || query.Page < 1 || query.Size < 1 || query.Size > 100 {
		c.Fail(http.StatusBadRequest, "page 必须为正整数，size 范围为 1 到 100")
		return
	}
	c.JSON(http.StatusOK, query)
}

func getBook(c *web.Context) {
	var params struct {
		ID int `json:"id"`
	}
	if err := c.BindParam(&params); err != nil || params.ID < 1 {
		c.Fail(http.StatusBadRequest, "id 必须为正整数")
		return
	}
	c.JSON(http.StatusOK, web.H{
		"id":         params.ID,
		"lang":       c.DefaultQuery("lang", "zh"),
		"request_id": c.GetString("request_id"),
	})
}

func preview(c *web.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var data book
	if err := c.BindJson(&data); err != nil {
		c.Fail(http.StatusBadRequest, "请提交有效的 JSON，大小不超过 64 KiB")
		return
	}
	if strings.TrimSpace(data.Title) == "" || data.Pages < 1 {
		c.Fail(http.StatusBadRequest, "书名不能为空，页数必须为正整数")
		return
	}
	c.JSON(http.StatusOK, data)
}

func form(c *web.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var data struct {
		Name      string `json:"name"`
		Subscribe bool   `json:"subscribe"`
	}
	if err := c.BindForm(&data); err != nil || strings.TrimSpace(data.Name) == "" {
		c.Fail(http.StatusBadRequest, "请填写名字")
		return
	}
	c.JSON(http.StatusOK, data)
}
