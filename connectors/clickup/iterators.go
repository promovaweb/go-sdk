package clickup

import (
	"context"
	"iter"
)

// All returns an [iter.Seq2] iterator over all tasks in listID, walking 0-based
// pages until ClickUp reports last_page=true or an empty page.
func (s *TasksService) All(ctx context.Context, listID string, opts *TasksListOptions) iter.Seq2[Task, error] {
	base := TasksListOptions{}
	startPage := 0
	if opts != nil {
		base = *opts
		if base.Page != nil {
			startPage = int(*base.Page)
		}
	}
	return paginatePages(ctx, startPage, func(ctx context.Context, page int) ([]Task, bool, error) {
		cur := base
		p := int64(page)
		cur.Page = &p
		res, _, err := s.List(ctx, listID, &cur)
		if err != nil {
			return nil, false, err
		}
		return res.Tasks, res.LastPage, nil
	})
}

// AllFiltered returns an [iter.Seq2] iterator over all filtered tasks across
// workspaceID, walking 0-based pages until an empty page is returned.
func (s *TasksService) AllFiltered(ctx context.Context, workspaceID string, opts *TasksListFilteredOptions) iter.Seq2[Task, error] {
	base := TasksListFilteredOptions{}
	startPage := 0
	if opts != nil {
		base = *opts
		if base.Page != nil {
			startPage = int(*base.Page)
		}
	}
	return paginatePages(ctx, startPage, func(ctx context.Context, page int) ([]Task, bool, error) {
		cur := base
		p := int64(page)
		cur.Page = &p
		res, _, err := s.ListFiltered(ctx, workspaceID, &cur)
		if err != nil {
			return nil, false, err
		}
		return res.Tasks, len(res.Tasks) == 0, nil
	})
}

// AllTasks returns an [iter.Seq2] iterator over all tasks in viewID, walking
// 0-based pages until ClickUp reports last_page=true or an empty page.
func (s *ViewsService) AllTasks(ctx context.Context, viewID string, opts *ViewsTasksOptions) iter.Seq2[Task, error] {
	startPage := 0
	if opts != nil && opts.Page != nil {
		startPage = int(*opts.Page)
	}
	return paginatePages(ctx, startPage, func(ctx context.Context, page int) ([]Task, bool, error) {
		p := int64(page)
		res, _, err := s.Tasks(ctx, viewID, &ViewsTasksOptions{Page: &p})
		if err != nil {
			return nil, false, err
		}
		return res.Tasks, res.LastPage, nil
	})
}

// AllTaskComments returns an [iter.Seq2] iterator over all comments on taskID
// using ClickUp's dual (start, start_id) cursor pagination.
func (s *CommentsService) AllTaskComments(ctx context.Context, taskID string, opts *CommentsListTaskCommentsOptions) iter.Seq2[Comment, error] {
	base := CommentsListTaskCommentsOptions{}
	var initial CommentCursor
	if opts != nil {
		base = *opts
		if opts.Start != nil {
			initial.Start = EpochMillis(*opts.Start)
		}
		initial.StartID = StringID(opts.StartID)
	}
	return paginateComments(ctx, initial,
		func(ctx context.Context, cur CommentCursor) ([]Comment, error) {
			o := base
			if cur.Start > 0 {
				v := int64(cur.Start)
				o.Start = &v
			}
			o.StartID = string(cur.StartID)
			res, _, err := s.ListTaskComments(ctx, taskID, &o)
			if err != nil {
				return nil, err
			}
			return res.Comments, nil
		},
		func(c Comment) CommentCursor {
			return CommentCursor{Start: c.Date, StartID: c.ID}
		},
	)
}

