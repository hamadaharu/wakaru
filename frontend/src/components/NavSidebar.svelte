<script lang="ts">
  import { MessageSquare, CircleDashed, Users, Settings, LogOut } from 'lucide-svelte';
  import { LogoutWA } from "../../wailsjs/go/whatsapp/KaruClient.js";

  async function handleLogout() {
    const confirmLogout = confirm("Are you sure you want to log out from WaKaru?");
    if (confirmLogout) {
      await LogoutWA();
    }
  }
</script>

<aside class="flex flex-col items-center justify-between w-16 bg-[#202c33] py-4 border-r border-[#222d34] flex-shrink-0">
  <div class="flex flex-col gap-6 items-center">
    <button class="p-2 bg-[#2a3942] rounded-full text-white" title="Chats">
      <MessageSquare size={20} />
    </button>
    <button class="p-2 text-[#aebac1] hover:text-[#d1d7db]" title="Status">
      <CircleDashed size={20} />
    </button>
    <button class="p-2 text-[#aebac1] hover:text-[#d1d7db]" title="Communities">
      <Users size={20} />
    </button>
  </div>
  <div class="flex flex-col gap-6 items-center">
    <button class="p-2 text-[#aebac1] hover:text-[#d1d7db]" title="Settings">
      <Settings size={20} />
    </button>
    <button class="p-2 text-[#aebac1] hover:text-[#f15c6d]" title="Log Out" on:click={handleLogout}>
      <LogOut size={20} />
    </button>
    <div class="w-8 h-8 bg-gray-500 rounded-full cursor-pointer flex items-center justify-center text-xs text-white">
      Me
    </div>
  </div>
</aside>
