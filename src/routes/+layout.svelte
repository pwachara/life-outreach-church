<script>
	import { page } from '$app/state'
	import '../app.css'
	import { pb } from "#lib/pocketbase.js"
	import { goto } from '$app/navigation';

	let { children } = $props();

	let checkBoxIsChecked = $state(false)

	let userIsValid = $derived(page.data.userIsValid)


  $effect(() => {
      // Read the route path so this effect runs again after each navigation.
      const path = page.url.pathname;
      if (!path) return;

      const observerRight = new IntersectionObserver((entries) => {
          entries.forEach((entry) => {
              if (entry.isIntersecting) {

                  entry.target.classList.add("visible")

                  observerRight.unobserve(entry.target)

              } 
          });
      }, { threshold: 0.5 })

      const observerLeft = new IntersectionObserver((entries) => {
          entries.forEach((entry) => {
              if (entry.isIntersecting) {

                  entry.target.classList.add("visible")

                  observerLeft.unobserve(entry.target)

              } 
          });
      }, { threshold: 0.5 })

      const observerCard = new IntersectionObserver((entries) => {
          entries.forEach((entry) => {
              if (entry.isIntersecting) {

                  entry.target.classList.add("in-view")

                  observerCard.unobserve(entry.target)

              } 
          });
      }, { threshold: 0.5 })

      document.querySelectorAll(".animate-from-left").forEach((element) => {
          observerLeft.observe(element)
      })

      document.querySelectorAll(".animate-from-right").forEach((element) => {
          observerRight.observe(element)
      })

      document.querySelectorAll(".card").forEach((element) => {
          observerCard.observe(element)
      })

      // Stop the old observers when the route changes or the layout unmounts.
      return () => {
          observerRight.disconnect()
          observerLeft.disconnect()
          observerCard.disconnect()
      }

  })

	function checkBoxClicked() {
		toggleCheckBox();
	}

	function toggleCheckBox() {
		checkBoxIsChecked = !checkBoxIsChecked
	}

	function closeSideBar() {
		let drawer = document.getElementById("my-drawer")
		drawer?.click()
	}

	function handleLogout() {
		pb.authStore.clear()
		return goto("/login", { refreshAll: true })
	}

	function logout() {
		let drawer = document.getElementById("my-drawer")
		drawer?.click()
		pb.authStore.clear()
		goto("/login", { refreshAll: true })
	}





</script>

