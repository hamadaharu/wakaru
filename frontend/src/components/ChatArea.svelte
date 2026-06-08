<script lang="ts">
  import { Search, MoreVertical, Smile, Plus, Mic } from 'lucide-svelte';

  export let activeChat: string | null = null;
  export let activeChatType: string = 'personal';
  export let chatList: any[] = [];
  export let chatMessages: any[] = [];
  export let isLoadingChat: boolean = false;
  export let inputText: string = "";
  export let isSending: boolean = false;
  export let handleSend: () => void;

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      handleSend();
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
    <div class="flex items-center px-4 h-16 bg-[#202c33] border-b border-[#222d34]">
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

    <!-- Messages Container -->
    <div class="messages-container flex-1 overflow-y-auto p-4 flex flex-col gap-1.5 custom-bg">
      {#if isLoadingChat}
        <div class="flex justify-center my-4"><span class="bg-[#202c33] text-[#8696a0] text-xs px-3 py-1 rounded-full shadow">Loading chat...</span></div>
      {/if}

      {#each chatMessages as msg (msg.id)}
        <div class="flex flex-col max-w-[65%] shadow-sm {msg.is_from_me ? 'self-end' : 'self-start'}">
          {#if !msg.is_from_me && activeChatType === 'group'}
            <span class="text-[11px] text-green-400 font-semibold mb-0.5 ml-2">{msg.sender}</span>
          {/if}
          
          <div class="p-2 rounded-lg relative {msg.is_from_me ? 'bg-[#005c4b] rounded-tr-none' : 'bg-[#202c33] rounded-tl-none'}">
            <p class="text-sm text-[#e10edef] whitespace-pre-wrap break-words pr-2">
              {msg.message}
              <span class="inline-block w-[72px] h-3"></span> 
            </p>
            
            <!-- Message Meta (Time & Status) at the bottom right corner -->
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

    <!-- Input Area -->
    <div class="flex items-center px-4 h-16 bg-[#202c33] gap-4">
      <button class="text-[#aebac1] hover:text-[#d1d7db]"><Smile size={24} /></button>
      <button class="text-[#aebac1] hover:text-[#d1d7db]"><Plus size={24} /></button>
      <div class="flex-1 bg-[#2a3942] rounded-lg flex items-center">
        <input 
          type="text" 
          placeholder="Type a message" 
          class="w-full bg-transparent outline-none text-[#e9edef] px-4 py-2.5" 
          bind:value={inputText}
          on:keydown={handleKeydown}
          disabled={isSending}
        />
      </div>
      {#if inputText.trim() !== ""}
        <button class="text-[#aebac1] hover:text-[#d1d7db] transition-colors" on:click={handleSend} disabled={isSending}>
          <svg viewBox="0 0 24 24" width="24" height="24" fill="currentColor"><path d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z"></path></svg>
        </button>
      {:else}
        <button class="text-[#aebac1] hover:text-[#d1d7db]"><Mic size={24} /></button>
      {/if}
    </div>
  {/if}
</section>

<style>
  /* WhatsApp-like pattern background */
  .custom-bg {
    background-color: #0b141a;
    background-image: url("data:image/svg+xml,%3Csvg width='40' height='40' viewBox='0 0 40 40' xmlns='http://www.w3.org/2000/svg'%3E%3Cpath d='M20 20.5V18H0v-2h20v-2H0v-2h20v-2H0V8h20V6H0V4h20V2H0V0h22v20h2V0h2v20h2V0h2v20h2V0h2v20h2V0h2v20h2v2H20v-1.5zM0 20h2v20H0V20zm4 0h2v20H4V20zm4 0h2v20H8V20zm4 0h2v20h-2V20zm4 0h2v20h-2V20zm4 4h20v2H20v-2zm0 4h20v2H20v-2zm0 4h20v2H20v-2zm0 4h20v2H20v-2z' fill='%23111b21' fill-opacity='0.4' fill-rule='evenodd'/%3E%3C/svg%3E");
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
