<script lang="ts">
  import { ConnectWA, GetChats, GetMessages, SendMessage } from "../wailsjs/go/whatsapp/KaruClient.js";
  import { EventsOn } from "../wailsjs/runtime/runtime.js";
  import { onMount, tick } from "svelte";

  import NavSidebar from "./components/NavSidebar.svelte";
  import ChatList from "./components/ChatList.svelte";
  import ChatArea from "./components/ChatArea.svelte";
  import Splash from "./components/Splash.svelte";
  import Login from "./components/Login.svelte";

  // App State
  let currentScreen: "splash" | "login" | "chat" = "splash";
  let statusText = "Initializing...";
  let qrString = "";

  let chatList: any[] = [];
  let activeChat: string | null = null;
  let activeChatType: string = 'personal';
  let chatMessages: any[] = [];
  let isLoadingChat = false;
  
  let isSyncing = false;
  let syncProgress = 0;

  // Input State
  let isSending = false;

  onMount(async () => {
    EventsOn("wa-qr", (qr) => {
      qrString = qr;
      currentScreen = "login";
    });

    EventsOn("wa-connected", () => {
      statusText = "Connected! 🚀";
      currentScreen = "chat";
      loadSidebar(); 
    });

    EventsOn("wa-history-sync", (progress) => {
      isSyncing = true;
      syncProgress = progress;
      if (progress >= 100) {
        setTimeout(() => {
          isSyncing = false;
          loadSidebar();
        }, 1500);
      }
    });

    EventsOn("wa-logout", () => {
      window.location.reload();
    });

    EventsOn("wa-message", (data) => {
      if (data.chatId === activeChat) {
        refreshActiveChat();
      } else {
        loadSidebar(); 
      }
    });

    EventsOn("sidebar-updated", () => {
      loadSidebar();
    });

    startConnection();
  });

  async function startConnection() {
    statusText = "Connecting to WhatsApp... ⏳";
    setTimeout(async () => {
      const response = await ConnectWA(); 
      if (response === "You are already connected!") {
        currentScreen = "chat";
        loadSidebar();
      } else if (response !== "Connection process is running in the background...") {
        statusText = response;
      }
    }, 500);
  }

  async function loadSidebar() {
    chatList = await GetChats();
  }

  // Scroll balancer function
  function isUserAtBottom() {
    const container = document.querySelector('.messages-container');
    if (!container) return true;
    return container.scrollHeight - container.scrollTop - container.clientHeight < 100;
  }

  async function refreshActiveChat() {
    if (!activeChat) return;
    const atBottom = isUserAtBottom(); 
    chatMessages = await GetMessages(activeChat);

    await tick();
    
    if (atBottom) {
      scrollToBottom();
    }
  }

  async function selectChat(jid: string, type: string) {
    if (isLoadingChat) return;
    
    activeChat = jid;
    activeChatType = type;
    isLoadingChat = true;
    chatMessages = []; 

    await refreshActiveChat();
    await loadSidebar(); 
    
    isLoadingChat = false;
  }

  function scrollToBottom() {
    const container = document.querySelector('.messages-container');
    if (container) {
      container.scrollTop = container.scrollHeight;
    }
  }

  async function handleSend(textToSend: string) {
    if (!textToSend.trim() || !activeChat || isSending) return;

    isSending = true;

    try {
      const result = await SendMessage(activeChat, textToSend);
      if (result === "OK") {
        await refreshActiveChat();
        await loadSidebar();
      } else {
        alert("Failed to send: " + result);
      }
    } catch (err) {
      console.error(err);
    } finally {
      isSending = false;
    }
  }
</script>

{#if currentScreen === "splash"}
  <Splash {statusText} />
{:else if currentScreen === "login"}
  <Login {qrString} />
{:else}
  <main class="flex h-screen w-screen bg-[#111b21] text-[#d1d7db] overflow-hidden font-sans">
    <NavSidebar />
    <ChatList 
      {chatList} 
      {statusText} 
      {activeChat} 
      {selectChat} 
      {isSyncing}
      {syncProgress}
    />
    <ChatArea 
      {activeChat}
      {activeChatType}
      {chatList}
      {chatMessages}
      {isLoadingChat}
      {isSending}
      {handleSend}
    />
  </main>
{/if}
