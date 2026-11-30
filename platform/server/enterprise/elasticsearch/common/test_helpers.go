// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.enterprise for license information.

package common

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/builder-shin/orlu/platform/server/channels/app/password/hashers"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createPost(userId string, channelId string, message string) *model.Post {
	post := &model.Post{
		Message:       message,
		ChannelId:     channelId,
		PendingPostId: model.NewId() + ":" + fmt.Sprint(model.GetMillis()),
		UserId:        userId,
		CreateAt:      1000000,
	}
	post.PreSave()

	return post
}

func createChannel(teamId, name, displayName string, channelType model.ChannelType) *model.Channel {
	channel := &model.Channel{
		TeamId:      teamId,
		Type:        channelType,
		Name:        name,
		DisplayName: displayName,
	}
	channel.PreSave()

	return channel
}

func createUser(username, nickname, firstName, lastName string) *model.User {
	user := &model.User{
		Username:  username,
		Password:  username,
		Nickname:  nickname,
		FirstName: firstName,
		LastName:  lastName,
	}
	if err := user.PreSave(hashers.GetLatestHasher()); err != nil {
		return nil
	}

	return user
}

func createFile(creatorID, channelID, postID, content, name, extension string) *model.FileInfo {
	file := &model.FileInfo{
		CreatorId: creatorID,
		ChannelId: channelID,
		PostId:    postID,
		Content:   content,
		Name:      name,
		Extension: extension,
	}
	file.PreSave()

	return file
}

// ClusterRecorder records the request bodies a fake search cluster receives. Its methods are safe
// to call from a test server handler.
type ClusterRecorder struct {
	mut           sync.Mutex
	postsTemplate []byte
	searchBodies  [][]byte
}

func (r *ClusterRecorder) RecordPostsTemplate(body []byte) {
	r.mut.Lock()
	defer r.mut.Unlock()

	r.postsTemplate = body
}

func (r *ClusterRecorder) RecordSearch(body []byte) {
	r.mut.Lock()
	defer r.mut.Unlock()

	r.searchBodies = append(r.searchBodies, body)
}

func (r *ClusterRecorder) PostsTemplate() []byte {
	r.mut.Lock()
	defer r.mut.Unlock()

	return r.postsTemplate
}

func (r *ClusterRecorder) SearchBodies() [][]byte {
	r.mut.Lock()
	defer r.mut.Unlock()

	return slices.Clone(r.searchBodies)
}

func (r *ClusterRecorder) ResetSearches() {
	r.mut.Lock()
	defer r.mut.Unlock()

	r.searchBodies = nil
}

// CatPluginsResponse builds a response for the CAT plugins API. As in a real CAT plugins response,
// nodes with no plugins have no rows.
func CatPluginsResponse(nodePlugins ...[]string) string {
	plugins := make([]string, 0)
	for i, pluginNames := range nodePlugins {
		for _, name := range pluginNames {
			plugins = append(plugins, fmt.Sprintf(`{"id":%q,"component":%q}`, fmt.Sprintf("node-%d", i+1), name))
		}
	}

	return fmt.Sprintf("[%s]", strings.Join(plugins, ","))
}

type indexTemplateRequest struct {
	Template struct {
		Settings struct {
			Analysis struct {
				Analyzer map[string]json.RawMessage `json:"analyzer"`
			} `json:"analysis"`
		} `json:"settings"`
		Mappings struct {
			Properties map[string]struct {
				Fields map[string]struct {
					Analyzer string `json:"analyzer"`
				} `json:"fields"`
			} `json:"properties"`
		} `json:"mappings"`
	} `json:"template"`
}

func parseIndexTemplate(t *testing.T, body []byte) indexTemplateRequest {
	t.Helper()

	var request indexTemplateRequest
	require.NoError(t, json.Unmarshal(body, &request))

	return request
}

// TemplatePropertyFields returns the sub-fields of the named property mapped to their analyzer, as
// declared by an index template request body.
func TemplatePropertyFields(t *testing.T, body []byte, property string) map[string]string {
	t.Helper()

	fields := map[string]string{}
	for name, field := range parseIndexTemplate(t, body).Template.Mappings.Properties[property].Fields {
		fields[name] = field.Analyzer
	}

	return fields
}

// TemplateAnalyzers returns the names of the analyzers declared by an index template request body.
func TemplateAnalyzers(t *testing.T, body []byte) []string {
	t.Helper()

	declared := parseIndexTemplate(t, body).Template.Settings.Analysis.Analyzer
	analyzers := make([]string, 0, len(declared))
	for name := range declared {
		analyzers = append(analyzers, name)
	}

	return analyzers
}

