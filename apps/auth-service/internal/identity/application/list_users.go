package application

import (
	"context"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

const (
	defaultPageSize = 20
	maxPageSize     = 50
)

// ListUsersResult is one page and the token of the next one, empty on the last page.
type ListUsersResult struct {
	Users         []domain.PublicUser
	NextPageToken string
}

// ListUsers pages through the directory.
type ListUsers struct{ Directory Directory }

// Execute returns a page of active users. A page size of zero means the default, and one above
// the maximum is served as the maximum.
func (l ListUsers) Execute(ctx context.Context, pageSize int32, pageToken string) (ListUsersResult, error) {
	if pageSize < 0 {
		return ListUsersResult{}, domain.ValidationError{Message: "page size must not be negative"}
	}
	limit := defaultPageSize
	if pageSize > 0 {
		limit = min(int(pageSize), maxPageSize)
	}
	after, err := parsePageToken(pageToken)
	if err != nil {
		return ListUsersResult{}, err
	}
	page, err := l.Directory.ListActive(ctx, after, limit)
	if err != nil {
		return ListUsersResult{}, err
	}
	return ListUsersResult{Users: page.Users, NextPageToken: pageTokenFor(page.Next)}, nil
}
