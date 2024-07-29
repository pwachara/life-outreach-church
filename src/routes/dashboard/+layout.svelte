<script>

    import { page } from "$app/stores"

    export let data

    const { user } = data

</script>

<div class="drawer lg:drawer-open min-h-svh">
    <input id="my-drawer-2" type="checkbox" class="drawer-toggle" />
    <div class="drawer-content flex flex-col items-center justify-center">
      <!-- Page content here -->
      <slot />
<!-- Do not show this drawer
      <label for="my-drawer-2" class="btn btn-primary drawer-button hidden">
        Open drawer
      </label>
-->
    </div>
    <div class="drawer-side min-h-screen">
      <label for="my-drawer-2" aria-label="close sidebar" class="drawer-overlay"></label>
      <div class="flex flex-col justify-between min-h-svh">
        <ul class="menu bg-base-200 text-base-content min-h-screen w-80 p-4 gap-2">
          <!-- Sidebar content here -->
          <li class="-bottom-96 bg-white rounded-lg hover:cursor-none font-semibold"><div>User: { user?.name }</div></li>
          <li><a href="/dashboard" class:active={$page.url.pathname === '/dashboard' }>Dashboard</a></li>
          <li><a href="/dashboard/banners" class:active={$page.url.pathname === '/dashboard/banners' }>Banners</a></li>
          <li><a href="/dashboard/events" class:active={$page.url.pathname === '/dashboard/events' }>Events</a></li>
          <li><a href="/dashboard/videos" class:active={$page.url.pathname === '/dashboard/videos' }>Videos</a></li>
        </ul>
      </div>
    </div>
  </div>
