// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/crawl/postlist_test
// +----------------------------------------------------------------------
package crawl

import "testing"

func TestFetchCommentPagesTruncation(t *testing.T) {
	pages := []commentListResponse{
		{
			Data: commentListData{
				Comments:         []map[string]any{{"commentId": "c1"}},
				LastBuff:         "page-2",
				DownContinueFlag: 1,
			},
		},
		{
			Data: commentListData{
				Comments:         []map[string]any{{"commentId": "c2"}},
				LastBuff:         "page-3",
				DownContinueFlag: 1,
			},
		},
	}
	index := 0
	comments, truncated, err := fetchCommentPages(2, func(_ string) (commentListResponse, error) {
		response := pages[index]
		index++
		return response, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(comments) != 2 || !truncated {
		t.Fatalf("comments=%d truncated=%v", len(comments), truncated)
	}

	index = 0
	comments, truncated, err = fetchCommentPages(3, func(_ string) (commentListResponse, error) {
		response := pages[index]
		index++
		if index == 2 {
			response.Data.DownContinueFlag = 0
			response.Data.LastBuff = ""
		}
		return response, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(comments) != 2 || truncated || index != 2 {
		t.Fatalf("comments=%d truncated=%v requests=%d", len(comments), truncated, index)
	}
}
