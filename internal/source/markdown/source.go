package markdown

import (
	"context"

	"github.com/cagdas/tdo/internal/model"
)

type Source struct {
	Path string
}

func New(path string) *Source { return &Source{Path: path} }

func (s *Source) Fetch(_ context.Context) ([]*model.Group, error) {
	return Parse(s.Path)
}

func (s *Source) Add(_ context.Context, item *model.Item) error {
	return AddItem(s.Path, item)
}

func (s *Source) Complete(_ context.Context, item *model.Item) error {
	return CompleteItem(s.Path, item)
}
