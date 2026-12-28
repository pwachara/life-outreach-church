<script>
	import { page } from "$app/state"

	let { children } = $props();
</script>

<div class="drawer drawer-lg-open min-h-dvh">
	<input id="my-drawer-2" type="checkbox" class="drawer-toggle" />
	<div class="drawer-content flex flex-col items-center justify-center">
		{@render children()}
	</div>
	<div class="drawer-side min-h-screen mt-20">
		<label for="my-drawer-2" aria-label="close sidebar" class="drawer-overlay"></label>
		<div class="flex flex-col justify-between min-h-dvh">
			<ul class="menu relative z-10 bg-gray-100 text-gray-800 min-h-screen w-80 p-4 gap-2 shadow-lg">
			<li><a href="/dashboard" class={[{active:page.url.pathname === '/dashboard'}]}>Dashboard</a></li>
				<li><a href="/dashboard/banners" class={[{active:page.url.pathname === '/dashboard/banners'}]}>Banners</a></li>
				<li><a href="/dashboard/events" class={[{active:page.url.pathname === '/dashboard/events'}]}>Events</a></li>
				<li><a href="/dashboard/videos" class={[{active:page.url.pathname === '/dashboard/videos'}]}>Videos</a></li>
				<li><a href="/dashboard/change-password" class={[{active:page.url.pathname === '/dashboard/change-password'}]}>Change Password</a></li>
			</ul>
		</div>
	</div>
</div>
