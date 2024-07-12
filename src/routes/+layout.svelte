<script>
    import { page } from '$app/stores';
    import "../app.css";

    $: checkBoxIsChecked = false

    let sidebarElement
    
    function checkBoxClicked(){
        toggleCheckBox()
    }

    function toggleCheckBox(){
        if(checkBoxIsChecked){
            checkBoxIsChecked = false
        }else{
            checkBoxIsChecked = true
        }
    }

    function closeSideBar(){
      console.log("ANCHOR TAG CLICKED")
      //checkBoxIsChecked = false
      //toggleCheckBox()
      // @ts-ignore
      sidebarElement.classList.remove("drawer-open")
    }

</script>

<div bind:this={sidebarElement} class="drawer">
    <!-- Hamburger Menu controlled by checkbox below -->
  <input id="my-drawer" type="checkbox" class="drawer-toggle" on:change={ checkBoxClicked } /> 

  <div class="drawer-content flex flex-col -ml-2">
    <!-- Navbar -->
    <div class="w-full navbar bg-white]">
      <div class="fixed flex-none md:hidden z-20">
        {#if !checkBoxIsChecked}
            <label for="my-drawer" aria-label="open sidebar" class="btn btn-square btn-ghost">
                <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" class="inline-block w-6 h-6 stroke-current">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16"></path>
                </svg>
            </label>
        {:else}
            <label for="my-drawer" aria-label="close sidebar" class="btn btn-square btn-ghost">
                <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-6 h-6">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" />
                </svg>
            </label>
        {/if}
      </div>
      <nav class="flex justify-center md:justify-between w-full px-3 fixed bg-white z-10">
        <div class=" h-16 w-16 py-2">
          <a href="/#home" class="hover:cursor-pointer">
            <img src="/logo.png" alt="Life Outreach Church">
          </a>
        </div>
        <div class="flex-none hidden md:block">
          <ul class="menu menu-horizontal gap-1">
            <!-- Navbar menu content here -->
            <li><a href="/#home" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#home"}>Home</a></li>
            <li><a href="/#services" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#services"}>Services</a></li>
            <li><a href="/#events" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#events"}>Events</a></li>
            <li><a href="/#ministries" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#ministries"}>Ministries</a></li>
            <li><a href="/#leadership" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#leadership"}>Leadership</a></li>
            <li><a href="/#about-us" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#about-us"}>About Us</a></li>
            <li><a href="/#contact" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#contact"}>Contact</a></li>
          </ul>
        </div>
      </nav> 
    </div>

    <!-- All Page contents here -->
    
    <slot />

  </div> 
  <div class="drawer-side mt-20">
    <label for="my-drawer" aria-label="close sidebar" class="drawer-overlay"></label> 
    <ul class="menu p-4 w-80 min-h-full bg-black/60 text-white gap-5 text-xl flex items-center">
        <!-- <button class="btn btn-circle btn-md flex justify-self-end" on:click={ closeSideBar }>X</button> -->
      <!-- Sidebar content here -->
      <li><a href="/#home" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#home"}>Home</a></li>
      <li><a href="/#services" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#services"}>Services</a></li>
      <li><a href="/#events" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#events"}>Events</a></li>
      <li><a href="/#ministries" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#ministries"}>Ministries</a></li>
      <li><a href="/#leadership" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#leadership"}>Leadership</a></li>
      <li><a href="/#about-us" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#about-us"}>About Us</a></li>
      <li><a href="/#contact" class="hover:border hover:border-[#740d0d] hover:bg-transparent" class:active={ $page.url.hash === "#contact"} on:click={ closeSideBar }>Contact</a></li>
    </ul>
  </div>
</div>