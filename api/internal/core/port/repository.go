package port

import "context"

type Repository interface {
	Transactional(ctx context.Context, f func(c context.Context) error) error
}
