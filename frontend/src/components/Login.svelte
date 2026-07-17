<script lang="ts">
  import QRCode from '@castlenine/svelte-qrcode';

  export let qrString: string = "";
</script>

<div class="flex flex-col items-center justify-center w-screen h-screen bg-[#111b21] relative overflow-hidden">
  <!-- WhatsApp Green Top Bar Background -->
  <div class="absolute top-0 w-full h-[222px] bg-[#00a884]"></div>
  
  <div class="z-10 flex w-full max-w-[1000px] h-[80%] bg-[#202c33] rounded-sm shadow-[0_17px_50px_0_rgba(11,20,26,.19),0_12px_15px_0_rgba(11,20,26,.24)]">
    <div class="flex flex-col flex-1 p-16">
      <h2 class="text-3xl font-light text-[#e9edef] mb-10">Use WaKaru on your computer</h2>
      
      <ol class="text-[#d1d7db] text-lg space-y-5 list-decimal list-inside marker:text-[#8696a0] marker:font-bold">
        <li>Open WhatsApp on your phone</li>
        <li>Tap <strong>Menu</strong> or <strong>Settings</strong> and select <strong>Linked Devices</strong></li>
        <li>Tap on <strong>Link a device</strong></li>
        <li>Point your phone to this screen to capture the QR code</li>
      </ol>
      
      <div class="mt-auto pt-10">
        <button class="text-[#00a884] text-sm hover:underline">Need help to get started?</button>
      </div>
    </div>
    
    <div class="w-[400px] flex flex-col items-center justify-center border-l border-[#222d34] bg-[#222d34] relative">
      {#if qrString}
        <div class="bg-white p-2 rounded shadow-sm">
          <QRCode data={qrString} size={264} padding={0} color="#111b21" />
        </div>
      {:else}
        <div class="w-[264px] h-[264px] bg-[#2a3942] rounded flex items-center justify-center">
          <div class="w-10 h-10 border-4 border-[#00a884] border-t-transparent rounded-full animate-spin"></div>
        </div>
      {/if}
    </div>
  </div>
</div>
