package store

// Walls (D23): a party of kind "wall" collects photos of handwritten cards.

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

const (
	KindParty = "party"
	KindWall  = "wall"
)

// wallCodeLen: the code is a wall's only read protection and travels in links,
// nobody types it.
const wallCodeLen = 12

// CreateWall makes a wall. It does not end: ten years keep every check on ends_at simple.
func (s *Store) CreateWall(ctx context.Context, name string, themes []string) (Party, error) {
	return s.createParty(ctx, Party{Name: name, Kind: KindWall, Themes: themes, EndsAt: s.Now().AddDate(10, 0, 0).UnixMilli()}, wallCodeLen)
}

func encodeThemes(t []string) string {
	if len(t) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(t)
	return string(b)
}

func decodeThemes(raw string) ([]string, error) {
	out := []string{}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, fmt.Errorf("party themes: %w", err)
	}
	if out == nil {
		out = []string{}
	}
	return out, nil
}

// WallCards lists every card of a wall in any state, newest first.
func (s *Store) WallCards(ctx context.Context, code string) ([]Asset, error) {
	return s.queryAssets(ctx, "SELECT "+assetCols+" FROM assets WHERE party_code = ? AND kind = 'card' ORDER BY created_at DESC", code)
}

// SetCardTheme changes only the theme in a card's meta.
func (s *Store) SetCardTheme(ctx context.Context, code, id, theme string) error {
	res, err := s.db.ExecContext(ctx, "UPDATE assets SET meta = json_set(meta, '$.theme', ?) WHERE id = ? AND party_code = ? AND kind = 'card'", theme, id, code)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteRejectedCards removes rejected cards created longer than age ago and
// returns them, so the caller can delete their files.
func (s *Store) DeleteRejectedCards(ctx context.Context, age time.Duration) ([]Asset, error) {
	return s.queryAssets(ctx, "DELETE FROM assets WHERE kind = 'card' AND status = 'rejected' AND created_at < ? RETURNING "+assetCols,
		s.Now().Add(-age).UnixMilli())
}
