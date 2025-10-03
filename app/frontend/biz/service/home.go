package service

import (
	"context"

	common "github.com/cloudwego/biz-demo/gomall/app2/frontend/hertz_gen/frontend/common"
	"github.com/cloudwego/hertz/pkg/app"
)

type HomeService struct {
	RequestContext *app.RequestContext
	Context        context.Context
}

func NewHomeService(Context context.Context, RequestContext *app.RequestContext) *HomeService {
	return &HomeService{RequestContext: RequestContext, Context: Context}
}

func (h *HomeService) Run(req *common.Empty) (map[string]any, error) {
	//defer func() {
	// hlog.CtxInfof(h.Context, "req = %+v", req)
	// hlog.CtxInfof(h.Context, "resp = %+v", resp)
	//}()
	// todo edit your code
	var resp = make(map[string]any)
	items := []map[string]any{
		{"Name": "T-shirt", "Price": 100, "Picture": "/static/image/cup.jpg"},
		{"Name": "phonesticker", "Price": 120, "Picture": "/static/image/phonesticker.jpg"},
		{"Name": "T-shirt", "Price": 100, "Picture": "/static/image/cup.jpg"},
		{"Name": "T-shirt", "Price": 100, "Picture": "/static/image/cup.jpg"},
		{"Name": "T-shirt", "Price": 100, "Picture": "/static/image/cup.jpg"},
	}
	resp["Title"] = "Hot Sales"
	resp["Items"] = items
	return resp, nil
}