// SimpleQueryStringFields collects the field list of every simple_query_string clause in a search
// request body. The clauses are collected in an unspecified order.
func SimpleQueryStringFields(t *testing.T, body []byte) [][]string {
	t.Helper()

	var doc any
	require.NoError(t, json.Unmarshal(body, &doc))

	var collected [][]string
	var walk func(node any)
	walk = func(node any) {
		switch typed := node.(type) {
		case map[string]any:
			if clause, ok := typed["simple_query_string"].(map[string]any); ok {
				rawFields, ok := clause["fields"].([]any)
				require.True(t, ok, "simple_query_string clause without fields: %v", clause)
				fields := make([]string, 0, len(rawFields))
				for _, rawField := range rawFields {
					field, ok := rawField.(string)
					require.True(t, ok, "non-string field name: %v", rawField)
					fields = append(fields, field)
				}
				collected = append(collected, fields)
			}
			for _, value := range typed {
				walk(value)
			}
		case []any:
			for _, value := range typed {
				walk(value)
			}
		}
	}
	walk(doc)

	return collected
}

// RequireOnlyBaseFields asserts that the given search field lists cover the base message and
// attachments fields and target no analyzer sub-field such as message.nori.
func RequireOnlyBaseFields(t *testing.T, fields [][]string) {
	t.Helper()

	require.Contains(t, fields, []string{"message"})
	require.Contains(t, fields, []string{"attachments"})
	for _, fieldList := range fields {
		for _, field := range fieldList {
			require.NotContains(t, field, ".", "unexpected analyzer sub-field in %v", fieldList)
		}
	}
}

func CheckMatchesEqual(t *testing.T, expected model.PostSearchMatches, actual map[string][]string) {
	a := assert.New(t)

	a.Len(actual, len(expected), "Received matches for a different number of posts")

	for postId, expectedMatches := range expected {
		a.ElementsMatch(expectedMatches, actual[postId], fmt.Sprintf("%v: expected %v, got %v", postId, expectedMatches, actual[postId]))
	}
}

// CheckRetiredFileConfirmation exercises the configured transport and its live
// bulk writer against the same remote responses for both supported clients.
func CheckRetiredFileConfirmation(t *testing.T, index, id string, connect func(http.Handler) (queue func(), retire func() error)) {
	t.Helper()
	var calls atomic.Int32
	var priorIndex atomic.Bool
	queue, retire := connect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		if r.URL.Path == "/_bulk" {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "invalid bulk", 400)
				return
			}
			var items []string
			for line := range strings.SplitSeq(string(body), "\n") {
				switch {
				case strings.Contains(line, `"index":{`):
					priorIndex.Store(true)
					items = append(items, `{"index":{"status":201}}`)
				case strings.Contains(line, `"delete":{`):
					items = append(items, `{"delete":{"status":200}}`)
				}
			}
			fmt.Fprintf(w, `{"took":1,"errors":false,"items":[%s]}`, strings.Join(items, ","))
			return
		}
		if r.Method != http.MethodDelete || r.URL.Path != "/"+index+"/_doc/"+id || r.URL.Query().Get("refresh") != "true" {
			http.Error(w, "unexpected request", 400)
			return
		}
		switch calls.Add(1) {
		case 1:
			w.WriteHeader(403)
			fmt.Fprint(w, `{"error":{"type":"security_exception"},"status":403}`)
		case 2:
			fmt.Fprintf(w, `{"_index":%q,"_id":%q,"result":"deleted","_shards":{"total":1,"successful":1,"failed":0}}`, index, id)
		case 3:
			w.WriteHeader(404)
			fmt.Fprintf(w, `{"_index":%q,"_id":%q,"result":"not_found","_shards":{"total":1,"successful":1,"failed":0}}`, index, id)
		case 4:
			fmt.Fprintf(w, `{"_index":%q,"_id":%q,"result":"deleted","_shards":{"successful":1,"failed":1}}`, index, id)
		case 5:
			w.WriteHeader(404)
			fmt.Fprintf(w, `{"_index":%q,"_id":"unrelated","result":"not_found","_shards":{"successful":1,"failed":0}}`, index)
		case 6:
			w.WriteHeader(404)
			fmt.Fprintf(w, `{"error":{"type":"index_not_found_exception","index":%q},"status":404}`, index)
		default:
			w.WriteHeader(404)
			fmt.Fprint(w, `{"message":"unrelated proxy 404"}`)
		}
	}))
	queue()
	require.Zero(t, calls.Load())
	require.Error(t, retire())
	require.True(t, priorIndex.Load(), "queued local index must precede the direct delete")
	require.NoError(t, retire())
	require.NoError(t, retire())
	require.Error(t, retire())
	require.Error(t, retire())
	require.NoError(t, retire())
	require.Error(t, retire())
	require.EqualValues(t, 7, calls.Load())
}

// CheckLostBufferedDeletion runs the enqueue in a separate process that ends
// before the live writer's flush. The remote endpoint survives that process.
func CheckLostBufferedDeletion(t *testing.T, enqueue func(endpoint string)) {
	t.Helper()
	const key = "ORLU_F2_BUFFERED_DELETE_CHILD"
	if endpoint := os.Getenv(key); endpoint != "" {
		enqueue(endpoint)
		return
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1) }))
	defer server.Close()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$", "-test.count=1")
	cmd.Env = append(os.Environ(), key+"="+server.URL)
	require.NoError(t, cmd.Run())
	require.Zero(t, requests.Load())
}
