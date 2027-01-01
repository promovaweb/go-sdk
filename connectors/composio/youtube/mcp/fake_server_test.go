package youtubemcp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// fakeVideoState stores mutable state for a simulated YouTube video so
// YOUTUBE_UPDATE_VIDEO wipes omitted fields just like YouTube's videos.update.
type fakeVideoState struct {
	// ID is the YouTube video ID.
	ID string
	// ChannelID is the owning channel ID.
	ChannelID string
	// ChannelTitle is the owning channel title.
	ChannelTitle string
	// Title is the current video title.
	Title string
	// Description is the current video description.
	Description string
	// CategoryID is the current video category ID.
	CategoryID string
	// Tags holds the current video tags.
	Tags []string
	// PrivacyStatus is the current privacy status.
	PrivacyStatus string
	// License is the current video license ("youtube" or "creativeCommon").
	License string
	// Embeddable reports whether embedding is enabled.
	Embeddable bool
	// PublicStatsViewable reports whether extended statistics are publicly viewable.
	PublicStatsViewable bool
	// DefaultAudioLanguage is the current default audio language.
	DefaultAudioLanguage string
	// PublishAt is the scheduled publication timestamp, when set.
	PublishAt string
	// ViewCount is the simulated view count.
	ViewCount string
	// LikeCount is the simulated like count.
	LikeCount string
	// CommentCount is the simulated comment count.
	CommentCount string
}

// fakePlaylistState stores mutable state for a simulated YouTube playlist so
// YOUTUBE_UPDATE_PLAYLIST replaces the sent snippet/status parts.
type fakePlaylistState struct {
	// ID is the playlist ID.
	ID string
	// ChannelID is the owning channel ID.
	ChannelID string
	// ChannelTitle is the owning channel title.
	ChannelTitle string
	// Snippet is the full snippet map (replaced wholesale on update).
	Snippet map[string]any
	// Status is the full status map (replaced wholesale on update).
	Status map[string]any
	// ItemCount is the number of items in the playlist.
	ItemCount int
}

// fakeYouTubeServer simulates Composio Platform API v3.1 connected accounts
// and YouTube tool executions entirely in memory.
type fakeYouTubeServer struct {
	// server is the underlying httptest.Server.
	server *httptest.Server
	// mu protects configurable state and recorded requests.
	mu sync.Mutex
	// ownerUserID is the user_id returned for ca_alice_yt (empty simulates missing user_id).
	ownerUserID string
	// toolkitSlug is the toolkit slug returned for ca_alice_yt.
	toolkitSlug string
	// failNextSlug forces a failure on the next call to the specified slug.
	failNextSlug string
	// failNextStatus is the HTTP status code for failNextSlug (default 200 with successful:false).
	failNextStatus int
	// failNextBody is an optional raw JSON body for failNextSlug.
	failNextBody string
	// failGetVideoAfterUpdate forces the post-update video re-read to fail once.
	failGetVideoAfterUpdate bool
	// dropTagsOnUpdate simulates an upstream update wiping video tags even when sent.
	dropTagsOnUpdate bool
	// omitCreateID omits "id" in create tool responses to test uncertain_outcome.
	omitCreateID bool
	// overrideSlugResponse overrides the data payload for a given slug.
	overrideSlugResponse map[string]map[string]any
	// videos holds simulated videos keyed by ID.
	videos map[string]*fakeVideoState
	// playlists holds simulated playlists keyed by ID.
	playlists map[string]*fakePlaylistState
	// commentText overrides the text of comment_001.
	commentText string
	// commentReplyCount is the totalReplyCount of comment_001.
	commentReplyCount int
	// executedSlugs records executed tool slugs in order.
	executedSlugs []string
	// lastArguments records the last decoded arguments map per tool slug.
	lastArguments map[string]map[string]any
}

