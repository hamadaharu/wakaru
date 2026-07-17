<script lang="ts">
  import { Search, MoreVertical, Smile, Plus, Mic, Download, Loader2 } from 'lucide-svelte';
  import { DownloadMedia, GetLocalFileBase64 } from "../../wailsjs/go/whatsapp/KaruClient.js";

  export let activeChat: string | null = null;
  export let activeChatType: string = 'personal';
  export let chatList: any[] = [];
  export let chatMessages: any[] = [];
  export let isLoadingChat: boolean = false;
  export let isSending: boolean = false;
  export let handleSend: (text: string) => void;

  let localInputText = "";
  let downloadingMsgs: Record<string, boolean> = {};

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      submitMessage();
    }
  }

  function submitMessage() {
    if (localInputText.trim() === "" || isSending) return;
    handleSend(localInputText);
    localInputText = "";
  }

  async function handleMediaClick(msg: any) {
    if (msg.media_path || downloadingMsgs[msg.id]) return;
    
    downloadingMsgs[msg.id] = true;
    try {
      const path = await DownloadMedia(msg.id);
      if (path.startsWith("ERROR")) {
        alert(path);
      } else {
        msg.media_path = path;
        chatMessages = [...chatMessages]; // trigger reactivity
      }
    } catch (err) {
      console.error(err);
    } finally {
      downloadingMsgs[msg.id] = false;
    }
  }
</script>

