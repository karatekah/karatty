package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/karatekah/karatty/pkg/client"
	"github.com/karatekah/karatty/pkg/protocol"
)

type navigationBackend struct {
	client.Backend
	rooms    []protocol.Conversation
	listErr  error
	streamID string
	sentTo   string
	sentBody string
}

func (b *navigationBackend) List(context.Context) ([]protocol.Conversation, error) {
	return b.rooms, b.listErr
}

func (b *navigationBackend) Stream(_ context.Context, id string, _ int64) <-chan client.Event {
	b.streamID = id
	return nil
}

func (b *navigationBackend) Send(_ context.Context, id string, in protocol.Send) (protocol.Message, error) {
	b.sentTo, b.sentBody = id, in.Body
	return protocol.Message{Seq: 1}, nil
}

func (b *navigationBackend) Direct(_ context.Context, name string) (protocol.Conversation, error) {
	for _, room := range b.rooms {
		if room.Name == name {
			return room, nil
		}
	}
	return protocol.Conversation{Name: name, Pending: true}, nil
}

func TestDraftsStayWithTheirConversation(t *testing.T) {
	alice := protocol.Conversation{ID: "a", Name: "alice"}
	bob := protocol.Conversation{ID: "b", Name: "bob"}
	b := &navigationBackend{rooms: []protocol.Conversation{alice, bob}}
	m := New(t.Context(), b)
	m.Update(listed{rooms: b.rooms})
	tab := tea.KeyPressMsg{Code: tea.KeyTab}

	m.input.SetValue("para Alice")
	m.input.SetCursor(4)
	m.Update(tab)
	if b.streamID != bob.ID || m.input.Value() != "" {
		t.Fatal("switching to Bob carried over Alice's draft")
	}
	m.input.SetValue("para Bob")
	m.Update(tab)
	if b.streamID != alice.ID || m.input.Value() != "para Alice" || m.input.Position() != 4 {
		t.Fatal("returning to Alice did not restore her draft")
	}

	_, send := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if send == nil {
		t.Fatal("Enter did not send the restored draft")
	}
	m.Update(send())
	if b.sentTo != alice.ID || b.sentBody != "para Alice" {
		t.Fatalf("sent %q to %q", b.sentBody, b.sentTo)
	}
	m.Update(tab)
	if m.input.Value() != "para Bob" {
		t.Fatal("sending Alice's draft changed Bob's draft")
	}
	m.Update(tab)
	if m.input.Value() != "" {
		t.Fatal("confirmed draft reappeared")
	}
}

func TestReloadKeepsRecipientAcrossListChanges(t *testing.T) {
	alice := protocol.Conversation{ID: "a", Name: "alice"}
	bob := protocol.Conversation{ID: "b", Name: "bob"}
	carol := protocol.Conversation{ID: "c", Name: "carol"}
	b := &navigationBackend{rooms: []protocol.Conversation{alice, bob}}
	m := New(t.Context(), b)
	m.Update(listed{rooms: b.rooms})
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m.input.SetValue("para Bob")
	reload := tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl}
	_, refresh := m.Update(reload)
	if refresh == nil {
		t.Fatal("Ctrl+L did not request the conversation list")
	}
	if _, duplicate := m.Update(reload); duplicate != nil {
		t.Fatal("started overlapping reloads")
	}
	if _, send := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); send != nil {
		t.Fatal("started a send while the recipient list was refreshing")
	}
	m.Update(tea.KeyPressMsg{Code: '!', Text: "!"})
	b.rooms = []protocol.Conversation{carol, alice, bob}
	m.Update(refresh())
	if b.streamID != bob.ID || m.input.Value() != "para Bob!" {
		t.Fatal("reordering the list changed the recipient or draft")
	}

	b.listErr = errors.New("connection lost")
	_, refresh = m.Update(reload)
	m.Update(refresh())
	if b.streamID != bob.ID || m.input.Value() != "para Bob!" {
		t.Fatal("failed reload changed the recipient or draft")
	}
	b.listErr = nil
	b.rooms = []protocol.Conversation{carol}
	_, refresh = m.Update(reload)
	m.Update(refresh())
	if b.streamID != carol.ID || m.input.Value() != "" {
		t.Fatal("a removed conversation's draft appeared in the fallback conversation")
	}
	m.input.SetValue("para Carol")
	b.rooms = nil
	_, refresh = m.Update(reload)
	m.Update(refresh())
	if m.input.Value() != "" || len(m.rooms) != 0 {
		t.Fatal("lost access to all rooms but the previous draft is still displayed")
	}
}

func TestClipboardResultOnlyAppliesInRequestingChat(t *testing.T) {
	m := New(t.Context(), &navigationBackend{})
	m.Update(listed{rooms: []protocol.Conversation{{ID: "a"}, {ID: "b"}}})
	paste := clipboardResult{roomID: "a", msg: tea.PasteMsg{Content: "para Alice"}}
	m.Update(paste)
	if m.input.Value() != "para Alice" {
		t.Fatal("clipboard result for the active conversation was lost")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m.Update(paste)
	if m.input.Value() != "" {
		t.Fatal("clipboard result from Alice's chat appeared in Bob's draft")
	}
}

func TestAcceptedDirectOpensReturnedConversation(t *testing.T) {
	b := &navigationBackend{rooms: []protocol.Conversation{{ID: "a", Name: "alice"}, {ID: "b", Name: "bob"}}}
	m := New(t.Context(), b)
	m.Update(listed{rooms: b.rooms})
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m.input.SetValue("/direct bob")
	_, direct := m.Update(enter)
	_, refresh := m.Update(direct())
	m.Update(refresh())
	if b.streamID != "b" {
		t.Fatalf("/direct bob opened %q", b.streamID)
	}
	m.input.SetValue("/direct carol")
	_, direct = m.Update(enter)
	if _, refresh = m.Update(direct()); refresh != nil || b.streamID != "b" {
		t.Fatal("a pending request switched conversations")
	}
}

func TestSelectedRecipientFitsNarrowHeader(t *testing.T) {
	m := New(t.Context(), &navigationBackend{})
	m.Update(listed{rooms: []protocol.Conversation{{ID: "a", Name: "first-contact"}, {ID: "b", Name: "bob"}}})
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m.Update(tea.WindowSizeMsg{Width: 12, Height: 18})
	header := strings.Split(m.View().Content, "\n")[1]
	if !strings.Contains(header, "[bob]") || ansi.StringWidth(header) > 12 {
		t.Fatalf("active conversation not visible at 12 columns: %q", header)
	}
}
