package service

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"
)

// RunWorker drains pending rows on startup and on each notification. Run one worker per database.
func (s *QuoteUpdateService) RunWorker(ctx context.Context) {
	for ctx.Err() == nil {
		q, err := s.repo.GetPending(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			select {
			case <-s.wakeup:
				continue
			case <-ctx.Done():
				return
			}
		}
		if err == nil {
			rate, fetchErr := s.rates.Latest(ctx, q.Code())
			if ctx.Err() != nil {
				return // leave the row pending for restart
			}
			if fetchErr != nil {
				log.Printf("quote %s: %v", q.ID(), fetchErr)
				err = s.repo.MarkFailed(ctx, q.ID())
			} else {
				q.ApplyRate(rate.Price, rate.UpdatedAt)
				err = s.repo.Update(ctx, q)
			}
		}
		if err != nil && ctx.Err() == nil {
			log.Printf("quote worker: %v", err)
			select {
			case <-time.After(time.Second):
			case <-ctx.Done():
				return
			}
		}
	}
}
