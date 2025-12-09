package notify

import "context"

func (s *Service) Cancel(ctx context.Context, id int64) error {
	return s.repo.MarkCanceled(ctx, id)
}