<div id="drawer" class="drawer">
	<!-- Hamburger Menu controlled by checkbox below -->
	<input id="my-drawer" type="checkbox" class="drawer-toggle" onchange={checkBoxClicked} />

	<div class="drawer-content flex flex-col -ml-2">
		<!-- Navbar -->
		<div class="w-full bg-white">
			<nav class="flex justify-between w-full px-3 fixed bg-white z-10">
				<div class="h-16 w-16 py-2">
					<a href="/#home" class="hover:cursor-pointer">
						<img src="/logo.webp" alt="Life Outreach Church" loading="lazy" />
					</a>
				</div>
				<div class="flex justify-end h-16">
					<div class="h-16 flex items-center px-2 sm:px-5">
						<img src="/paybill-small.webp" alt="paybill" loading="lazy" class="h-8 sm:h-12 md:h-16 w-auto object-contain">
					</div>

					<div class="flex-none hidden md:block">
						<ul class="menu menu-horizontal gap-1">
							<!-- Navbar menu content here -->
							{#if !userIsValid}
								<li>
									<a
										href="/#home"
										class={['hover:border hover:border-primary hover:bg-transparent',{active:page.url.hash === '#home'}]}
										>Home</a>
								</li>
								<li>
									<a
										href="/#services"
										class={["hover:border hover:border-primary hover:bg-transparent",{active:page.url.hash === '#services'}]}
										>Services</a>
								</li>
								<li>
									<a
										href="/#events"
										class={["hover:border hover:border-primary hover:bg-transparent", {active:page.url.hash === '#events'}]}
										>Events</a>
								</li>
								<li>
									<a
										href="/#ministries"
										class={["hover:border hover:border-primary hover:bg-transparent", {active:page.url.hash === '#ministries'}]}
										>Ministries</a>
								</li>
								<li>
									<a
										href="/#leadership"
										class={["hover:border hover:border-primary hover:bg-transparent", {active:page.url.hash === '#leadership'}]}
										>Leadership</a>
								</li>
								<li>
									<a
										href="/#about-us"
										class={["hover:border hover:border-primary hover:bg-transparent", {active:page.url.hash === '#about-us'}]}
										>About Us</a>
								</li>
								<li>
									<a
										href="/#contact"
										class={["hover:border hover:border-primary hover:bg-transparent", {active:page.url.hash === '#contact'}]}
										>Contact</a>
								</li>
								<li>
									<a
										href="/videos"
										class={["hover:border hover:border-primary hover:bg-transparent", {active:page.url.pathname === '/videos'}]}
										>Videos</a>
								</li>
								<li>
									<a	
										target="_blank"
										href="https://accounts.zoho.com/signin?servicename=VirtualOffice&amp;signupurl=https://www.zoho.com/mail/signup.html&amp;serviceurl=https://mail.zoho.com"
										class="hover:border hover:border-primary hover:bg-transparent"
										>Staff Email</a>
								</li>
								<li>
									<a
										href="/login"
										class={["hover:border hover:border-primary hover:bg-transparent tooltip tooltip-bottom", {active:page.url.pathname === '/login'}]}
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
									<button onclick={handleLogout} type="submit" class="btn bg-primary text-white! hover:bg-primary" style="color: #ffffff">Logout</button>
								</li>
							{/if}
						</ul>
					</div>
				</div>
				<div class="flex items-center md:hidden">
					{#if !checkBoxIsChecked}
						<label for="my-drawer" aria-label="open sidebar" class="flex items-center justify-center w-10 h-10 rounded-lg hover:bg-gray-100 cursor-pointer">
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
						<label for="my-drawer" aria-label="close sidebar" class="flex items-center justify-center w-10 h-10 rounded-lg hover:bg-gray-100 cursor-pointer">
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
			</nav>
		</div>

		<!-- All Page contents here -->
		{@render children()}
	</div>


<div id="drawer-side" class="drawer-side mt-20 z-10">
	<label
		id="label-for-my-drawer"
		for="my-drawer"
		aria-label="close sidebar"
		class="drawer-overlay"
	></label>

	{#if !userIsValid}
		<ul class="menu relative z-10 p-4 w-80 min-h-full bg-black/60 text-white gap-5 text-xl flex items-center">
			<li>
				<a
					href="/#home"
					onclick={closeSideBar}
					class={[
						'hover:border hover:border-primary hover:bg-transparent',
						{ active: page.url.hash === '#home' }
					]}
				>Home</a>
			</li>

			<li>
				<a
					href="/#services"
					onclick={closeSideBar}
					class={[
						'hover:border hover:border-primary hover:bg-transparent',
						{ active: page.url.hash === '#services' }
					]}
				>Services</a>
			</li>

			<li>
				<a
					href="/#events"
					onclick={closeSideBar}
					class={[
						'hover:border hover:border-primary hover:bg-transparent',
						{ active: page.url.hash === '#events' }
					]}
				>Events</a>
			</li>

			<li>
				<a
					href="/#ministries"
					onclick={closeSideBar}
					class={[
						'hover:border hover:border-primary hover:bg-transparent',
						{ active: page.url.hash === '#ministries' }
					]}
				>Ministries</a>
			</li>

			<li>
				<a
					href="/#leadership"
					onclick={closeSideBar}
					class={[
						'hover:border hover:border-primary hover:bg-transparent',
						{ active: page.url.hash === '#leadership' }
					]}
				>Leadership</a>
			</li>

			<li>
				<a
					href="/#contact"
					onclick={closeSideBar}
					class={[
						'hover:border hover:border-primary hover:bg-transparent',
						{ active: page.url.hash === '#contact' }
					]}
				>Contact</a>
			</li>

			<li>
				<a
					href="/videos"
					onclick={closeSideBar}
					class={[
						'hover:border hover:border-primary hover:bg-transparent',
						{ active: page.url.pathname === '/videos' }
					]}
				>Videos</a>
			</li>

			<li>
				<a
					href="/login"
					onclick={closeSideBar}
					class={[
						'hover:border hover:border-primary hover:bg-transparent',
						{ active: page.url.pathname === '/login' }
					]}
				>Login</a>
			</li>
		</ul>
	{:else}
		<ul class="menu relative z-10 bg-gray-100 text-gray-800 min-h-screen w-80 p-4 gap-2 shadow-lg">
			<li>
				<a
					href="/dashboard"
					onclick={closeSideBar}
					class={{ active: page.url.pathname === '/dashboard' }}
				>Dashboard</a>
			</li>

			<li>
				<a
					href="/dashboard/banners"
					onclick={closeSideBar}
					class={{ active: page.url.pathname === '/dashboard/banners' }}
				>Banners</a>
			</li>

			<li>
				<a
					href="/dashboard/events"
					onclick={closeSideBar}
					class={{ active: page.url.pathname === '/dashboard/events' }}
				>Events</a>
			</li>

			<li>
				<a
					href="/dashboard/videos"
					onclick={closeSideBar}
					class={{ active: page.url.pathname === '/dashboard/videos' }}
				>Videos</a>
			</li>

			<li>
				<a
					href="/dashboard/change-password"
					onclick={closeSideBar}
					class={{ active: page.url.pathname === '/dashboard/change-password' }}
				>Change Password</a>
			</li>

			<li>
				<button
					onclick={logout}
					class="btn bg-primary text-white! max-w-fit hover:bg-primary"
					style="color: #ffffff"
				>Logout</button>
			</li>
		</ul>
	{/if}
</div>

</div>

<style>
	:root {
		--site-button-color: #a91012;
		--site-background-color: #2c3440;
		--site-text-color: white;
	}

	@font-face {
		font-family: 'Dancing Script';
		src: url('../fonts/DancingScript.woff2') format('woff2');
		font-optical-sizing: auto;
		font-weight: 400 700;
		font-style: normal;
		font-display: swap;
	}

	/* .dancing-script-hand {
		font-family: 'Dancing Script', cursive;
	}

	details[open] summary ~ * {
		animation: sweep 0.75s ease-in-out;
	} */

	@keyframes sweep {
		from {
			opacity: 0;
			margin-top: -20px;
		}
		to {
			opacity: 1;
			margin-top: 0;
		}
	}
</style>