<section class="flex flex-col flex-1 bg-[#0b141a]">
  {#if !activeChat}
    <div class="flex flex-col items-center justify-center h-full text-[#8696a0] border-b-8 border-[#00a884]">
      <h2 class="text-3xl font-light mb-4">WaKaru for Web</h2>
      <p class="text-sm">Send and receive messages quickly and efficiently.</p>
    </div>
  {:else}
    <!-- Chat Header -->
    <div class="flex items-center px-4 h-16 bg-[#202c33] border-b border-[#222d34] z-20">
      <div class="w-10 h-10 bg-[#cbd5e1] rounded-full mr-3 flex items-center justify-center text-[#111b21] font-bold">
        {chatList.find(c => c.jid === activeChat)?.name?.charAt(0).toUpperCase() || '?'}
      </div>
      <div class="flex-1">
        <h2 class="text-[#e9edef] font-semibold">{chatList.find(c => c.jid === activeChat)?.name || activeChat}</h2>
      </div>
      <div class="flex gap-5 text-[#aebac1]">
        <button><Search size={20} /></button>
        <button><MoreVertical size={20} /></button>
      </div>
    </div>

    <!-- Messages Area -->
    <div class="relative flex-1 flex flex-col overflow-hidden bg-[#0b141a]">
      <!-- Messages Container -->
      <div class="messages-container flex-1 overflow-y-auto p-4 flex flex-col gap-1.5 z-10 relative will-change-transform contain-content">
        {#if isLoadingChat}
          <div class="flex justify-center my-4"><span class="bg-[#202c33] text-[#8696a0] text-xs px-3 py-1 rounded-full shadow">Loading chat...</span></div>
        {/if}

        {#each chatMessages as msg (msg.id)}
          <div class="flex flex-col max-w-[65%] {msg.is_from_me ? 'self-end' : 'self-start'}">
            {#if !msg.is_from_me && activeChatType === 'group'}
              <span class="text-[11px] text-green-400 font-semibold mb-0.5 ml-2">{msg.sender}</span>
            {/if}
            
            <div class="p-1.5 rounded-lg relative {msg.is_from_me ? 'bg-[#005c4b] rounded-tr-none' : 'bg-[#202c33] rounded-tl-none'}">
              
              <!-- MEDIA HANDLING -->
              {#if msg.media_type === 'image' || msg.media_type === 'video'}
                <!-- svelte-ignore a11y-click-events-have-key-events -->
                <!-- svelte-ignore a11y-no-static-element-interactions -->
                <div class="relative w-[280px] h-[280px] rounded-md overflow-hidden mb-1 bg-[#111b21] cursor-pointer" on:click={() => handleMediaClick(msg)}>
                  {#if msg.media_path}
                    {#if msg.media_type === 'image'}
                      {#await GetLocalFileBase64(msg.media_path)}
                        <img src={msg.media_url} alt="Thumbnail" class="w-full h-full object-cover blur-sm" />
                      {:then b64}
                        {#if b64}
                          <img src={"data:image/jpeg;base64," + b64} alt="Full Image" class="w-full h-full object-cover" />
                        {:else}
                          <div class="w-full h-full flex items-center justify-center text-[#8696a0] text-xs">File Missing</div>
                        {/if}
                      {/await}
                    {:else}
                      <div class="w-full h-full flex items-center justify-center relative">
                        <img src={msg.media_url} alt="Thumbnail" class="w-full h-full object-cover blur-sm" />
                        <div class="absolute bg-black/60 rounded-full px-4 py-2 text-white text-xs">Video Saved</div>
                      </div>
                    {/if}
                  {:else}
                    <img src={msg.media_url} alt="Thumbnail" class="w-full h-full object-cover blur-md scale-110" />
                    <div class="absolute inset-0 flex items-center justify-center bg-black/30 hover:bg-black/10 transition-colors">
                      <div class="bg-black/60 rounded-full p-4 text-white shadow-lg">
                        {#if downloadingMsgs[msg.id]}
                           <Loader2 class="animate-spin text-[#00a884]" size={28} />
                        {:else}
                           <Download size={28} />
                        {/if}
                      </div>
                    </div>
                  {/if}
                </div>
              {:else if msg.media_type === 'document' || msg.media_type === 'audio'}
                <!-- svelte-ignore a11y-click-events-have-key-events -->
                <!-- svelte-ignore a11y-no-static-element-interactions -->
                <div class="flex items-center gap-3 p-2 bg-[#111b21]/50 rounded-md mb-1 cursor-pointer" on:click={() => handleMediaClick(msg)}>
                  <div class="bg-[#202c33] p-3 rounded-full text-[#8696a0]">
                    {#if downloadingMsgs[msg.id]}
                      <Loader2 class="animate-spin text-[#00a884]" size={20} />
                    {:else if msg.media_path}
                      <span class="text-xs font-bold text-[#00a884]">✓</span>
                    {:else}
                      <Download size={20} />
                    {/if}
                  </div>
                  <div class="flex-1 min-w-0 text-sm">
                     <p class="truncate text-[#e9edef] font-semibold">{msg.media_type === 'audio' ? 'Audio Message' : 'Document'}</p>
                     <p class="text-xs text-[#8696a0] truncate">{msg.media_path ? 'Saved' : 'Click to download'}</p>
                  </div>
                </div>
              {/if}

              <!-- MESSAGE TEXT -->
              {#if msg.message}
                <p class="text-sm text-[#e10edef] whitespace-pre-wrap break-words px-1 pb-2">
                  {msg.message}
                  <span class="inline-block w-[68px] h-3"></span> 
                </p>
              {:else}
                <div class="h-4 w-[68px]"></div>
              {/if}
              
              <!-- METADATA -->
              <div class="absolute bottom-1 right-2 flex items-center gap-1">
                <span class="text-[10px] text-[#8696a0]">
                  {new Date(msg.timestamp * 1000).toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'})}
                </span>
                {#if msg.is_from_me}
                  <span class="text-xs {msg.status === 'READ' ? 'text-[#53bdeb]' : 'text-[#8696a0]'}">
                    ✓✓
                  </span>
                {/if}
              </div>
            </div>
          </div>
        {/each}
      </div>
    </div>

    <!-- Input Area -->
    <div class="flex items-center px-4 h-16 bg-[#202c33] gap-4 z-20 relative">
      <button class="text-[#aebac1] hover:text-[#d1d7db]"><Smile size={24} /></button>
      <button class="text-[#aebac1] hover:text-[#d1d7db]"><Plus size={24} /></button>
      <div class="flex-1 bg-[#2a3942] rounded-lg flex items-center">
        <input 
          type="text" 
          placeholder="Type a message" 
          class="w-full bg-transparent outline-none text-[#e9edef] px-4 py-2.5" 
          bind:value={localInputText}
          on:keydown={handleKeydown}
          disabled={isSending}
        />
      </div>
      {#if localInputText.trim() !== ""}
        <button class="text-[#aebac1] hover:text-[#d1d7db] transition-colors" on:click={submitMessage} disabled={isSending}>
          <svg viewBox="0 0 24 24" width="24" height="24" fill="currentColor"><path d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z"></path></svg>
        </button>
      {:else}
        <button class="text-[#aebac1] hover:text-[#d1d7db]"><Mic size={24} /></button>
      {/if}
    </div>
  {/if}
</section>

<style>
  /* Hardware acceleration for smooth scrolling */
  .messages-container {
    transform: translateZ(0);
    backface-visibility: hidden;
  }

  /* Thin and elegant scrollbar */
  ::-webkit-scrollbar {
    width: 6px;
  }
  ::-webkit-scrollbar-track {
    background: transparent;
  }
  ::-webkit-scrollbar-thumb {
    background: #374045;
    border-radius: 10px;
  }
  ::-webkit-scrollbar-thumb:hover {
    background: #555;
  }
</style>
