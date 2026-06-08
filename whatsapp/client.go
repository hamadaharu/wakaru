package whatsapp

import (
	"context"
	"database/sql"
	os_runtime "runtime"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

type KaruClient struct {
	ctx    context.Context
	client *whatsmeow.Client
	appDB  *sql.DB
}

func NewKaruClient() *KaruClient {
	db := InitAppDB()

	return &KaruClient{
		appDB: db,
	}
}

func (kc *KaruClient) Startup(ctx context.Context) {
	kc.ctx = ctx
}

func (kc *KaruClient) resolveJID(jidStr string) string {
	parsedJid, err := types.ParseJID(jidStr)
	if err != nil {
		return jidStr // Fallback if parsing fails
	}

	// If this is @lid (HiddenUserServer), convert to phone number
	if parsedJid.Server == types.HiddenUserServer {
		pnJid, _ := kc.client.Store.LIDs.GetPNForLID(context.TODO(), parsedJid)
		if !pnJid.IsEmpty() {
			return pnJid.String()
		}
	}
	return jidStr
}

func getOSName() string {
	switch os_runtime.GOOS {
	case "linux":
		return "Linux"
	case "darwin":
		return "Mac OS"
	case "windows":
		return "Windows"
	default:
		return "Linux"
	}
}

func getChatType(jid string) string {
	if strings.HasSuffix(jid, "@g.us") {
		return "group"
	} else if strings.HasSuffix(jid, "@newsletter") {
		return "channel"
	} else if strings.HasSuffix(jid, "@lid") || strings.HasSuffix(jid, "@s.whatsapp.net") {
		return "personal"
	}
	return "unknown"
}
