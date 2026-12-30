// Package item la gRPC client goi item-service (proto/item.proto, ITEM_URL).
//
// Ban TS: ItemModule dang ky ClientsModule GRPC voi loader keepCase: true,
// ItemService.handleAddItem -> addItem, handleSwapItem -> swapItem (cac
// handle* khac khong bi EmailController goi). O day chi dung hai RPC do, nhung
// giu day du client method de sau nay mo rong nhu TS.
package item

import (
	"context"

	pb "github.com/DANG-PH/queue-service-go/internal/protocol/pb"
	"github.com/DANG-PH/queue-service-go/internal/grpcinternal"
	"google.golang.org/grpc"
)

// Client bam gRPC interface cua pb de test duoc bang fake.
type Client interface {
	GetItemsByUser(ctx context.Context, req *pb.UserIdRequest, opts ...grpc.CallOption) (*pb.ItemsResponse, error)
	AddItem(ctx context.Context, req *pb.AddItemRequest, opts ...grpc.CallOption) (*pb.ItemResponse, error)
	UpdateItem(ctx context.Context, req *pb.Item, opts ...grpc.CallOption) (*pb.ItemResponse, error)
	DeleteItem(ctx context.Context, req *pb.ItemIdRequest, opts ...grpc.CallOption) (*pb.MessageResponse, error)
	AddMultipleItems(ctx context.Context, req *pb.AddMultipleItemsRequest, opts ...grpc.CallOption) (*pb.ItemsResponse, error)
	GetItemsByItemUuids(ctx context.Context, req *pb.GetItemsByItemUuidsRequest, opts ...grpc.CallOption) (*pb.GetItemsByItemUuidsResponse, error)
	SwapItem(ctx context.Context, req *pb.SwapItemRequest, opts ...grpc.CallOption) (*pb.SwapItemResponse, error)
}

type Service struct {
	client Client
	conn   *grpc.ClientConn
}

func New(addr, internalToken string) (*Service, error) {
	conn, err := grpc.NewClient(addr, grpcinternal.DialOptions(internalToken)...)
	if err != nil {
		return nil, err
	}
	return &Service{client: pb.NewItemServiceClient(conn), conn: conn}, nil
}

func (s *Service) Close() error {
	if s.conn == nil {
		return nil
	}
	return s.conn.Close()
}

// HandleAddItem mirror ItemService.handleAddItem (firstValueFrom(addItem)).
func (s *Service) HandleAddItem(ctx context.Context, req *pb.AddItemRequest) (*pb.ItemResponse, error) {
	return s.client.AddItem(ctx, req)
}

// HandleSwapItem mirror ItemService.handleSwapItem (firstValueFrom(swapItem)).
func (s *Service) HandleSwapItem(ctx context.Context, req *pb.SwapItemRequest) (*pb.SwapItemResponse, error) {
	return s.client.SwapItem(ctx, req)
}
