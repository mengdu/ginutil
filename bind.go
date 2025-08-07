package ginutil

import (
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// QueryBinding implements `binding.Binding`
// is used to bind query strings and define fields using the tag 'query'
type QueryBinding struct{}

func (QueryBinding) Name() string {
	return "query"
}

func (q QueryBinding) Bind(req *http.Request, v any) error {
	values := req.URL.Query()
	if err := binding.MapFormWithTag(v, values, "query"); err != nil {
		return err
	}
	if binding.Validator == nil {
		return nil
	}
	return binding.Validator.ValidateStruct(v)
}

type GinBinder interface {
	Bind(c *gin.Context) error
}

// Ignore the type of binding.
type Void struct{}

func (Void) Bind(c *gin.Context, v any) error {
	return nil
}

type Uri[T any] struct {
	Value T `from:"uri"`
}

func (u *Uri[T]) Bind(c *gin.Context) error {
	return c.ShouldBindUri(&u.Value)
}

type Header[T any] struct {
	Value T `from:"header"`
}

func (h *Header[T]) Bind(c *gin.Context) error {
	return c.ShouldBindHeader(&h.Value)
}

type Query[T any] struct {
	Value T `from:"query"`
}

func (q *Query[T]) Bind(c *gin.Context) error {
	return c.ShouldBindWith(&q.Value, QueryBinding{})
}

type Form[T any] struct {
	Value T `from:"form-urlencoded"`
}

func (f *Form[T]) Bind(c *gin.Context) error {
	return c.ShouldBindWith(&f.Value, binding.FormPost)
}

type FormData[T any] struct {
	Value T `from:"form-data"`
}

func (f *FormData[T]) Bind(c *gin.Context) error {
	return c.ShouldBindWith(&f.Value, binding.FormMultipart)
}

type JSON[T any] struct {
	Value T `from:"json"`
}

func (j *JSON[T]) Bind(c *gin.Context) error {
	return c.ShouldBindWith(&j.Value, binding.JSON)
}

type XML[T any] struct {
	Value T `from:"xml"`
}

func (j *XML[T]) Bind(c *gin.Context) error {
	return c.ShouldBindWith(&j.Value, binding.XML)
}

type ProtoBuf[T any] struct {
	Value T `from:"protobuf"`
}

func (j *ProtoBuf[T]) Bind(c *gin.Context) error {
	return c.ShouldBindWith(&j.Value, binding.ProtoBuf)
}

type MsgPack[T any] struct {
	Value T `from:"msgpack"`
}

func (j *MsgPack[T]) Bind(c *gin.Context) error {
	return c.ShouldBindWith(&j.Value, binding.MsgPack)
}

func ShouldBind(c *gin.Context, v any) error {
	if _, ok := v.(Void); ok {
		return nil
	}

	if v, ok := v.(GinBinder); ok {
		return v.Bind(c)
	}

	t := reflect.TypeOf(v)
	tv := reflect.ValueOf(v)
	hasFeildBinder := false

	for t.Kind() == reflect.Ptr {
		t = t.Elem()
		tv = tv.Elem()
	}

	// for each fisrt level field binder in struct
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			if v, ok := tv.Field(i).Addr().Interface().(GinBinder); ok {
				hasFeildBinder = true
				if err := v.Bind(c); err != nil {
					return err
				}
			}
		}
	}

	if hasFeildBinder {
		return nil
	}

	if c.Request.Method == http.MethodGet {
		return c.ShouldBindWith(v, QueryBinding{})
	}

	return c.ShouldBindBodyWith(v, binding.JSON)
}
