package port

import "context"

type Service interface {
	Test(ctx context.Context) error
}