// AllChatViewComments returns an [iter.Seq2] iterator over all comments on
// viewID using ClickUp's dual (start, start_id) cursor pagination.
func (s *CommentsService) AllChatViewComments(ctx context.Context, viewID string, opts *CommentsListChatViewCommentsOptions) iter.Seq2[Comment, error] {
	var initial CommentCursor
	if opts != nil {
		if opts.Start != nil {
			initial.Start = EpochMillis(*opts.Start)
		}
		initial.StartID = StringID(opts.StartID)
	}
	return paginateComments(ctx, initial,
		func(ctx context.Context, cur CommentCursor) ([]Comment, error) {
			o := &CommentsListChatViewCommentsOptions{StartID: string(cur.StartID)}
			if cur.Start > 0 {
				v := int64(cur.Start)
				o.Start = &v
			}
			res, _, err := s.ListChatViewComments(ctx, viewID, o)
			if err != nil {
				return nil, err
			}
			return res.Comments, nil
		},
		func(c Comment) CommentCursor {
			return CommentCursor{Start: c.Date, StartID: c.ID}
		},
	)
}

// All returns an [iter.Seq2] iterator over all Docs matching opts in
// workspaceID, following ClickUp API v3 next_cursor tokens.
func (s *DocsService) All(ctx context.Context, workspaceID string, opts *DocsSearchOptions) iter.Seq2[Doc, error] {
	base := DocsSearchOptions{}
	if opts != nil {
		base = *opts
	}
	return paginateCursor(ctx, base.NextCursor, func(ctx context.Context, cursor string) ([]Doc, string, error) {
		cur := base
		cur.NextCursor = cursor
		res, _, err := s.Search(ctx, workspaceID, &cur)
		if err != nil {
			return nil, "", err
		}
		return res.Docs, res.NextCursor, nil
	})
}

// AllChannels returns an [iter.Seq2] iterator over all Chat channels in
// workspaceID, following ClickUp API v3 next_cursor tokens.
func (s *ChatService) AllChannels(ctx context.Context, workspaceID string, opts *ChatListChannelsOptions) iter.Seq2[ChatListChannelsResponseDataItem, error] {
	base := ChatListChannelsOptions{}
	if opts != nil {
		base = *opts
	}
	return paginateCursor(ctx, base.Cursor, func(ctx context.Context, cursor string) ([]ChatListChannelsResponseDataItem, string, error) {
		cur := base
		cur.Cursor = cursor
		res, _, err := s.ListChannels(ctx, workspaceID, &cur)
		if err != nil {
			return nil, "", err
		}
		return res.Data, res.NextCursor, nil
	})
}

// AllMessages returns an [iter.Seq2] iterator over all Chat messages in
// channelID, following ClickUp API v3 next_cursor tokens.
func (s *ChatService) AllMessages(ctx context.Context, workspaceID, channelID string, opts *ChatListMessagesOptions) iter.Seq2[ChatListMessagesResponseDataItem, error] {
	base := ChatListMessagesOptions{}
	if opts != nil {
		base = *opts
	}
	return paginateCursor(ctx, base.Cursor, func(ctx context.Context, cursor string) ([]ChatListMessagesResponseDataItem, string, error) {
		cur := base
		cur.Cursor = cursor
		res, _, err := s.ListMessages(ctx, workspaceID, channelID, &cur)
		if err != nil {
			return nil, "", err
		}
		return res.Data, res.NextCursor, nil
	})
}

// All returns an [iter.Seq2] iterator over all v3 attachments on an entity,
// following ClickUp API v3 next_cursor tokens.
func (s *AttachmentsService) All(ctx context.Context, workspaceID, entityType, entityID string, opts *AttachmentsListOptions) iter.Seq2[Attachment, error] {
	base := AttachmentsListOptions{}
	if opts != nil {
		base = *opts
	}
	return paginateCursor(ctx, base.Cursor, func(ctx context.Context, cursor string) ([]Attachment, string, error) {
		cur := base
		cur.Cursor = cursor
		res, _, err := s.List(ctx, workspaceID, entityType, entityID, &cur)
		if err != nil {
			return nil, "", err
		}
		return res.Data, res.NextCursor, nil
	})
}
