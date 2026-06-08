package whatsapp

import (
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (kc *KaruClient) SyncContacts() {
	fmt.Println("[System] Starting background contact sync...")

	// Get all contacts from whatsmeow internal store
	contacts, err := kc.client.Store.Contacts.GetAllContacts(kc.ctx)

	if err != nil {
		fmt.Printf("[Error] Failed to get contacts: %v\n", err)
		return
	}

	for jid, info := range contacts {
		name := info.FullName
		if name == "" {
			name = info.PushName
		}

		if name != "" {
			jidStr := jid.String()
			// 1. Update contacts table
			kc.appDB.Exec("INSERT OR REPLACE INTO contacts (jid, name) VALUES (?, ?)", jidStr, name)

			// 2. Update chats table
			kc.appDB.Exec("UPDATE chats SET name = ? WHERE jid = ? AND (name = jid OR name = 'Group Chat')", name, jidStr)
		}
	}

	fmt.Println("[System] Contact sync complete!")
	// Notify Svelte to refresh sidebar
	runtime.EventsEmit(kc.ctx, "sidebar-updated", true)
}
