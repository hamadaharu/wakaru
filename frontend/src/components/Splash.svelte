<script lang="ts">
  export let statusText: string = "Starting...";
</script>

<div class="flex flex-col items-center justify-center w-screen h-screen bg-[#111b21]">
  <div class="flex flex-col items-center">
    <!-- Icon or Logo -->
    <div class="w-24 h-24 rounded-full bg-[#00a884] flex items-center justify-center shadow-lg mb-8">
      <svg viewBox="0 0 24 24" width="48" height="48" fill="white">
        <path d="M12 2C6.48 2 2 6.48 2 12C2 17.52 6.48 22 12 22C17.52 22 22 17.52 22 12C22 6.48 17.52 2 12 2ZM11 19.93C7.06 19.43 4 16.05 4 12C4 7.95 7.06 4.57 11 4.07V19.93ZM13 4.07C16.94 4.57 20 7.95 20 12C20 16.05 16.94 19.43 13 19.93V4.07Z"/>
      </svg>
    </div>
    <h1 class="text-3xl font-light text-[#e9edef] mb-2 tracking-wide">WaKaru</h1>
    <p class="text-[#8696a0] text-sm animate-pulse">{statusText}</p>
  </div>
  
  <div class="absolute bottom-10 flex flex-col items-center">
    <p class="text-[#8696a0] text-xs mb-2">End-to-end encrypted</p>
    <div class="w-32 h-1 bg-[#202c33] rounded-full overflow-hidden">
      <div class="h-full bg-[#00a884] rounded-full animate-[loading_1.5s_ease-in-out_infinite]"></div>
    </div>
  </div>
</div>

<style>
  @keyframes loading {
    0% { transform: translateX(-100%); width: 50%; }
    100% { transform: translateX(200%); width: 50%; }
  }
</style>
