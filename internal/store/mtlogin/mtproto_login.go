package mtlogin

import (
	"context"
	"maps"
	"time"
)

func (s *Store) SetMTProtoLogin(_ context.Context, id string, raw []byte, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	s.mem.mtprotoMu.Lock()
	now := time.Now().UTC()
	maps.DeleteFunc(s.mem.mtproto, func(_ string, entry mtprotoEntry) bool {
		return !entry.expiresAt.After(now)
	})
	s.mem.mtproto[id] = mtprotoEntry{
		raw:       append([]byte(nil), raw...),
		expiresAt: now.Add(ttl),
	}
	s.mem.mtprotoMu.Unlock()
	return nil
}

func (s *Store) GetMTProtoLogin(_ context.Context, id string) ([]byte, error) {
	s.mem.mtprotoMu.Lock()
	defer s.mem.mtprotoMu.Unlock()
	item, ok := s.mem.mtproto[id]
	if !ok {
		return nil, nil
	}
	if !item.expiresAt.After(time.Now()) {
		delete(s.mem.mtproto, id)
		return nil, nil
	}
	return append([]byte(nil), item.raw...), nil
}

func (s *Store) DeleteMTProtoLogin(_ context.Context, id string) error {
	s.mem.mtprotoMu.Lock()
	delete(s.mem.mtproto, id)
	s.mem.mtprotoMu.Unlock()
	return nil
}
