package whatsapp

import (
	"context"
	"fmt"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

type ChatItem struct {
	JID         string `json:"jid"`
	Name        string `json:"name"`
	ChatType    string `json:"chat_type"`
	LastMessage string `json:"last_message"`
	UnreadCount int    `json:"unread_count"`
	UpdatedAt   int64  `json:"updated_at"`
}

type MessageItem struct {
	ID        string `json:"id"`
	Message   string `json:"message"`
	Sender    string `json:"sender"`
	IsFromMe  bool   `json:"is_from_me"`
	Status    string `json:"status"`
	Timestamp int64  `json:"timestamp"`
}

func (kc *KaruClient) GetChats() []ChatItem {
	var chats []ChatItem

	// Fetch data from SQLite, ordered by most recent
	rows, err := kc.appDB.Query("SELECT jid, name, chat_type, last_message, unread_count, updated_at FROM chats ORDER BY updated_at DESC")
	if err != nil {
		fmt.Printf("Failed to get chats list: %v\n", err)
		return chats
	}
	defer rows.Close()

	for rows.Next() {
		var c ChatItem
		err := rows.Scan(&c.JID, &c.Name, &c.ChatType, &c.LastMessage, &c.UnreadCount, &c.UpdatedAt)
		if err == nil {
			chats = append(chats, c)
		}
	}

	return chats
}

func (kc *KaruClient) GetMessages(chatJID string) []MessageItem {
	var messages []MessageItem

	fmt.Printf("[Debug] Fetching messages for JID: %s\n", chatJID)

	query := `
		SELECT id, message_text, sender_jid, is_from_me, status, timestamp 
		FROM (
			SELECT id, message_text, sender_jid, is_from_me, status, timestamp 
			FROM messages 
			WHERE chat_jid = ? 
			ORDER BY timestamp DESC 
			LIMIT 50
		) 
		ORDER BY timestamp ASC
	`

	rows, err := kc.appDB.Query(query, chatJID)
	if err != nil {
		fmt.Printf("Failed to fetch messages: %v\n", err)
		return messages
	}
	defer rows.Close()

	for rows.Next() {
		var m MessageItem
		err := rows.Scan(&m.ID, &m.Message, &m.Sender, &m.IsFromMe, &m.Status, &m.Timestamp)
		if err == nil {
			messages = append(messages, m)
		}
	}

	// Reset unread_count to 0 because the chat has been opened
	_, err = kc.appDB.Exec("UPDATE chats SET unread_count = 0 WHERE jid = ?", chatJID)
	if err != nil {
		fmt.Printf("[Error] Failed to reset unread count: %v\n", err)
	}

	fmt.Printf("[Debug] Successfully fetched %d messages\n", len(messages))

	return messages
}

func (kc *KaruClient) SendMessage(chatJID string, messageText string) string {
	if kc.client == nil || !kc.client.IsConnected() {
		return "ERROR: WaKaru is not connected to WhatsApp!"
	}

	// 1. Parse destination JID
	parsedJID, err := types.ParseJID(chatJID)
	if err != nil {
		return "ERROR: Invalid JID"
	}

	// 2. Assemble Text Message
	msg := &waE2E.Message{
		Conversation: proto.String(messageText),
	}

	// 3. Execute Send via whatsmeow
	resp, err := kc.client.SendMessage(context.Background(), parsedJID, msg)
	if err != nil {
		fmt.Printf("[Error] Failed to send message: %v\n", err)
		return "ERROR: Failed to send message."
	}

	// 4. Save Directly to Our Database
	timestamp := resp.Timestamp.Unix()
	senderJID := kc.resolveJID(kc.client.Store.ID.String())

	queryMsg := `INSERT OR IGNORE INTO messages (id, chat_jid, sender_jid, message_text, is_from_me, status, timestamp) 
				 VALUES (?, ?, ?, ?, ?, ?, ?)`
	kc.appDB.Exec(queryMsg, resp.ID, chatJID, senderJID, messageText, true, "SENT", timestamp)

	// Update last chat in Sidebar
	queryUpdateChat := `UPDATE chats SET last_message = ?, updated_at = ? WHERE jid = ?`
	kc.appDB.Exec(queryUpdateChat, messageText, timestamp, chatJID)

	return "OK"
}