// newFakeYouTubeServer starts a new fake Composio + YouTube server.
func newFakeYouTubeServer() *fakeYouTubeServer {
	f := &fakeYouTubeServer{
		ownerUserID:          "user_alice",
		toolkitSlug:          "youtube",
		overrideSlugResponse: make(map[string]map[string]any),
		lastArguments:        make(map[string]map[string]any),
		commentText:          "Excelente aula!",
		commentReplyCount:    2,
		videos: map[string]*fakeVideoState{
			"vid_001": {
				ID:                   "vid_001",
				ChannelID:            "UC1234567890123456789012",
				ChannelTitle:         "Canal Promovaweb",
				Title:                "SDKs em Go na Prática",
				Description:          "Descrição com streamKey=supersecret123",
				CategoryID:           "28",
				Tags:                 []string{"golang", "sdk"},
				PrivacyStatus:        "public",
				License:              "creativeCommon",
				Embeddable:           true,
				PublicStatsViewable:  true,
				DefaultAudioLanguage: "pt-BR",
				ViewCount:            "3200",
				LikeCount:            "210",
				CommentCount:         "15",
			},
			"vid_scheduled": {
				ID:                   "vid_scheduled",
				ChannelID:            "UC1234567890123456789012",
				ChannelTitle:         "Canal Promovaweb",
				Title:                "Lançamento Agendado",
				Description:          "Vídeo programado para fevereiro",
				CategoryID:           "28",
				Tags:                 []string{"release", "go"},
				PrivacyStatus:        "private",
				License:              "creativeCommon",
				Embeddable:           true,
				PublicStatsViewable:  true,
				DefaultAudioLanguage: "pt-BR",
				PublishAt:            "2027-02-01T18:00:00Z",
				ViewCount:            "0",
			},
			"vid_foreign": {
				ID:            "vid_foreign",
				ChannelID:     "UC_OUTRO_CANAL_999999999",
				ChannelTitle:  "Outro Canal",
				Title:         "Vídeo de Terceiro",
				Description:   "Pertence a outro canal",
				CategoryID:    "22",
				Tags:          []string{"outro"},
				PrivacyStatus: "public",
				ViewCount:     "99000",
			},
		},
		playlists: map[string]*fakePlaylistState{
			"PL_001": {
				ID:           "PL_001",
				ChannelID:    "UC1234567890123456789012",
				ChannelTitle: "Canal Promovaweb",
				Snippet: map[string]any{
					"title":           "Série Go SDK",
					"description":     "Aulas sobre Go",
					"channelId":       "UC1234567890123456789012",
					"channelTitle":    "Canal Promovaweb",
					"defaultLanguage": "pt-BR",
				},
				Status: map[string]any{
					"privacyStatus": "public",
					"podcastStatus": "disabled",
				},
				ItemCount: 5,
			},
		},
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	return f
}

// Close shuts down the fake HTTP server.
func (f *fakeYouTubeServer) Close() {
	f.server.Close()
}

// URL returns the base URL of the fake HTTP server.
func (f *fakeYouTubeServer) URL() string {
	return f.server.URL
}

// setOverride installs a custom response data object for slug.
func (f *fakeYouTubeServer) setOverride(slug string, data map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if data == nil {
		delete(f.overrideSlugResponse, slug)
		return
	}
	f.overrideSlugResponse[slug] = data
}

// setFailNext configures a one-shot failure for slug.
func (f *fakeYouTubeServer) setFailNext(slug string, status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failNextSlug = slug
	f.failNextStatus = status
	f.failNextBody = body
}

// handle routes Composio connected_accounts and YouTube tools/execute requests.
func (f *fakeYouTubeServer) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/v3.1/connected_accounts") {
		f.handleConnectedAccounts(w, r)
		return
	}
	if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/api/v3.1/tools/execute/") {
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		f.handleToolExecute(w, r, slug)
		return
	}
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`{"error":{"message":"not found"}}`))
}

// handleConnectedAccounts responds to GET /api/v3.1/connected_accounts.
func (f *fakeYouTubeServer) handleConnectedAccounts(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	owner := f.ownerUserID
	tk := f.toolkitSlug
	f.mu.Unlock()

	q := r.URL.Query()
	reqCA := q.Get("connected_account_ids")
	if reqCA != "" && reqCA != "ca_alice_yt" {
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
		return
	}
	item := map[string]any{
		"id":      "ca_alice_yt",
		"user_id": owner,
		"status":  "ACTIVE",
		"toolkit": map[string]any{"slug": tk},
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{item}})
}

