<script>
	import { page } from '$app/stores'
	import '../app.css'
	import { pb } from "$lib/pocketbase"
	import { goto } from '$app/navigation';

	//export let data

	$:userIsValid = $page.data.userIsValid

	$: checkBoxIsChecked = false

	function checkBoxClicked() {
		toggleCheckBox();
	}

	function toggleCheckBox() {
		if (checkBoxIsChecked) {
			checkBoxIsChecked = false;
		} else {
			checkBoxIsChecked = true;
		}
	}

	function closeSideBar() {

		let drawer = document.getElementById("my-drawer")

		drawer?.click()
		
	}

	function handleLogout(){

		pb.authStore.clear()

		return goto("/login", { invalidateAll: true })

	}

	function logout(){

		let drawer = document.getElementById("my-drawer")

		drawer?.click()

		pb.authStore.clear()

		userIsValid = ""

		goto("/login", { invalidateAll: true })

	}
</script>

<div id="drawer">
	<!-- Hamburger Menu controlled by checkbox below -->
	<input id="my-drawer" type="checkbox" class="drawer-toggle" on:change={checkBoxClicked} />

	<div class="drawer-content flex flex-col -ml-2">
		<!-- Navbar -->
		<div class="w-full navbar bg-white]">
			<div class="fixed flex-none md:hidden z-20">
				{#if !checkBoxIsChecked}
					<label for="my-drawer" aria-label="open sidebar" class="btn btn-square btn-ghost">
						<svg
							xmlns="http://www.w3.org/2000/svg"
							fill="none"
							viewBox="0 0 24 24"
							class="inline-block w-6 h-6 stroke-current"
						>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M4 6h16M4 12h16M4 18h16"
							></path>
						</svg>
					</label>
				{:else}
					<label for="my-drawer" aria-label="close sidebar" class="btn btn-square btn-ghost">
						<svg
							xmlns="http://www.w3.org/2000/svg"
							fill="none"
							viewBox="0 0 24 24"
							stroke-width="1.5"
							stroke="currentColor"
							class="w-6 h-6"
						>
							<path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" />
						</svg>
					</label>
				{/if}
			</div>
			<nav class="flex justify-center sm:justify-between w-full px-3 fixed bg-white z-10">
				<div class=" h-16 w-16 py-2">
					<a href="/#home" class="hover:cursor-pointer">
						<img src="/logo.webp" alt="Life Outreach Church" loading="lazy" />
					</a>
				</div>
				<div class="flex justify-end h-16">
					<div class="h-16 px-5">
						<img src="/paybill-small.webp" alt="paybill" loading="lazy" class="h-16">
					</div>
					
					<div class="flex-none hidden md:block">
						<ul class="menu menu-horizontal gap-1">
							<!-- Navbar menu content here -->
							{#if !userIsValid}
								<li>
									<a
										href="/#home"
										class="hover:border hover:border-[#740d0d] hover:bg-transparent"
										class:active={$page.url.hash === '#home'}>Home</a>
								</li>
								<li>
									<a
										href="/#services"
										class="hover:border hover:border-[#740d0d] hover:bg-transparent"
										class:active={$page.url.hash === '#services'}>Services</a>
								</li>
								<li>
									<a
										href="/#events"
										class="hover:border hover:border-[#740d0d] hover:bg-transparent"
										class:active={$page.url.hash === '#events'}>Events</a>
								</li>
								<li>
									<a
										href="/#ministries"
										class="hover:border hover:border-[#740d0d] hover:bg-transparent"
										class:active={$page.url.hash === '#ministries'}>Ministries</a>
								</li>
								<li>
									<a
										href="/#leadership"
										class="hover:border hover:border-[#740d0d] hover:bg-transparent"
										class:active={$page.url.hash === '#leadership'}>Leadership</a>
								</li>
								<li>
									<a
										href="/#about-us"
										class="hover:border hover:border-[#740d0d] hover:bg-transparent"
										class:active={$page.url.hash === '#about-us'}>About Us</a>
								</li>
								<li>
									<a
										href="/#contact"
										class="hover:border hover:border-[#740d0d] hover:bg-transparent"
										class:active={$page.url.hash === '#contact'}>Contact</a>
								</li>
								<li>
									<a
										href="/videos"
										class="hover:border hover:border-[#740d0d] hover:bg-transparent"
										class:active={$page.url.hash === '/videos'} >Videos</a>
								</li>
								<li>
									<a
										href="/login"
										class="hover:border hover:border-[#740d0d] hover:bg-transparent tooltip tooltip-bottom"
										class:active={$page.url.hash === '/login'}
										aria-label="login"
										data-tip="Login"
									>
										<svg
											xmlns="http://www.w3.org/2000/svg"
											viewBox="0 0 24 24"
											fill="currentColor"
											class="size-6"
										>
											<path
												fill-rule="evenodd"
												d="M7.5 6a4.5 4.5 0 1 1 9 0 4.5 4.5 0 0 1-9 0ZM3.751 20.105a8.25 8.25 0 0 1 16.498 0 .75.75 0 0 1-.437.695A18.683 18.683 0 0 1 12 22.5c-2.786 0-5.433-.608-7.812-1.7a.75.75 0 0 1-.437-.695Z"
												clip-rule="evenodd"
											/>
										</svg>
									</a>

								</li>
							{:else}
								<li>
									<button on:click={ handleLogout } type="submit" class=" bg-[#740d0d] text-white hover:scale-105 hover:border-[#740d0d] hover:bg-[#740d0d]">Logout</button>
								</li>
							{/if}
						</ul>
					</div>
				</div>

			</nav>
		</div>

		<!-- All Page contents here -->

		<slot />
	</div>
	<div id="drawer-side" class="drawer-side mt-20 z-10">
		<label id="label-for-my-drawer" for="my-drawer" aria-label="close sidebar" class="drawer-overlay"></label>
		{#if !userIsValid }
			<ul class="menu p-4 w-80 min-h-full bg-black/60 text-white gap-5 text-xl flex items-center">
				<!-- <button class="btn btn-circle btn-md flex justify-self-end" on:click={ closeSideBar }>X</button> -->
				<!-- Sidebar content here -->
				<li>
					<button on:click={closeSideBar}>
						<a
							href="/#home"
							class="hover:border hover:border-[#740d0d] hover:bg-transparent"
							class:active={$page.url.hash === '#home'}>Home</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a
							href="/#services"
							class="hover:border hover:border-[#740d0d] hover:bg-transparent"
							class:active={$page.url.hash === '#services'}>Services</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a
							href="/#events"
							class="hover:border hover:border-[#740d0d] hover:bg-transparent"
							class:active={$page.url.hash === '#events'}>Events</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a
							href="/#ministries"
							class="hover:border hover:border-[#740d0d] hover:bg-transparent"
							class:active={$page.url.hash === '#ministries'}>Ministries</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a
							href="/#leadership"
							class="hover:border hover:border-[#740d0d] hover:bg-transparent"
							class:active={$page.url.hash === '#leadership'}>Leadership</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a
							href="/#about-us"
							class="hover:border hover:border-[#740d0d] hover:bg-transparent"
							class:active={$page.url.hash === '#about-us'}>About Us</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a
							href="/#contact"
							class="hover:border hover:border-[#740d0d] hover:bg-transparent"
							class:active={$page.url.hash === '#contact'}
							>Contact</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a
							href="/videos"
							class="hover:border hover:border-[#740d0d] hover:bg-transparent"
							class:active={$page.url.pathname === '/videos'}>Videos</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a
							href="/login"
							class="hover:border hover:border-[#740d0d] hover:bg-transparent"
							class:active={$page.url.pathname === '/login'}>Login</a>
					</button>
				</li>
			</ul>
		{:else}
			<ul class="menu bg-base-200 text-base-content min-h-screen w-80 p-4 gap-2">
				<!-- Sidebar content here -->
				<li>
					<button on:click={closeSideBar}>
						<a href="/dashboard" class:active={$page.url.pathname === '/dashboard' }>Dashboard</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a href="/dashboard/banners" class:active={$page.url.pathname === '/dashboard/banners' }>Banners</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a href="/dashboard/events" class:active={$page.url.pathname === '/dashboard/events' }>Events</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a href="/dashboard/videos" class:active={$page.url.pathname === '/dashboard/videos' }>Videos</a>
					</button>
				</li>
				<li>
					<button on:click={closeSideBar}>
						<a href="/dashboard/change-password" class:active={$page.url.pathname === '/dashboard/change-password' }>Change Password</a>
					</button>
				</li>
				<li>
					<button on:click={logout} class="bg-[#740d0d] text-white max-w-fit hover:scale-105 hover:border-[#740d0d] hover:bg-[#740d0d] hover:w-full">Logout</button>
				</li>
		  	</ul>
		{/if}

	</div>
</div>
