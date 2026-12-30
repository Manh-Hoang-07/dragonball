package partner

import (
	"context"

	"github.com/DANG-PH/admin-service-go/internal/errs"
	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
)

// Handler implement pb.PartnerServiceServer (gen từ proto/admin.proto).
// Mirror admin.controller.ts: BuyAccount → buyAccountSaga, MarkAccountAsSold
// bị comment trong TS (controller + service) nên handler trả Unimplemented.
type Handler struct {
	pb.UnimplementedPartnerServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateAccountSell(ctx context.Context, req *pb.CreateAccountSellRequest) (*pb.CreateAccountSellResponse, error) {
	if err := h.svc.CreateAccountSell(ctx, req); err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.CreateAccountSellResponse{Success: true}, nil
}

func (h *Handler) ConfirmAccountSell(ctx context.Context, req *pb.ConfirmAccountSellRequest) (*pb.ConfirmAccountSellResponse, error) {
	if err := h.svc.ConfirmAccountSell(ctx, req.Token); err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.ConfirmAccountSellResponse{Success: true}, nil
}

func (h *Handler) UpdateAccountSell(ctx context.Context, req *pb.UpdateAccountSellRequest) (*pb.AccountSellResponse, error) {
	a, err := h.svc.UpdateAccountSell(ctx, req)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.AccountSellResponse{Account: a.ToProto()}, nil
}

func (h *Handler) DeleteAccountSell(ctx context.Context, req *pb.DeleteAccountSellRequest) (*pb.AccountSellResponse, error) {
	a, err := h.svc.DeleteAccountSell(ctx, req.Id)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.AccountSellResponse{Account: a.ToProto()}, nil
}

func (h *Handler) GetAllActiveAccounts(ctx context.Context, req *pb.ListAccountSellRequest) (*pb.ListAccountSellResponse, error) {
	accounts, pagination, err := h.svc.GetAllActiveAccounts(ctx, req)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.ListAccountSellResponse{Accounts: toAccountProtos(accounts), PaginationResponse: pagination}, nil
}

func (h *Handler) GetAccountsByPartner(ctx context.Context, req *pb.GetAccountsByPartnerRequest) (*pb.ListAccountSellResponse, error) {
	accounts, pagination, err := h.svc.GetAccountsByPartner(ctx, req)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.ListAccountSellResponse{Accounts: toAccountProtos(accounts), PaginationResponse: pagination}, nil
}

func (h *Handler) GetAccountById(ctx context.Context, req *pb.GetAccountByIdRequest) (*pb.AccountSellResponse, error) {
	a, err := h.svc.GetAccountByID(ctx, req.Id)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.AccountSellResponse{Account: a.ToProto()}, nil
}

func (h *Handler) BuyAccount(ctx context.Context, req *pb.BuyAccountRequest) (*pb.BuyAccountResponse, error) {
	msg, err := h.svc.BuyAccount(ctx, req)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.BuyAccountResponse{Message: msg}, nil
}

func (h *Handler) GetAllAccountByBuyer(ctx context.Context, req *pb.GetAllAccountByBuyerRequest) (*pb.GetAllAccountByBuyerResponse, error) {
	accounts, err := h.svc.GetAllAccountByBuyer(ctx, req.BuyerId)
	if err != nil {
		return nil, errs.Translate(err)
	}
	out := make([]*pb.AccountInformationResponse, 0, len(accounts))
	for _, a := range accounts {
		out = append(out, &pb.AccountInformationResponse{Username: a.Username, Password: a.Password})
	}
	return &pb.GetAllAccountByBuyerResponse{Accounts: out}, nil
}
