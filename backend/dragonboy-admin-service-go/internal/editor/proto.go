package editor

import (
	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
)

// ToProto convert domain → proto message (create_at/update_at dạng ISO string,
// khớp TS .toISOString()).
func (p *Post) ToProto() *pb.Post {
	if p == nil {
		return nil
	}
	return &pb.Post{
		Id:             p.ID,
		Title:          p.Title,
		UrlAnh:         p.ImageURL,
		Content:        p.Content,
		EditorId:       p.EditorID,
		EditorRealname: p.EditorRealname,
		Status:         p.Status,
		CreateAt:       p.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00"),
		UpdateAt:       p.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00"),
	}
}

func toPostProtos(posts []*Post) []*pb.Post {
	out := make([]*pb.Post, 0, len(posts))
	for _, p := range posts {
		out = append(out, p.ToProto())
	}
	return out
}
