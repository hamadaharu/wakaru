package whatsapp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mdp/qrterminal/v3"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

func (kc *KaruClient) ConnectWA() string {
	if kc.client != nil && kc.client.IsConnected() {
		return "You are already connected!"
	}

	dbLog := waLog.Stdout("Database", "WARN", true)
	dbPath := filepath.Join(getWakaruDir(), "wakaru_session.db")
	dbURI := fmt.Sprintf("file:%s?_foreign_keys=on&_journal_mode=WAL", dbPath)

	container, err := sqlstore.New(kc.ctx, "sqlite3", dbURI, dbLog)
	if err != nil {
		return fmt.Sprintf("Failed to create database: %v", err)
	}

	// 2. Get device data from database
	deviceStore, err := container.GetFirstDevice(kc.ctx)
	if err != nil {
		panic(err)
	}

	store.DeviceProps.PlatformType = waCompanionReg.DeviceProps_CHROME.Enum()
	store.DeviceProps.Os = proto.String(getOSName())

	// 3. Initiate Whatsmeow Client
	clientLog := waLog.Stdout("KaruClient", "WARN", true)
	kc.client = whatsmeow.NewClient(deviceStore, clientLog)

	kc.client.AddEventHandler(kc.eventHandler)

	// 4. Login Logic
	if kc.client.Store.ID == nil {
		// If never logged in, request QR Code
		qrChan, _ := kc.client.GetQRChannel(context.Background())
		err = kc.client.Connect()
		if err != nil {
			return fmt.Sprintf("Failed to connect: %v", err)
		}

		// Catch events from QR channel
		for evt := range qrChan {
			if evt.Event == "code" {
				// Render QR Code to Terminal
				qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
				fmt.Println("\n[!] Please scan the QR code above!")
				// Send QR code string to Svelte frontend
				runtime.EventsEmit(kc.ctx, "wa-qr", evt.Code)
			} else {
				fmt.Println("Login event:", evt.Event)
			}
		}
	} else {
		// If session exists in database, connect directly
		err = kc.client.Connect()
		if err != nil {
			return fmt.Sprintf("Failed to reconnect: %v", err)
		}
		fmt.Println("[!] You are logged in, welcome back to WaKaru!")
	}

	return "Connection process is running in the background..."
}

func (kc *KaruClient) LogoutWA() string {
	if kc.client == nil {
		return "ERROR: Client not initialized"
	}

	err := kc.client.Logout(kc.ctx)
	if err != nil {
		return fmt.Sprintf("Logout failed: %v", err)
	}

	kc.client.Disconnect()

	// Clean up application data so the next login starts fresh
	if kc.appDB != nil {
		kc.appDB.Exec("DELETE FROM messages; DELETE FROM chat_categories; DELETE FROM chats; DELETE FROM categories; DELETE FROM contacts;")
	}

	// Notify frontend
	runtime.EventsEmit(kc.ctx, "wa-logout", true)

	return "OK"
}
