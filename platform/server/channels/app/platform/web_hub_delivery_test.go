// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package platform

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

// deliveryRecorderSpy collects the (marker, userID) pairs the hub hands to the recorder.
type deliveryRecorderSpy struct {
	calls []deliveryRecorderCall
}

type deliveryRecorderCall struct {
	marker *model.PostDeliveryMarker
	userID string
}

func (s *deliveryRecorderSpy) record(marker *model.PostDeliveryMarker, userID string) {
	s.calls = append(s.calls, deliveryRecorderCall{marker: marker, userID: userID})
}

// newDeliveryTestConn builds an authenticated WebConn with a send buffer of the given size,
// registered in connIndex.
func newDeliveryTestConn(t *testing.T, th *TestHelper, connIndex *hubConnectionIndex, userID string, sendBuffer int) *WebConn {
	t.Helper()

	wc := &WebConn{
		Platform: th.Service,
		Suite:    th.Suite,
		UserId:   userID,
		send:     make(chan model.WebSocketMessage, sendBuffer),
	}
	wc.SetConnectionID(model.NewId())
	wc.SetSession(&model.Session{UserId: userID})
	wc.Active.Store(true)
	wc.SetSessionExpiresAt(model.GetMillis() + 100000)
	require.NoError(t, connIndex.Add(wc))

	return wc
}

func TestHubBroadcastDelivery(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)

	marker := &model.PostDeliveryMarker{
		PostId:    model.NewId(),
		ChannelId: th.BasicChannel.Id,
		UserId:    th.BasicUser.Id,
	}

	// Addressed to the recipient directly, so ShouldSendEvent resolves without needing
	// channel membership plumbed into the index.
	newEvent := func() *model.WebSocketEvent {
		event := model.NewWebSocketEvent(model.WebsocketEventPosted, "", "", th.BasicUser2.Id, nil, "")
		event.Add("post", "{}")
		return event
	}

	t.Run("records when the event is enqueued", func(t *testing.T) {
		spy := &deliveryRecorderSpy{}
		th.Service.SetPostDeliveryRecorder(spy.record)
		t.Cleanup(func() { th.Service.SetPostDeliveryRecorder(nil) })

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser2.Id, 1)

		hub := th.Service.GetHubForUserId(th.BasicUser2.Id)
		hub.broadcastToConn(connIndex, wc, newEvent(), marker, nil, nil)

		require.Len(t, spy.calls, 1)
		require.Equal(t, marker, spy.calls[0].marker)
		require.Equal(t, th.BasicUser2.Id, spy.calls[0].userID)
		require.Len(t, wc.send, 1)
	})

	t.Run("records nothing when the connection is not registered", func(t *testing.T) {
		spy := &deliveryRecorderSpy{}
		th.Service.SetPostDeliveryRecorder(spy.record)
		t.Cleanup(func() { th.Service.SetPostDeliveryRecorder(nil) })

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser2.Id, 1)
		connIndex.Remove(wc)

		hub := th.Service.GetHubForUserId(th.BasicUser2.Id)
		hub.broadcastToConn(connIndex, wc, newEvent(), marker, nil, nil)

		require.Empty(t, spy.calls)
	})

	t.Run("records nothing when the send buffer is full", func(t *testing.T) {
		spy := &deliveryRecorderSpy{}
		th.Service.SetPostDeliveryRecorder(spy.record)
		t.Cleanup(func() { th.Service.SetPostDeliveryRecorder(nil) })

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		// A zero-capacity buffer with no reader means the send always hits the default branch.
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser2.Id, 0)

		hub := th.Service.GetHubForUserId(th.BasicUser2.Id)
		hub.broadcastToConn(connIndex, wc, newEvent(), marker, nil, nil)

		require.Empty(t, spy.calls)
	})

	t.Run("records nothing for the post's author", func(t *testing.T) {
		spy := &deliveryRecorderSpy{}
		th.Service.SetPostDeliveryRecorder(spy.record)
		t.Cleanup(func() { th.Service.SetPostDeliveryRecorder(nil) })

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		// BasicUser wrote the post the marker describes.
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser.Id, 1)

		authorEvent := model.NewWebSocketEvent(model.WebsocketEventPosted, "", "", th.BasicUser.Id, nil, "")
		authorEvent.Add("post", "{}")

		hub := th.Service.GetHubForUserId(th.BasicUser.Id)
		hub.broadcastToConn(connIndex, wc, authorEvent, marker, nil, nil)

		require.Empty(t, spy.calls, "the author's own post echo is not a delivery")
		require.Len(t, wc.send, 1, "the event still reaches the author")
	})

	t.Run("records nothing without a marker", func(t *testing.T) {
		spy := &deliveryRecorderSpy{}
		th.Service.SetPostDeliveryRecorder(spy.record)
		t.Cleanup(func() { th.Service.SetPostDeliveryRecorder(nil) })

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser2.Id, 1)

		hub := th.Service.GetHubForUserId(th.BasicUser2.Id)
		hub.broadcastToConn(connIndex, wc, newEvent(), nil, nil, nil)

		require.Empty(t, spy.calls)
		require.Len(t, wc.send, 1)
	})

	t.Run("no recorder configured is a no-op", func(t *testing.T) {
		th.Service.SetPostDeliveryRecorder(nil)

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser2.Id, 1)

		hub := th.Service.GetHubForUserId(th.BasicUser2.Id)
		require.NotPanics(t, func() {
			hub.broadcastToConn(connIndex, wc, newEvent(), marker, nil, nil)
		})
	})
}

type rejectDeliveryHook struct{}

func (rejectDeliveryHook) Process(event *HookedWebSocketEvent, _ *WebConn, _ map[string]any) error {
	event.Reject()
	return nil
}

func TestHubRejectBeforeEnqueue(t *testing.T) {
	th := Setup(t).InitBasic(t)
	marker := &model.PostDeliveryMarker{PostId: model.NewId(), UserId: th.BasicUser.Id}
	recipient := th.BasicUser2.Id
	event := model.NewWebSocketEvent(model.WebsocketEventPersistentNotificationTriggered, "", "", recipient, nil, "")
	for _, tc := range []struct {
		name string
		full bool
	}{{"empty buffer", false}, {"full buffer", true}} {
		t.Run(tc.name, func(t *testing.T) {
			spy := &deliveryRecorderSpy{}
			hub := &Hub{
				platform:       &PlatformService{postDeliveryRecorder: spy.record},
				broadcastHooks: map[string]BroadcastHook{"reject": rejectDeliveryHook{}},
			}
			index := newHubConnectionIndex(time.Second, th.Service.Store, th.Service.logger, false)
			conn := newDeliveryTestConn(t, th, index, recipient, 1)
			prior := model.NewWebSocketEvent(model.WebsocketEventPosted, "", "", recipient, nil, "")
			if tc.full {
				conn.send <- prior
			}
			initial := len(conn.send)
			hub.broadcastToConn(index, conn, event, marker, []string{"reject"}, []map[string]any{nil})
			require.Len(t, conn.send, initial)
			require.True(t, index.Has(conn), "a rejected frame must not disconnect the recipient")
			require.Empty(t, spy.calls)
			require.False(t, event.IsRejected(), "other recipients keep their own delivery decision")
			if tc.full {
				require.Same(t, prior, <-conn.send)
			}
			hub.broadcastToConn(index, conn, prior, marker, nil, nil)
			require.Len(t, conn.send, 1)
			require.Same(t, prior, <-conn.send)
			require.Len(t, spy.calls, 1)
		})
	}
}
