package whatsapp

import (
	"encoding/base64"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func (kc *KaruClient) eventHandler(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		// 1. Extract text and media data
		var mediaType, mediaUrl string
		var rawMsg []byte

		msgText := v.Message.GetConversation()
		if msgText == "" && v.Message.ExtendedTextMessage != nil {
			msgText = v.Message.ExtendedTextMessage.GetText()
		}

		if v.Message.GetImageMessage() != nil {
			mediaType = "image"
			if caption := v.Message.GetImageMessage().GetCaption(); caption != "" {
				msgText = caption
			}
			if thumb := v.Message.GetImageMessage().GetJPEGThumbnail(); thumb != nil {
				mediaUrl = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(thumb)
			}
		} else if v.Message.GetVideoMessage() != nil {
			mediaType = "video"
			if caption := v.Message.GetVideoMessage().GetCaption(); caption != "" {
				msgText = caption
			}
			if thumb := v.Message.GetVideoMessage().GetJPEGThumbnail(); thumb != nil {
				mediaUrl = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(thumb)
			}
		} else if v.Message.GetDocumentMessage() != nil {
			mediaType = "document"
			if title := v.Message.GetDocumentMessage().GetTitle(); title != "" {
				msgText = title
			}
		} else if v.Message.GetAudioMessage() != nil {
			mediaType = "audio"
		}

		if mediaType != "" {
			rawMsg, _ = proto.Marshal(v.Message)
		}

		if msgText == "" && mediaType == "" {
			return
		}

		msgID := v.Info.ID
		chatJID := kc.resolveJID(v.Info.Chat.String())
		senderJID := kc.resolveJID(v.Info.Sender.String())
		timestamp := v.Info.Timestamp.Unix()
		isFromMe := v.Info.IsFromMe
		chatType := getChatType(chatJID)

		// 2. Update Chat List First (to satisfy FOREIGN KEY constraint)
		unreadIncr := 0
		if !isFromMe {
			unreadIncr = 1
		}

		var exists bool
		err := kc.appDB.QueryRow("SELECT EXISTS(SELECT 1 FROM chats WHERE jid=?)", chatJID).Scan(&exists)

		displayLastMsg := msgText
		if displayLastMsg == "" && mediaType != "" {
			displayLastMsg = "📷 " + mediaType
		}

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
			kc.appDB.Exec(queryNewChat, chatJID, chatName, chatType, displayLastMsg, timestamp, unreadIncr)
		} else {
			queryUpdateChat := `UPDATE chats SET 
								last_message = ?, 
								updated_at = ?, 
								unread_count = unread_count + ? 
								WHERE jid = ?`
			_, _ = kc.appDB.Exec(queryUpdateChat, displayLastMsg, timestamp, unreadIncr, chatJID)
		}

		// 3. Save Message to 'messages' table NOW
		status := "RECEIVED"
		if isFromMe {
			status = "SENT"
		}

		queryMsg := `INSERT OR IGNORE INTO messages (id, chat_jid, sender_jid, message_text, is_from_me, status, timestamp, media_type, media_url, raw_message) 
					 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
		_, err = kc.appDB.Exec(queryMsg, msgID, chatJID, senderJID, msgText, isFromMe, status, timestamp, mediaType, mediaUrl, rawMsg)
		if err != nil {
			fmt.Printf("Failed to save message: %v\n", err)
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

	case *events.HistorySync:
		progress := v.Data.GetProgress()
		fmt.Printf("[System] History Sync Progress: %d%%\n", progress)
		runtime.EventsEmit(kc.ctx, "wa-history-sync", progress)

	case *events.Connected:
		fmt.Println("[System] WaKaru successfully connected to server!")
		runtime.EventsEmit(kc.ctx, "wa-connected", true)

		go kc.SyncContacts()
	}
}
