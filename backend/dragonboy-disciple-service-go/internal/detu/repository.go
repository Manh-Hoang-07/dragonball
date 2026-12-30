package detu

import "context"

// Repository là contract cho data access. Implementation cụ thể ở mysql/.
//
// Tách interface ở đây (cùng package với service) thay vì để ở mysql/ là vì
// theo Go convention: "consumer defines the interface" — service consume repo,
// nên service package sở hữu interface, repo package implement nó.
type Repository interface {
	FindByUserID(ctx context.Context, userID int32) (*DeTu, error)
	Save(ctx context.Context, d *DeTu) error
}
