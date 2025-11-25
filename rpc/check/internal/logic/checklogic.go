package logic

import (
	"context"
	"go.opentelemetry.io/otel"

	"bookstore/rpc/check/check"
	"bookstore/rpc/check/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

var meter = otel.GetMeterProvider().Meter("tmp.check.rpc")

type CheckLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCheckLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckLogic {
	return &CheckLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CheckLogic) Check(in *check.CheckReq) (*check.CheckResp, error) {
	// todo: add your logic here and delete this line

	counter, _ := meter.Int64Counter("apm_rpc_requests_total_myself")
	counter.Add(context.Background(), 1)

	resp, err := l.svcCtx.Model.FindOne(l.ctx, in.Book)
	if err != nil {
		return nil, err
	}

	return &check.CheckResp{
		Found: true,
		Price: resp.Price,
	}, nil
}
