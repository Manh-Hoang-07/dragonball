package partner

import (
	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
)

// ToProto convert domain → proto message (createdAt dạng ISO string, khớp TS).
func (a *Account) ToProto() *pb.AccountSell {
	if a == nil {
		return nil
	}
	buyerID := int32(0)
	if a.BuyerID != nil {
		buyerID = *a.BuyerID
	}
	return &pb.AccountSell{
		Id: a.ID, Username: a.Username, Url: a.Url, Description: a.Description,
		Price: float64(a.Price), Status: a.Status, PartnerId: a.PartnerID, BuyerId: buyerID,
		CreatedAt: a.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00"),
	}
}

func toAccountProtos(accounts []*Account) []*pb.AccountSell {
	out := make([]*pb.AccountSell, 0, len(accounts))
	for _, a := range accounts {
		out = append(out, a.ToProto())
	}
	return out
}

func pagination(total int64, page, itemPerPage int) *pb.PaginationResponse {
	lastPage := 0
	if itemPerPage > 0 {
		lastPage = int((total + int64(itemPerPage) - 1) / int64(itemPerPage))
	}
	nextPage, prevPage := -1, -1
	if page+1 <= lastPage {
		nextPage = page + 1
	}
	if page-1 >= 1 {
		prevPage = page - 1
	}
	return &pb.PaginationResponse{
		Total: int32(total), CurrentPage: int32(page),
		NextPage: int32(nextPage), PrevPage: int32(prevPage), LastPage: int32(lastPage),
	}
}
