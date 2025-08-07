package main

import (
	"context"
	"fmt"
	"mime/multipart"

	"github.com/mengdu/ginutil"

	"github.com/gin-gonic/gin"
)

type Foo struct{}

type HelloReq struct {
	Name string `query:"name" binding:"required,min=1,max=10"`
}

func (f Foo) Hello(ctx context.Context, req *HelloReq) (string, error) {
	// c := ginutil.Context(ctx)
	// fmt.Println(c.Request.Method)
	return fmt.Sprintf("Hello, %s!", req.Name), nil
}

type UploadReq struct {
	Type string                `form:"type" binding:"required"`
	File *multipart.FileHeader `form:"file" binding:"required"`
}

func (f Foo) Upload(ctx context.Context, req *ginutil.FormData[UploadReq]) (*UploadReq, error) {
	return &req.Value, nil
}

type BindAllReq struct {
	Uri ginutil.Uri[struct {
		Uid int `uri:"uid" binding:"required"`
	}]
	Query ginutil.Query[struct {
		Name    string `query:"name" binding:"required,min=1,max=10"`
		Keyword string `query:"keyword"`
	}]
	Header ginutil.Header[struct {
		Token string `header:"x-token" binding:"required"`
	}]
	Body ginutil.JSON[struct {
		Ids  []int `json:"ids"`
		Attr bool  `json:"attr"`
	}]
}

func (f Foo) BindAll(ctx context.Context, req *BindAllReq) (*BindAllReq, error) {
	return req, nil
}

type CustomReply struct {
	Msg string
}

// Handle implements ginutil.CustomReplyer
func (d CustomReply) Handle(c *gin.Context) {
	c.String(200, d.Msg)
}

func (f Foo) Custom(ctx context.Context, req *ginutil.Void) (CustomReply, error) {
	return CustomReply{
		Msg: "Hi, Custom reply!",
	}, nil
}

func apiReply(c *gin.Context, err error, v any) {
	if err != nil {
		c.JSON(500, gin.H{
			"ret": -1,
			"msg": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"ret":  0,
		"msg":  "ok",
		"data": v,
	})
}

func main() {
	srv := gin.New()
	srv.SetTrustedProxies(nil)
	foo := Foo{}

	srv.GET("/", ginutil.Handle(apiReply, foo.Hello))
	srv.POST("/upload", ginutil.Handle(apiReply, foo.Upload))
	srv.Any("/any/:uid", ginutil.Handle(apiReply, foo.BindAll))
	srv.GET("/custom", ginutil.Handle(apiReply, foo.Custom))

	if err := srv.Run("localhost:8080"); err != nil {
		panic(err)
	}
}
