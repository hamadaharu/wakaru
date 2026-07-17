<script lang="ts">
  import { Plus, MoreVertical, Search } from 'lucide-svelte';
  
  export let chatList: any[] = [];
  export let statusText: string = "";
  export let activeChat: string | null = null;
  export let selectChat: (jid: string, type: string) => void;
  
  export let isSyncing: boolean = false;
  export let syncProgress: number = 0;
</script>

<section class="flex flex-col w-[400px] bg-[#111b21] border-r border-[#222d34] flex-shrink-0">
  <div class="flex items-center justify-between px-4 h-16">
    <h1 class="text-xl font-bold text-[#e9edef]">Chats</h1>
    <div class="flex gap-4 text-[#aebac1]">
      <button><Plus size={20} /></button>
      <button><MoreVertical size={20} /></button>
    </div>
  </div>

  <div class="px-3 pb-2">
    <div class="bg-[#202c33] flex items-center px-3 py-1.5 rounded-lg">
      <span class="text-[#aebac1] mr-3"><Search size={16} /></span>
      <input type="text" placeholder="Search" class="bg-transparent w-full outline-none text-sm text-[#d1d7db] placeholder-[#8696a0]" />
    </div>
  </div>

  <div class="flex gap-2 px-4 py-2 border-b border-[#222d34]">
    <button class="px-3 py-1 text-sm bg-[#0a332c] text-[#00a884] rounded-full">All</button>
    <button class="px-3 py-1 text-sm bg-[#202c33] text-[#8696a0] rounded-full">Unread</button>
    <button class="px-3 py-1 text-sm bg-[#202c33] text-[#8696a0] rounded-full">Groups</button>
  </div>

  {#if isSyncing}
    <div class="px-4 py-3 bg-[#111b21] border-b border-[#222d34]">
      <div class="flex justify-between items-center mb-2">
        <span class="text-xs font-semibold text-[#00a884]">Downloading Messages...</span>
        <span class="text-xs text-[#8696a0]">{syncProgress}%</span>
      </div>
      <div class="w-full bg-[#202c33] rounded-full h-1">
        <div class="bg-[#00a884] h-1 rounded-full transition-all duration-300" style="width: {syncProgress}%"></div>
      </div>
    </div>
  {/if}

  <!-- Chat List Loop -->
  <div class="flex-1 overflow-y-auto">
    {#if chatList.length === 0 && !isSyncing}
      <p class="text-center text-[#8696a0] text-sm mt-10">{statusText}</p>
    {/if}

    {#each chatList as chat}
      <!-- svelte-ignore a11y-click-events-have-key-events -->
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div 
        class="flex items-center px-3 py-3 cursor-pointer hover:bg-[#202c33] {activeChat === chat.jid ? 'bg-[#2a3942]' : ''}"
        on:click={() => selectChat(chat.jid, chat.chat_type)}
      >
        <div class="w-12 h-12 bg-[#cbd5e1] rounded-full mr-3 flex-shrink-0 flex items-center justify-center text-[#111b21] font-bold text-lg">
          {chat.name.charAt(0).toUpperCase()}
        </div>
        <div class="flex-1 min-w-0 border-b border-[#222d34] pb-3">
          <div class="flex justify-between items-center mb-1">
            <span class="font-semibold text-[#e9edef] truncate">{chat.name}</span>
            <span class="text-xs {chat.unread_count > 0 ? 'text-[#00a884]' : 'text-[#8696a0]'}">
              {new Date(chat.updated_at * 1000).toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'})}
            </span>
          </div>
          <div class="flex justify-between items-center">
            <span class="text-sm text-[#8696a0] truncate mr-2">{chat.last_message}</span>
            {#if chat.unread_count > 0}
              <span class="bg-[#00a884] text-[#111b21] text-[10px] font-bold px-1.5 py-0.5 rounded-full">
                {chat.unread_count}
              </span>
            {/if}
          </div>
        </div>
      </div>
    {/each}
  </div>
</section>

<style>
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
