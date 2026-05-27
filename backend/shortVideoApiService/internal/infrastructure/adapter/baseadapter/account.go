package baseadapter

import (
	"context"
	"github.com/cloudzenith/DouTok/backend/baseService/api"
	"github.com/cloudzenith/DouTok/backend/shortVideoApiService/internal/infrastructure/adapter/baseadapter/accountoptions"
	"github.com/cloudzenith/DouTok/backend/shortVideoApiService/internal/infrastructure/utils/respcheck"
)

func (a *Adapter) Register(ctx context.Context, options ...accountoptions.RegisterOptions) (int64, error) {
	req := &api.RegisterRequest{}
	for _, option := range options {
		option(req)
	}

	resp, err := a.account.Register(ctx, req)
	return respcheck.CheckT[int64, *api.Metadata](
		resp, err,
		func() int64 {
			return resp.AccountId
		},
	)
}

func (a *Adapter) CheckAccount(ctx context.Context, options ...accountoptions.CheckAccountOption) (int64, error) {
	req := &api.CheckAccountRequest{}
	for _, option := range options {
		option(req)
	}

	resp, err := a.account.CheckAccount(ctx, req)
	return respcheck.CheckT[int64, *api.Metadata](
		resp, err,
		func() int64 {
			return resp.AccountId
		},
	)
}

func (a *Adapter) Bind(ctx context.Context, accountId int64, voucherType api.VoucherType, voucher string) error {
	resp, err := a.account.Bind(ctx, &api.BindRequest{
		AccountId:   accountId,
		VoucherType: voucherType,
		Voucher:     voucher,
	})
	return respcheck.Check[*api.Metadata](resp, err)
}

func (a *Adapter) Unbind(ctx context.Context, accountId int64, voucherType api.VoucherType) error {
	resp, err := a.account.Unbind(ctx, &api.UnbindRequest{
		AccountId:   accountId,
		VoucherType: voucherType,
	})
	return respcheck.Check[*api.Metadata](resp, err)
}