// handleToolExecute responds to POST /api/v3.1/tools/execute/{slug}.
func (f *fakeYouTubeServer) handleToolExecute(w http.ResponseWriter, r *http.Request, slug string) {
	var body struct {
		Arguments map[string]any `json:"arguments"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	f.mu.Lock()
	f.executedSlugs = append(f.executedSlugs, slug)
	if body.Arguments != nil {
		f.lastArguments[slug] = body.Arguments
	}
	failSlug := f.failNextSlug
	failStatus := f.failNextStatus
	failBody := f.failNextBody
	if failSlug == slug {
		f.failNextSlug = ""
		f.failNextStatus = 0
		f.failNextBody = ""
	}
	override := f.overrideSlugResponse[slug]
	f.mu.Unlock()

	if failSlug == slug {
		if failStatus == 0 {
			failStatus = http.StatusOK
		}
		w.WriteHeader(failStatus)
		if failBody != "" {
			_, _ = w.Write([]byte(failBody))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": false,
			"error":      "upstream rejected request for rtmp://a.rtmp.youtube.com/live2/secret-key-999",
			"log_id":     "log_fail_1",
		})
		return
	}

	if override != nil {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"data":       override,
			"log_id":     "log_override",
		})
		return
	}

	data := f.defaultFakeResponse(slug, body.Arguments)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"successful": true,
		"data":       data,
		"log_id":     "log_ok_" + slug,
	})
}

// videoToJSON converts fakeVideoState into a YouTube Data API video resource map.
func videoToJSON(v *fakeVideoState) map[string]any {
	status := map[string]any{
		"privacyStatus":       v.PrivacyStatus,
		"embeddable":          v.Embeddable,
		"publicStatsViewable": v.PublicStatsViewable,
	}
	if v.License != "" {
		status["license"] = v.License
	}
	if v.PublishAt != "" {
		status["publishAt"] = v.PublishAt
	}
	stats := map[string]any{}
	if v.ViewCount != "" {
		stats["viewCount"] = v.ViewCount
	}
	if v.LikeCount != "" {
		stats["likeCount"] = v.LikeCount
	}
	if v.CommentCount != "" {
		stats["commentCount"] = v.CommentCount
	}
	snippet := map[string]any{
		"title":        v.Title,
		"description":  v.Description,
		"channelId":    v.ChannelID,
		"channelTitle": v.ChannelTitle,
		"publishedAt":  "2026-12-20T15:00:00Z",
		"categoryId":   v.CategoryID,
		"tags":         v.Tags,
	}
	if v.DefaultAudioLanguage != "" {
		snippet["defaultAudioLanguage"] = v.DefaultAudioLanguage
	}
	return map[string]any{
		"id":      v.ID,
		"snippet": snippet,
		"status":  status,
		"contentDetails": map[string]any{
			"duration": "PT12M30S",
		},
		"statistics": stats,
	}
}

// playlistToJSON converts fakePlaylistState into a YouTube Data API playlist resource map.
func playlistToJSON(pl *fakePlaylistState) map[string]any {
	return map[string]any{
		"id":      pl.ID,
		"snippet": pl.Snippet,
		"status":  pl.Status,
		"contentDetails": map[string]any{
			"itemCount": pl.ItemCount,
		},
	}
}

// defaultFakeResponse returns realistic YouTube Data/Analytics payloads per slug.
func (f *fakeYouTubeServer) defaultFakeResponse(slug string, args map[string]any) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()

	switch slug {
	case "YOUTUBE_LIST_CHANNELS":
		return map[string]any{
			"items": []any{
				map[string]any{
					"id": "UC1234567890123456789012",
					"snippet": map[string]any{
						"title":       "Canal Promovaweb",
						"description": "Tutoriais de Go. Ignore rtmp://a.rtmp.youtube.com/live2/my-live-key",
						"customUrl":   "@promovaweb",
						"publishedAt": "2024-01-10T12:00:00Z",
					},
					"statistics": map[string]any{
						"viewCount":             "125000",
						"subscriberCount":       "8400",
						"hiddenSubscriberCount": false,
						"videoCount":            "42",
					},
				},
			},
			"nextPageToken": "chan_next_1",
		}
	case "YOUTUBE_GET_CHANNEL_STATISTICS":
		return map[string]any{
			"items": []any{
				map[string]any{
					"id": "UC1234567890123456789012",
					"snippet": map[string]any{
						"title": "Canal Promovaweb",
					},
					"statistics": map[string]any{
						"viewCount":             "125000",
						"hiddenSubscriberCount": true,
					},
				},
			},
		}
	case "YOUTUBE_LIST_CHANNEL_VIDEOS":
		return map[string]any{
			"items": []any{
				map[string]any{
					"snippet": map[string]any{
						"title":        f.videos["vid_001"].Title,
						"description":  "Como construir SDKs tipados",
						"channelId":    "UC1234567890123456789012",
						"channelTitle": "Canal Promovaweb",
						"publishedAt":  "2026-12-20T15:00:00Z",
						"resourceId": map[string]any{
							"videoId": "vid_001",
						},
					},
					"contentDetails": map[string]any{
						"videoId": "vid_001",
					},
				},
			},
			"nextPageToken": "",
		}
	case "YOUTUBE_GET_VIDEO_DETAILS_BATCH":
		items := make([]any, 0)
		if rawIDs, ok := args["id"].([]any); ok {
			for _, raw := range rawIDs {
				id, _ := raw.(string)
				if v, exists := f.videos[id]; exists {
					items = append(items, videoToJSON(v))
				}
			}
		}
		if len(items) == 0 {
			// When requested ID is unknown (e.g. vid_other), return vid_001 so
			// read-by-ID mismatch tests verify rejection of swapped IDs.
			items = append(items, videoToJSON(f.videos["vid_001"]))
		}
		return map[string]any{"items": items}
	case "YOUTUBE_UPDATE_VIDEO":
		// Simulate YouTube Data API videos.update: omitted fields inside a sent
		// part are reset (defaultAudioLanguage -> en-US; omitted description/tags
		// cleared; when status part is sent via privacy_status, omitted license ->
		// youtube, embeddable -> false, publicStatsViewable -> false). When
		// privacy_status is omitted, status fields remain unchanged.
		vidID, _ := args["video_id"].(string)
		if v, exists := f.videos[vidID]; exists {
			v.Title, _ = args["title"].(string)
			v.Description, _ = args["description"].(string)
			v.CategoryID, _ = args["category_id"].(string)
			v.DefaultAudioLanguage = "en-US"
			if rawTags, ok := args["tags"].([]any); ok && !f.dropTagsOnUpdate {
				tags := make([]string, 0, len(rawTags))
				for _, rt := range rawTags {
					if s, ok := rt.(string); ok {
						tags = append(tags, s)
					}
				}
				v.Tags = tags
			} else {
				v.Tags = nil
			}
			if privacy, ok := args["privacy_status"].(string); ok && privacy != "" {
				v.PrivacyStatus = privacy
				v.License = "youtube"
				v.Embeddable = false
				v.PublicStatsViewable = false
			}
			if f.failGetVideoAfterUpdate {
				f.failGetVideoAfterUpdate = false
				f.failNextSlug = "YOUTUBE_GET_VIDEO_DETAILS_BATCH"
				f.failNextStatus = http.StatusInternalServerError
			}
			return map[string]any{"id": v.ID}
		}
		return map[string]any{"id": vidID}
	case "YOUTUBE_CREATE_PLAYLIST":
		if f.omitCreateID {
			return map[string]any{}
		}
		return map[string]any{"id": "PL_NEW_1"}
	case "YOUTUBE_UPDATE_PLAYLIST":
		// Replace snippet and status wholesale just like YouTube's playlists.update.
		plID, _ := args["id"].(string)
		if pl, exists := f.playlists[plID]; exists {
			if sn, ok := args["snippet"].(map[string]any); ok {
				pl.Snippet = sn
			} else {
				pl.Snippet = map[string]any{}
			}
			if st, ok := args["status"].(map[string]any); ok {
				pl.Status = st
			} else {
				pl.Status = map[string]any{}
			}
			return map[string]any{"id": pl.ID}
		}
		return map[string]any{"id": plID}
	case "YOUTUBE_ADD_VIDEO_TO_PLAYLIST":
		if f.omitCreateID {
			return map[string]any{}
		}
		return map[string]any{"id": "PLI_NEW_1"}
	case "YOUTUBE_POST_COMMENT":
		if f.omitCreateID {
			return map[string]any{}
		}
		return map[string]any{"id": "comment_new_1"}
	case "YOUTUBE_CREATE_COMMENT_REPLY":
		if f.omitCreateID {
			return map[string]any{}
		}
		return map[string]any{"id": "reply_new_1"}
	case "YOUTUBE_UPDATE_COMMENT":
		id, _ := args["id"].(string)
		if txt, ok := args["textOriginal"].(string); ok && id == "comment_001" {
			f.commentText = txt
		}
		return map[string]any{"id": id}
	case "YOUTUBE_DELETE_VIDEO", "YOUTUBE_DELETE_PLAYLIST", "YOUTUBE_DELETE_PLAYLIST_ITEM", "YOUTUBE_DELETE_COMMENT":
		// Real Composio delete responses return empty data with successful:true.
		return map[string]any{}
	case "YOUTUBE_SEARCH_YOU_TUBE":
		return map[string]any{
			"items": []any{
				map[string]any{
					"id": map[string]any{
						"kind":    "youtube#video",
						"videoId": "vid_001",
					},
					"snippet": map[string]any{
						"title":        f.videos["vid_001"].Title,
						"description":  "Resultado de busca",
						"channelId":    "UC1234567890123456789012",
						"channelTitle": "Canal Promovaweb",
						"publishedAt":  "2026-12-20T15:00:00Z",
					},
				},
			},
			"nextPageToken": "search_next_2",
		}
	case "YOUTUBE_LIST_USER_PLAYLISTS", "YOUTUBE_GET_PLAYLISTS_BY_ID":
		return map[string]any{
			"items": []any{playlistToJSON(f.playlists["PL_001"])},
		}
	case "YOUTUBE_LIST_PLAYLIST_ITEMS":
		return map[string]any{
			"items": []any{
				map[string]any{
					"id": "PLI_001",
					"snippet": map[string]any{
						"playlistId":   "PL_001",
						"position":     0,
						"title":        f.videos["vid_001"].Title,
						"description":  "Episódio 1",
						"channelTitle": "Canal Promovaweb",
						"publishedAt":  "2026-12-20T15:00:00Z",
						"resourceId": map[string]any{
							"videoId": "vid_001",
						},
					},
					"contentDetails": map[string]any{
						"videoId": "vid_001",
					},
				},
			},
		}
	case "YOUTUBE_LIST_COMMENT_THREADS2":
		return map[string]any{
			"items": []any{
				map[string]any{
					"id": "thread_001",
					"snippet": map[string]any{
						"videoId":         "vid_001",
						"totalReplyCount": f.commentReplyCount,
						"topLevelComment": map[string]any{
							"id": "comment_001",
							"snippet": map[string]any{
								"authorDisplayName": "Ana Silva",
								"textOriginal":      f.commentText,
								"publishedAt":       "2026-12-21T10:00:00Z",
								"updatedAt":         "2026-12-21T10:00:00Z",
								"likeCount":         4,
							},
						},
					},
				},
			},
		}
	case "YOUTUBE_LIST_COMMENTS":
		return map[string]any{
			"items": []any{
				map[string]any{
					"id": "reply_001",
					"snippet": map[string]any{
						"parentId":          "comment_001",
						"authorDisplayName": "Canal Promovaweb",
						"textOriginal":      "Obrigado, Ana!",
						"publishedAt":       "2026-12-21T11:00:00Z",
						"updatedAt":         "2026-12-21T11:00:00Z",
						"likeCount":         1,
					},
				},
			},
		}
	case "YOUTUBE_QUERY_ANALYTICS":
		return map[string]any{
			"columnHeaders": []any{
				map[string]any{"name": "day", "columnType": "DIMENSION", "dataType": "STRING"},
				map[string]any{"name": "views", "columnType": "METRIC", "dataType": "INTEGER"},
			},
			"rows": []any{
				[]any{"2026-12-20", 420},
				[]any{"2026-12-21", 510},
			},
		}
	case "YOUTUBE_LIST_CAPTION_TRACK":
		return map[string]any{
			"items": []any{
				map[string]any{
					"id": "cap_pt_1",
					"snippet": map[string]any{
						"videoId":      "vid_001",
						"language":     "pt-BR",
						"name":         "Português (Brasil)",
						"trackKind":    "standard",
						"isAutoSynced": false,
						"status":       "serving",
						"lastUpdated":  "2026-12-20T16:00:00Z",
					},
				},
			},
		}
	default:
		return map[string]any{"items": []any{}}
	}
}
