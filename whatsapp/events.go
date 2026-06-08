package whatsapp

import (
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func (kc *KaruClient) eventHandler(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		// 1. Extract text data
		msgText := v.Message.GetConversation()
		if msgText == "" && v.Message.ExtendedTextMessage != nil {
			msgText = v.Message.ExtendedTextMessage.GetText()
		}
		
		if msgText == "" {
			return
		}

		msgID := v.Info.ID
		chatJID := kc.resolveJID(v.Info.Chat.String())
		senderJID := kc.resolveJID(v.Info.Sender.String())
		timestamp := v.Info.Timestamp.Unix()
		isFromMe := v.Info.IsFromMe
		chatType := getChatType(chatJID)

		// 2. Save Message to 'messages' table
		status := "RECEIVED"
		if isFromMe {
			status = "SENT"
		}

		queryMsg := `INSERT OR IGNORE INTO messages (id, chat_jid, sender_jid, message_text, is_from_me, status, timestamp) 
					 VALUES (?, ?, ?, ?, ?, ?, ?)`
		_, err := kc.appDB.Exec(queryMsg, msgID, chatJID, senderJID, msgText, isFromMe, status, timestamp)
		if err != nil {
			fmt.Printf("Failed to save message: %v\n", err)
		}

		// 3. Update Chat List
		unreadIncr := 0
		if !isFromMe {
			unreadIncr = 1
		}

		var exists bool
		err = kc.appDB.QueryRow("SELECT EXISTS(SELECT 1 FROM chats WHERE jid=?)", chatJID).Scan(&exists)

		if !exists {
			chatName := chatJID

			switch chatType {
			case "group":
				parsedGroupJid, errParse := types.ParseJID(chatJID)

				if errParse == nil {
					groupInfo, err := kc.client.Store.Contacts.GetContact(kc.ctx, parsedGroupJid)
					if err == nil && groupInfo.FullName != "" {
						chatName = groupInfo.FullName
					} else {
						chatName = "Group Chat"
					}
				} else {
					chatName = "Group Chat"
				}

			case "personal":
				if !isFromMe && v.Info.PushName != "" {
					chatName = v.Info.PushName
				}
			}

			queryNewChat := `INSERT INTO chats (jid, name, chat_type, last_message, updated_at, unread_count) 
							 VALUES (?, ?, ?, ?, ?, ?)`
			kc.appDB.Exec(queryNewChat, chatJID, chatName, chatType, msgText, timestamp, unreadIncr)
		} else {
			queryUpdateChat := `UPDATE chats SET 
								last_message = ?, 
								updated_at = ?, 
								unread_count = unread_count + ? 
								WHERE jid = ?`
			_, _ = kc.appDB.Exec(queryUpdateChat, msgText, timestamp, unreadIncr, chatJID)
		}

		// Send to Svelte
		senderName := v.Info.PushName
		if isFromMe || senderName == "" {
			senderName = senderJID
		}

		runtime.EventsEmit(kc.ctx, "wa-message", map[string]interface{}{
			"sender":  senderName,
			"message": msgText,
			"chatId":  chatJID,
		})

	case *events.Receipt:
		fmt.Printf("[Info] New read receipt from: %v\n", v.Sender)

	case *events.Presence:
		if v.Unavailable {
			fmt.Printf("[Status] %s is offline\n", v.From)
		} else {
			fmt.Printf("[Status] %s is online/typing...\n", v.From)
		}

	case *events.Connected:
		fmt.Println("[System] WaKaru successfully connected to server!")
		runtime.EventsEmit(kc.ctx, "wa-connected", true)

		go kc.SyncContacts()
	}
}
