package adapter

import (
	"context"
	"fmt"

	"todoe/domain/user/domain"
	"todoe/internal/event"
)

func NewProjectionHandler(repo *MySQLRepository) func(context.Context, event.Event) error {
	return func(ctx context.Context, e event.Event) error {
		var user domain.User
		switch p := e.Payload.(type) {
		case domain.User:
			user = p
		case domain.RegisteredLocalPayload:
			user = p.User
		default:
			return fmt.Errorf("unexpected payload type %T", e.Payload)
		}
		result := repo.Upsert(ctx, user)
		if result.IsError() {
			return result.Error()
		}
		return nil
	}
}
