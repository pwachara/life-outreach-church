<script lang="ts">
	import Typewriter from 'svelte-typewriter';
	import dayjs from 'dayjs';
	import advancedFormat from 'dayjs/plugin/advancedFormat';
	import { PUBLIC_BASE_URL } from '$app/env/public'

	dayjs.extend(advancedFormat);

	let { data } = $props();

	let banner = $derived(data.banner);
	let events = $derived(data.events);
	let bgElement: HTMLElement = $state() as HTMLElement

	let contactName = $state('');
	let contactMessage = $state('');

	function sendToWhatsApp(event: SubmitEvent) {
		event.preventDefault();
		const text = `Hello. I am ${contactName}. Here is my message: ${contactMessage}`;
		const url = `https://api.whatsapp.com/send/?phone=254796335047&text=${encodeURIComponent(text)}`;
		window.open(url, '_blank');
	}

	$effect(() => {
		if (banner?.collectionId && banner?.id) {
			const landscapeURL = PUBLIC_BASE_URL + '/api/files/' + banner.collectionId + '/' + banner.id + '/' + banner.image;
			const portraitURL = banner.imagePortrait
				? PUBLIC_BASE_URL + '/api/files/' + banner.collectionId + '/' + banner.id + '/' + banner.imagePortrait
				: landscapeURL;
			if (bgElement) {
				// Use CSS media query logic via background-image on a pseudo-element approach
				// or simpler: set both and use CSS to switch
				bgElement.style.setProperty('--bg-landscape', `url('${landscapeURL}')`);
				bgElement.style.setProperty('--bg-portrait', `url('${portraitURL}')`);
			}
		}
	});
</script>

<svelte:head>
	<title>Life Outreach Church, Athi River Nairobi</title>
	<meta name="description" content="Name: Life Outreach Church">
	<meta name="description" content="About Us: Life Outreach Church is a Christian church in the Evangelical Pentecostal tradition, located in Athi River on Mombasa Road opposite Green Park estate, Nairobi">
	<meta name="description" content="Mission: Loving God, Loving People, Healing Lives">
	<meta name="description" content="Core Values: Authentic God's Word, Discipleship, Relationships, Prayer & Worship, Healing">
	<meta name="description" content="OMBI Prayer Service: Fridays 6.00 p.m. - 8.00 p.m.">
	<meta name="description" content="Main Service: Sundays 10.30 a.m. - 12.30 p.m.">
	<meta name="description" content="Children's Service: Sundays 10.30 a.m. - 12.30 p.m.">
	<meta name="description" content="Leadership: Pastor Hamaton Mwasi">
	<meta name="description" content="Ministries: Pulpit Groups, Christ's Daughters, Wise Men, Children Church, Krew for Christ">
</svelte:head>

<section id="home">
	{#if banner}
		<div
			bind:this={bgElement}
			id="dynamic-background"
			class="hero min-h-dvh min-w-full bg-center bg-no-repeat w-full bg-cover"
		></div>
	{:else}
		<div class="hero min-h-screen bg-[url('/praise-worship.webp')] bg-cover bg-no-repeat">
			<div class="hero-overlay bg-black/60"></div>
			<div class="hero-content text-center text-white">
				<div class="max-w-4xl">
					<h1 class="mb-5 text-7xl font-bold">Life Outreach Church</h1>
					<div class="mb-10 text-5xl md:text-7xl">
						<Typewriter interval={150} mode="loop" delay={1000}>
							<p><span class="dancing-script-hand">Loving God.</span></p>
							<p><span class="dancing-script-hand">Loving People.</span></p>
							<p><span class="dancing-script-hand">Healing Lives.</span></p>
						</Typewriter>
					</div>
					<a
						href="#services"
						class="btn bg-primary hover:bg-primary-medium text-white border-0"
						>Our Services</a
					>
				</div>
			</div>
		</div>
	{/if}
</section>

<section id="services" class="bg-gray-100 text-gray-800 min-h-screen py-20">
	<div class="flex items-center justify-center my-4">
		<h2 class="text-4xl font-bold lg:text-5xl mb-10">Our Services</h2>
	</div>
	<div class="container mx-auto flex flex-col lg:flex-row p-4 text-gray-800 gap-5">
		<div class="rounded-xl p-4 shadow-md bg-gray-200 w-full animate-from-right">
			<div class="space-y-2">
				<img
					src="/nrsv-bible.webp"
					alt="bible"
					class="object-cover rounded-md w-full h-60 sm:h-96"
				/>
				<div class="flex items-center text-lg">
					<span>Wednesday Bible Focus</span>
				</div>
			</div>
			<div class="space-y-2">
				<div class="block">
					<h3 class="text-xl font-semibold text-gray-800">Wednesdays: 6.00 p.m. - 8.00 p.m.</h3>
				</div>
				<p class="leading-snug text-gray-800 bg-gray-100 p-4 rounded-md">
					Join us every wednesday for an enriching time of studying the word of God together.
					This weekly gathering is designed to help you grow in your understanding of Scripture and apply biblical truths to your daily life.
				</p>
			</div>
		</div>
		<div class="rounded-xl p-4 shadow-md bg-gray-200 w-full animate-from-left">
			<div class="space-y-2">
				<img
					src="/ombi.webp"
					alt="ombi"
					class="object-cover rounded-md w-full h-60 sm:h-96"
				/>
				<div class="flex items-center text-lg">
					<span>Friday Prayer Service</span>
				</div>
			</div>
			<div class="space-y-2">
				<div class="block">
					<h3 class="text-xl font-semibold text-gray-800">Fridays: 6.00 p.m. - 8.00 p.m.</h3>
				</div>
				<p class="leading-snug text-gray-800 bg-gray-100 p-4 rounded-md">
					This is a special time dedicated to seeking God's presence, strengthening our faith, and coming together in prayer as a community.
					Whether you're in need of spiritual support, want to pray for others, or simply desire to draw closer to God, our Friday Prayer Service offers a peaceful and encouraging environment for everyone.
				</p>
			</div>
		</div>
		<div class="rounded-xl p-4 shadow-md bg-gray-200 w-full animate-from-right">
			<div class="space-y-2">
				<img
					src="/ph.webp"
					alt="pastor preaching"
					class="object-cover rounded-md w-full h-60 sm:h-96"
				/>
				<div class="flex items-center text-lg">
					<span>Main Service</span>
				</div>
			</div>
			<div class="space-y-2">
				<div class="block">
					<h3 class="text-xl font-semibold text-gray-800">Sundays: 10.30 a.m. - 12.30 p.m.</h3>
				</div>
				<p class="leading-snug text-gray-800 bg-gray-100 p-4 rounded-md">
					Step into the radiant embrace of Life Outreach Church and converge in a symphony of grace
					and transformation. Come and be part of a community where faith is alive, hearts are open,
					and hope is reignited.
				</p>
			</div>
		</div>
		<div class="rounded-xl p-4 shadow-md bg-gray-200 w-full animate-from-left">
			<div class="space-y-2">
				<img
					src="/girl-friends.webp"
					alt="girls strolling in garden"
					class="object-cover rounded-md w-full h-60 sm:h-96"
				/>
				<div class="flex items-center text-lg">
					<span>Children's Service</span>
				</div>
			</div>
			<div class="space-y-2">
				<div class="block">
					<h3 class="text-xl font-semibold text-gray-800">Sundays: 10.30 a.m. - 12.30 p.m.</h3>
				</div>
				<p class="leading-snug text-gray-800 bg-gray-100 p-4 rounded-md">
					Are you looking for a place where your children can grow spiritually while having a blast?
					Look no further than our Sunday service tailored specifically for young ones under 13
					years. At Life Outreach Church we nurture young hearts and minds in a fun and engaging
					environment and in a way that's both enjoyable and memorable.
				</p>
			</div>
		</div>
	</div>
</section>

<section id="events" class="bg-white text-gray-800 min-h-screen md:py-20">
	<div class="container max-w-5xl px-4 py-12 mx-auto">
		<div class="grid gap-4 mx-4 sm:grid-cols-12">
			<div class="col-span-12 sm:col-span-3">
				<div
					class="text-center sm:text-left mb-6 before:block before:w-56 before:h-3 before:mb-5 before:rounded-md before:mx-auto sm:before:mx-0 before:bg-primary-light"
				>
					<h3 class="text-4xl font-bold lg:text-5xl">Events</h3>
					<span class="text-sm font-bold tracking-wider uppercase text-gray-400"
						>Upcoming & Recent</span
					>
				</div>
			</div>
			<div class="relative col-span-12 px-4 space-y-6 sm:col-span-9">
				<div
					class="col-span-12 space-y-12 relative px-4 sm:col-span-8 sm:space-y-8 sm:before:absolute sm:before:top-2 sm:before:bottom-0 sm:before:w-0.5 sm:before:-left-3 before:bg-gray-700"
				>
					{#each events as event, i (event.id)}
						<div
							class={["flex flex-col sm:relative sm:before:absolute sm:before:top-2 sm:before:w-4 sm:before:h-4 sm:before:rounded-full sm:before:-left-8.75 sm:before:z-1 before:bg-primary-light", {"animate-from-right":((i+1) % 2 === 0)}, {"animate-from-left":((i+1) % 2 !== 0)}]}
						>
							<h3 class="text-xl font-semibold tracking-wide mb-6">{event.name}</h3>
							<time class="text-xs tracking-wide uppercase text-gray-500"
								><span class={dayjs(event.date).diff(dayjs()) > 0 ? "badge bg-green-200 text-green-800" : "badge bg-red-200 text-red-800"}>{dayjs(event.date).format('Do MMMM YYYY')}</span></time
							>
							<p class="mt-3">
								{event.description} Click
								<a href={`/events/${event.id}`} class="text-blue-500" aria-label="more details">here</a> for more details.
							</p>
						</div>
					{/each}
				</div>
			</div>
		</div>
	</div>
</section>

<section id="ministries" class="bg-gray-100 text-gray-800 min-h-screen py-20 scroll-smooth duration-1000">
	<div class="container flex flex-col justify-center px-4 py-8 mx-auto md:p-8">
		<h2 class="text-4xl text-black font-bold lg:text-5xl text-center">Ministries</h2>
		<p class="mt-4 mb-8 text-gray-600 text-lg px-4">
			At Life Outreach Church, we believe that every member of our congregation has unique gifts and
			talents that can contribute to the growth and enrichment of our church community. We offer a
			variety of ministries to meet the diverse needs and interests of our members and to provide
			opportunities for service, fellowship, and spiritual growth.
		</p>
		<div class="hidden lg:grid lg:grid-cols-12 gap-5">
			<p class="space-y-4 lg:col-span-6 mx-auto font-bold text-xl">For Adults</p>
			<p class="space-y-4 lg:col-span-6 mx-auto font-bold text-xl">For the Young</p>
		</div>
		<div class="flex flex-col lg:grid lg:grid-cols-12 gap-5">
			<div class="space-y-4 lg:col-span-6 hover:cursor-pointer">
				<details class="w-full border rounded-lg animate-from-right">
					<summary class="px-4 py-6 bg-primary text-white text-xl rounded-t-lg"
						>Pulpit Groups (PG'S)</summary
					>
					<div class="p-6 text-gray-600 text-lg">
						<p>
							In Life Outreach Church this is a ministry of House fellowship. As the Name suggests
							Pulpit groups we focus on bible studies on sermons that have been preached on our
							pulpit weekly. We have basically divided Athi River into four zones namely:-
						</p>
						<ul>
							<li>
								<span class="font-bold text-5xl justify-center items-center px-4">.</span>Zone One –
								Athi River
							</li>
							<li>
								<span class="font-bold text-5xl justify-center items-center px-4">.</span>Zone Two –
								Mlolongo
							</li>
							<li>
								<span class="font-bold text-5xl justify-center items-center px-4">.</span>Zone Three
								– Kitengela
							</li>
							<li>
								<span class="font-bold text-5xl justify-center items-center px-4">.</span>Zone Four
								- Machakos
							</li>
						</ul>
					</div>
				</details>
				<details class="w-full border rounded-lg animate-from-left">
					<summary class="px-4 py-6 bg-primary text-white text-xl rounded-t-lg"
						>Christ's Daughter (Ladies Ministry)</summary
					>
					<p class="p-6 text-gray-600 text-lg">
						Our Ladies ministry vision is to nurture, encourage, and equip ladies to grow in Christ
						likeness and to serve God through their gifts and talents.
					</p>
					<div class="px-6 text-gray-600 text-lg font-semibold">Objectives:</div>
					<ul class="px-8 py-6 text-gray-600 text-lg">
						<li>1) Spiritual Growth – By studying God's word and prayer</li>
						<li>
							2) Service – By reaching out to one another and the community with the love of Christ
						</li>
						<li>3) Mentorship and Coaching – to teach and encourage younger ladies</li>
						<li>4) Fellowship – provide forums for sharing, encouraging and equipping</li>
					</ul>
					<div class="px-6 text-gray-600 text-lg font-semibold">Yearly Events</div>
					<ul class="px-8 py-6 text-gray-600 text-lg">
						<li>1) March - Visiting the Needy e.g. Children Homes, Ladies prison</li>
						<li>2) July – Christ daughter's conference. (Ladies conference)</li>
						<li>3) November (Social Awareness) – Visiting FGM affected community e.g Kajiado.</li>
						<li>4) Monthly Ladies Fellowship – First Saturday of the Month</li>
					</ul>
				</details>
				<details class="w-full border rounded-lg animate-from-right">
					<summary class="px-4 py-6 bg-primary text-white text-xl rounded-t-lg"
						>Wise Men (Men Ministry)</summary
					>
					<p class="p-6 text-gray-600 text-2xl dancing-script-hand font-semibold">
						"Be watchful, stand firm in the faith, act like men, be strong. Let all that you do be
						done in love."
						<span class="p-2">1 Corinthians 16:13-14</span>
					</p>
					<div class="px-6 py-2 text-gray-600 text-lg">
						Wise Men's Ministry exists to produce Christ-like men who give their lives to be leaders
						in the Church, the home, and the community. It is our desire that the men of the church
						would embrace their God given responsibility of sacrificial leadership and through the
						preaching of God's word, prayer, discipleship, and service we will equip each man with
						the tools necessary to accomplish this task. When God's role for a man is fulfilled the
						way He designed it to function, great things can be achieved for His glory.
					</div>
					<div class="px-6 py-2 text-gray-600 text-lg">
						It is here we provide opportunities for men to establish a friendship, fellowship,
						minister, and have fun. In addition to the above activities are the following: Bible
						Studies, men's breakfast and dinners, camp-outs, special men's outings, swimming and
						barbecue nights.
					</div>
				</details>
			</div>
			<div class="space-y-4 lg:col-span-6 hover:cursor-pointer">
				<details class="w-full border rounded-lg animate-from-left">
					<summary class="px-4 py-6 bg-primary text-white text-xl rounded-t-lg"
						>Children Church</summary
					>
					<p class="p-6 text-gray-600 text-2xl dancing-script-hand font-semibold">
						"Train up a child in the way he should go, And when he is old he will not depart from
						it."
						<span class="p-2">Proverbs 6:22</span>
					</p>
					<div class="px-6 py-2 text-gray-600 text-lg">
						We are passionate about our children, and have a fun-packed, thriving children's
						ministry, which focuses not only on entertaining children but on helping them to find
						out for themselves what it means to follow Jesus.
					</div>
					<div class="px-6 py-2 text-gray-600 text-lg">
						Our vision is for every child to <strong>KNOW</strong> God, <strong>GROW</strong> in
						their faith, and <strong>LOVE</strong> the world.
					</div>
					<p class="px-6 py-2 text-gray-600 text-lg">We do this by providing :-</p>
					<ul class="text-lg px-6">
						<li>
							<span class="font-bold text-5xl justify-center items-center px-4">.</span>A welcoming,
							safe and friendly environment
						</li>
						<li>
							<span class="font-bold text-5xl justify-center items-center px-4">.</span>Fun and
							creative activities for the children to explore and grow in their faith
						</li>
						<li>
							<span class="font-bold text-5xl justify-center items-center px-4">.</span>Quality
							Bible teaching that inspires and challenges in an interactive way
						</li>
						<li>
							<span class="font-bold text-5xl justify-center items-center px-4">.</span>Time for
							children to share their ideas, experiences and build friendships.
						</li>
					</ul>
					<p class="px-6 py-2 text-gray-600 text-lg">We accommodate the following ages :-</p>
					<ul class="text-lg px-6">
						<li>
							<span class="font-bold text-5xl justify-center items-center px-4">.</span>
							<strong>Crèche at the (0 - 18months). </strong>
							<p class="px-12 py-2">
								We have crèche provision inside the church with their Mothers. In this space there
								are comfy sofas for feeding children as well as changing facilities.
							</p>
						</li>
						<li>
							<span class="font-bold text-5xl justify-center items-center px-4">.</span>
							<strong>Discoverers (2yrs - 5yrs). </strong>
							<p class="px-12 py-2">
								The children are registered when you bring them downstairs and are given a badge
								before going into the group. Parents are free to stay with their child until they
								are confident to be left alone.
							</p>
						</li>
						<li>
							<span class="font-bold text-5xl justify-center items-center px-4">.</span>
							<strong>An explorer (ages 6-9) </strong>
							<p class="px-12 py-2">
								We have a mix of free play, group games and craft activities and we also have a
								teaching time where we explore themes from the Bible through interactive
								storytelling and drama. We find creative ways to pray and worship and encourage
								children to share their stories and pray for each other.
							</p>
						</li>
					</ul>
				</details>
				<details class="w-full border rounded-lg animate-from-right">
					<summary class="px-4 py-6 bg-primary text-white text-xl rounded-t-lg"
						>Krew for Christ - K4C (ages 10-13)
					</summary>
					<div class="p-6 text-gray-600 text-lg">
						<p>
							We have a mix of small groups, team challenges, bible teaching (using drama,
							interviews, storytelling and media) and worship and prayer time that can be quiet and
							reflective or loud and active!
						</p>
					</div>
				</details>
			</div>
		</div>
	</div>
</section>

<section id="leadership" class="bg-gray-100 text-gray-800 min-h-screen py-20">
	<div class="bg-white py-24 sm:py-32 min-h-screen px-2">
		<div class="mx-auto grid max-w-7xl gap-x-8 gap-y-20 px-6 lg:px-8 xl:grid-cols-2">
			<div class="max-w-2xl">
				<h2 class="text-3xl font-bold tracking-tight text-gray-900 sm:text-5xl">Meet our Leader</h2>
				<article class="mt-6 text-lg leading-8 text-gray-600 animate-from-right">
					<strong>Pastor Hamaton Mwasi</strong> is the senior pastor at Life Outreach Church. He is passionate about winning the lost, 
					preparing believers for ministry and giving them an opportunity to serve. 
					He also partners and hosts missionaries to give them an opportunity to experience mission work in the following areas: -
					<ul>
						<li class="flex items-center p-4 gap-4">
							<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="green" class="size-8">
								<path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
							  </svg>
							  <span>Medical camps</span>
						</li>
						<li class="flex items-center p-4 gap-4">
							<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="green" class="size-8">
								<path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
							  </svg>
							  <span>Evangelism experiences</span>
						</li>
						<li class="flex items-center p-4 gap-4">
							<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="green" class="size-8">
								<path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
							  </svg>
							  <span>Leadership training</span>
						</li>
						<li class="flex items-center p-4 gap-4">
							<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="green" class="size-8">
								<path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
							  </svg>
							  <span>Construction of Churches</span>
						</li>
						<li class="flex items-center p-4 gap-4">
							<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="green" class="size-8">
								<path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
							  </svg>
							  <span>Conference</span>
						</li>
					</ul>
					<p>He is also a Certified & Accredited Mediator</p>
				</article>
			</div>
			<figure class="max-w-lg animate-from-left">
				<img class="h-auto max-w-full rounded-lg transform scale-x-[-1]" src="/pastor.webp" alt="leaders">
				<figcaption class="mt-2 text-sm text-center font-bold text-gray-500 dark:text-gray-400">Pastor Hamaton Mwasi</figcaption>
			</figure>
		</div>
	</div>
</section>

<section id="about-us" class="bg-gray-100 text-gray-800 min-h-screen py-20">
	<div class="max-w-6xl px-6 py-16 mx-auto space-y-12">
		<article class="space-y-2">
			<div class="space-y-6">
				<h1 class="text-4xl font-bold md:tracking-tight md:text-5xl flex justify-center">
					About Us
				</h1>
			</div>
			<div class="text-gray-800">
				<p class="tracking-widest">
					<strong>Life Outreach Church</strong> is a Christian church in the Evangelical Pentecostal
					tradition, located in Athi River on Mombasa Road opposite Green Park estate. Our desire is
					to be Christ's Church in this place: We desire our church to fulfil the
					<strong>GREAT COMMISSION</strong>
					of Jesus Christ by making disciples <strong>USING CREATIVE WAYS</strong>; build the church
					of Christ by <strong>DEVELOPING BELIEVERS TO SERVE</strong> and teaching them to use their
					gifts to <strong>HEAL THE SICK WORLD</strong>.
				</p>
				<p class="py-4">
					We gather each Sunday morning for worship at 10:30am to 12:45pm, during this time all Ages
					also gather at in their respective churches.
				</p>
			</div>
		</article>

		<div class="subsection">
			<div class="tab__container">
				<input type="radio" name="slider" id="mission" checked />
				<input type="radio" name="slider" id="core__values" />
				<input type="radio" name="slider" id="beliefs" />
				<nav>
					<div class="tabs">
						<label for="mission" class="mission">Our Mission</label>
						<label for="core__values" class="core__values">Core Values</label>
						<label for="beliefs" class="beliefs">Beliefs</label>
						<div class="slider"></div>
					</div>
					<ul class="content">
						<li class="mission">
							<div class="tab__scroll">
								<div class="mission flex flex-col md:flex-row gap-3">
									<div class="max-w-full sm:max-w-xs p-6 rounded-md shadow-md bg-gray-500 text-gray-50 flex-1">
										<img
											src="/praying-hands.webp"
											alt="praying hands"
											class="object-cover object-center w-full rounded-md h-72 bg-gray-500"
										/>
										<div class="mt-6 mb-2">
											<h2 class="text-xl font-semibold tracking-widest uppercase">Loving God</h2>
										</div>
										<p class="text-gray-100">
											Loving God enough to make disciples, teaching them to obey Christ, sending them
											to serve him
										</p>
									</div>
									<div class="max-w-full sm:max-w-xs p-6 rounded-md shadow-md bg-gray-500 text-gray-50 flex-1">
										<img
											src="/connecting-with-people.webp"
											alt="connecting with people"
											class="object-cover object-center w-full rounded-md h-72 bg-gray-500"
										/>
										<div class="mt-6 mb-2">
											<h2 class="text-xl font-semibold tracking-widest uppercase">Loving People</h2>
										</div>
										<p class="text-gray-100">
											Loving People enough to serve them, challenging and providing to them an
											opportunity to use their gifts
										</p>
									</div>
									<div class="max-w-full sm:max-w-xs p-6 rounded-md shadow-md bg-gray-500 text-gray-50 flex-1">
										<img
											src="/silhouette.webp"
											alt="silhouette of man standing with hands lifted and legs apart"
											class="object-cover object-center w-full rounded-md h-72 bg-gray-500"
										/>
										<div class="mt-6 mb-2">
											<h2 class="text-xl font-semibold tracking-widest uppercase">Healing Lives</h2>
										</div>
										<p class="text-gray-100"></p>
									</div>
								</div>
							</div>
						</li>
						<li class="core__values">
							<div class="tab__scroll">
								<div class="flex space-x-5 py-5">
									<div>
										<div
											class="flex justify-center items-center bg-blue-200 text-blue-500 font-bold text-2xl md:text-5xl rounded-full w-10 h-10 md:w-20 md:h-20"
										>
											<span>1</span>
										</div>
									</div>
									<div>
										<h4 class="text-lg font-semibold"><strong>Authentic God's Word</strong></h4>
										<div class="text-gray-600">
											In a generation where all goes, as a church we are specifically geared to
											presenting uncompromised true gospel and through teaching and preaching of the
											word (Exodus 19:7).
										</div>
									</div>
								</div>
								<div class="flex space-x-5 py-5">
									<div>
										<div
											class="flex justify-center items-center bg-red-200 text-red-500 font-bold text-2xl md:text-5xl rounded-full w-10 h-10 md:w-20 md:h-20"
										>
											<span>2</span>
										</div>
									</div>
									<div>
										<h4 class="text-lg font-semibold"><strong>Discipleship</strong></h4>
										<div class="text-gray-600">
											Making disciples is the core value in Life outreach church in fulfilling God's
											great commission; as a church we make this a priority by using the modern
											methods, programs and resources that the Lord have provided to us. We will be
											involve in this value in fulfilling the great commission (Mathew 28:19-20)
										</div>
									</div>
								</div>
								<div class="flex space-x-5 py-5">
									<div>
										<div
											class="flex justify-center items-center bg-green-200 text-green-500 font-bold text-2xl md:text-5xl rounded-full w-10 h-10 md:w-20 md:h-20"
										>
											<span>3</span>
										</div>
									</div>
									<div>
										<h4 class="text-lg font-semibold"><strong>Relationships</strong></h4>
										<div class="text-gray-600">
											Healthy Relationships cut across all sphere: marriage, family, community and
											congregation. As a church we invest our resources to cultivate genuine
											relationships beginning from the family unit to church.
										</div>
									</div>
								</div>
								<div class="flex space-x-5 py-5">
									<div>
										<div
											class="flex justify-center items-center bg-amber-200 text-amber-500 font-bold text-2xl md:text-5xl rounded-full w-10 h-10 md:w-20 md:h-20"
										>
											<span>4</span>
										</div>
									</div>
									<div>
										<h4 class="text-lg font-semibold"><strong>Prayer & Worship</strong></h4>
										<div class="text-gray-600">
											We are geared in bringing Christians to worship the Lord and trust God to answer
											their prayers, as a church we bring worship into reality through songs and
											prayer.
										</div>
									</div>
								</div>
								<div class="flex space-x-5 py-5">
									<div>
										<div
											class="flex justify-center items-center bg-purple-200 text-purple-500 font-bold text-2xl md:text-5xl rounded-full w-10 h-10 md:w-20 md:h-20"
										>
											<span>5</span>
										</div>
									</div>
									<div>
										<h4 class="text-lg font-semibold"><strong>Healing</strong></h4>
										<div class="text-gray-600">
											We deliberately focus in the healing ministry, through prayer and developing
											programs which will bring the holistic healing to a Christian and their
											families.
										</div>
									</div>
								</div>
							</div>
						</li>
						<li class="beliefs px-4">
							<div class="tab__scroll">
								<div class="text-lg font-bold">
									We believe in the 16 tenets of faith of Pentecostal Congregation.
								</div>
								<div class="numbered-paragraphs">
									<p>The Bible is inspired by God.</p>
									<p>
										There is one true God, who has revealed himself as having always existed without
										any outside cause or agent bringing Him into being.
									</p>
									<p>
										The Lord Jesus Christ is fully God. He has always existed and He too is without
										beginning or end.
									</p>
									<p>
										Mankind was created good and upright, but by willful choice ignored God's
										instructions and fell from innocence and goodness and thereby incurred not only
										physical death but also spiritual death which is separation from God.
									</p>
									<p>
										The Salvation of Mankind – salvation is the deliverance from spiritual death and
										enslavement by sin. God provides salvation for all who believe and accept His
										free offer of forgiveness through the blood of Jesus Christ, who died on the
										cross.
									</p>
									<p>
										The ordinances of the church are water baptism (immersion in water not
										sprinkling), and Holy Communion (the Lord's Supper consisting of bread and the
										fruit of the vine, as a memorial of Christ's suffering and death).
									</p>
									<p>
										The Baptism of the Holy Spirit – the baptism of the Holy Spirit is separate from
										salvation, and follows the new birth experience.
									</p>
									<p>
										The initial physical evidence of the baptism in the Holy Spirit – this baptism
										is accompanied by the initial physical sign of speaking in other tongues
										(unlearned language) as the Spirit of God gives them audible expression.
									</p>
									<p>
										Sanctification – this is an act of separating ourselves from evil and
										identifying with things that are good, upright, and morally pure.
									</p>
									<p>
										The church and its mission – the church consists of people who have placed their
										faith in Jesus Christ and has no boundaries as to age, race, gender, or
										denomination. Its mission is to seek and save people who are lost in sin.
									</p>
									<p>
										The ministry – it is a response to a divine call which is scripturally ordained
										in the Bible. This should lead the church in evangelization of the world,
										worship of God and building a body of believers conforming to the life of
										Christ.
									</p>
									<p>
										Divine healing – it is an integral part of the gospel. Deliverance from sickness
										is provided in the atonement. Healing is a privilege of all believers.
									</p>
									<p>
										The blessed hope – all Christians who have died will one day rise from their
										graves and will meet the Lord in the air. Christians who have not yet died will
										be ruptured or caught up with them, to be with the Lord.
									</p>
									<p>
										The millennial reign of Christ – the second coming of Christ include the rapture
										of all Christians, which is our blessed hope , followed by the visible return of
										Christ with His saints to reign on the earth for 1000 years.
									</p>
									<p>
										The final judgment – there will be a final judgment in which the wicked dead –
										those who have died without accepting Christ's salvation – will be raised and
										judged according to the way they lived.
									</p>
									<p>
										The new heavens and the new earth – according to God's promise, we look for new
										heavens and a new earth, where righteousness will dwell and reign forever.
									</p>
								</div>
							</div>
						</li>
					</ul>
				</nav>
			</div>
		</div>
	</div>
</section>

<section id="contact" class="bg-gray-800 text-gray-50 pt-20 pb-6">
	<div class="grid max-w-6xl grid-cols-1 px-6 mx-auto lg:px-8 md:grid-cols-2 md:divide-x">
		<div class="py-6 md:py-0 md:px-6">
			<h1 class="text-4xl font-bold">Get in touch</h1>
			<p class="pt-2 pb-4 text-gray-400">
				Life Outreach Church is a Pentecostal faith, located in Athi River on Mombasa road
				immediately after Green park estate.
			</p>
			<p class="pt-2 pb-4">Fill in the form to start a conversation</p>
			<div class="space-y-4">
				<p class="flex items-center">
					<svg
						xmlns="http://www.w3.org/2000/svg"
						viewBox="0 0 20 20"
						fill="currentColor"
						class="w-5 h-5 mr-2 sm:mr-6"
					>
						<path
							fill-rule="evenodd"
							d="M5.05 4.05a7 7 0 119.9 9.9L10 18.9l-4.95-4.95a7 7 0 010-9.9zM10 11a2 2 0 100-4 2 2 0 000 4z"
							clip-rule="evenodd"
						></path>
					</svg>
					<span>Athi River, Eastern Province, Kenya</span>
				</p>
				<p class="flex items-center">
					<svg
						xmlns="http://www.w3.org/2000/svg"
						viewBox="0 0 20 20"
						fill="currentColor"
						class="w-5 h-5 mr-2 sm:mr-6"
					>
						<path
							d="M2 3a1 1 0 011-1h2.153a1 1 0 01.986.836l.74 4.435a1 1 0 01-.54 1.06l-1.548.773a11.037 11.037 0 006.105 6.105l.774-1.548a1 1 0 011.059-.54l4.435.74a1 1 0 01.836.986V17a1 1 0 01-1 1h-2C7.82 18 2 12.18 2 5V3z"
						></path>
					</svg>
					<span>0796 335047</span>
				</p>
				<p class="flex items-center">
					<svg xmlns="http://www.w3.org/2000/svg" 
						viewBox="0 0 20 20"
						fill="white"
						class="w-5 h-5 mr-2 sm:mr-6"
						><path clip-rule="evenodd" d="m18.403 5.633c-1.695-1.697-3.949-2.632-6.35-2.633-4.948 0-8.976 4.027-8.978 8.977 0 1.582.413 3.126 1.198 4.488l-1.273 4.651 4.759-1.249c1.312.715 2.788 1.092 4.29 1.093h.004c4.947 0 8.975-4.027 8.977-8.977 0-2.398-.932-4.653-2.627-6.35m-6.35 13.812h-.003c-1.339-.001-2.652-.36-3.798-1.041l-.272-.162-2.824.741.753-2.753-.177-.282c-.747-1.188-1.141-2.561-1.141-3.971.002-4.114 3.349-7.461 7.465-7.461 1.993.001 3.866.778 5.275 2.188 1.408 1.411 2.184 3.285 2.183 5.279-.002 4.114-3.349 7.462-7.461 7.462m4.093-5.589c-.225-.113-1.327-.655-1.533-.73-.205-.075-.354-.112-.504.112s-.58.729-.711.879-.262.168-.486.056-.947-.349-1.804-1.113c-.667-.595-1.117-1.329-1.248-1.554s-.014-.346.099-.458c.101-.1.224-.262.336-.393s.149-.224.224-.374.038-.281-.019-.393c-.056-.113-.505-1.217-.692-1.666-.181-.435-.366-.377-.504-.383-.13-.006-.28-.008-.429-.008-.15 0-.393.056-.599.28-.206.225-.785.767-.785 1.871s.804 2.171.916 2.321 1.582 2.415 3.832 3.387c.536.231.954.369 1.279.473.537.171 1.026.146 1.413.089.431-.064 1.327-.542 1.514-1.066s.187-.973.131-1.067-.207-.151-.43-.263" fill-rule="evenodd"/></svg>
					<span>0796 335047</span>
				</p>
				<p class="flex items-center">
					<svg
						xmlns="http://www.w3.org/2000/svg"
						viewBox="0 0 20 20"
						fill="currentColor"
						class="w-5 h-5 mr-2 sm:mr-6"
					>
						<path d="M2.003 5.884L10 9.882l7.997-3.998A2 2 0 0016 4H4a2 2 0 00-1.997 1.884z"></path>
						<path d="M18 8.118l-8 4-8-4V14a2 2 0 002 2h12a2 2 0 002-2V8.118z"></path>
					</svg>
					<span>info@lifeoutreach.church</span>
				</p>
			</div>
			<div class="flex gap-2 pt-4">
		<div class="flex justify-center">
			<a target="_blank" href="https://www.facebook.com/locathiriver/" aria-label="facebook icon">
				<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 48 48" width="48px" height="48px">
					<circle style="fill:#039BE5;" cx="24" cy="24" r="19"/>
						<g>
							<path style="fill:#FFFFFF;" d="M26.572,29.036h4.917l0.772-4.995h-5.69v-2.73c0-2.075,0.678-3.915,2.619-3.915h3.119v-4.359c-0.548-0.074-1.707-0.236-3.897-0.236c-4.573,0-7.254,2.415-7.254,7.917v3.323h-4.701v4.995h4.701v13.729C22.089,42.905,23.032,43,24,43c0.875,0,1.729-0.08,2.572-0.194V29.036z"/>
						</g>
				</svg>
			</a>
		</div>
		<div class="flex justify-center">
			<a target="_blank" href="https://api.whatsapp.com/send/?phone=254796335047&text&type=phone_number&app_absent=0" aria-label="whatsapp icon">
				<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 48 48" width="48px" height="48px"><path style="fill:#FFFFFF;" d="M4.868,43.303l2.694-9.835C5.9,30.59,5.026,27.324,5.027,23.979C5.032,13.514,13.548,5,24.014,5c5.079,0.002,9.845,1.979,13.43,5.566c3.584,3.588,5.558,8.356,5.556,13.428c-0.004,10.465-8.522,18.98-18.986,18.98c-0.001,0,0,0,0,0h-0.008c-3.177-0.001-6.3-0.798-9.073-2.311L4.868,43.303z"/><g><path style="fill:#FFFFFF;" d="M4.868,43.803c-0.132,0-0.26-0.052-0.355-0.148c-0.125-0.127-0.174-0.312-0.127-0.483l2.639-9.636c-1.636-2.906-2.499-6.206-2.497-9.556C4.532,13.238,13.273,4.5,24.014,4.5c5.21,0.002,10.105,2.031,13.784,5.713c3.679,3.683,5.704,8.577,5.702,13.781c-0.004,10.741-8.746,19.48-19.486,19.48c-3.189-0.001-6.344-0.788-9.144-2.277l-9.875,2.589C4.953,43.798,4.911,43.803,4.868,43.803z"/><path style="fill:#CFD8DC;" d="M24.014,5c5.079,0.002,9.845,1.979,13.43,5.566c3.584,3.588,5.558,8.356,5.556,13.428c-0.004,10.465-8.522,18.98-18.986,18.98h-0.008c-3.177-0.001-6.3-0.798-9.073-2.311L4.868,43.303l2.694-9.835C5.9,30.59,5.026,27.324,5.027,23.979C5.032,13.514,13.548,5,24.014,5 M24.014,42.974C24.014,42.974,24.014,42.974,24.014,42.974C24.014,42.974,24.014,42.974,24.014,42.974 M24.014,42.974C24.014,42.974,24.014,42.974,24.014,42.974C24.014,42.974,24.014,42.974,24.014,42.974 M24.014,4C24.014,4,24.014,4,24.014,4C12.998,4,4.032,12.962,4.027,23.979c-0.001,3.367,0.849,6.685,2.461,9.622l-2.585,9.439c-0.094,0.345,0.002,0.713,0.254,0.967c0.19,0.192,0.447,0.297,0.711,0.297c0.085,0,0.17-0.011,0.254-0.033l9.687-2.54c2.828,1.468,5.998,2.243,9.197,2.244c11.024,0,19.99-8.963,19.995-19.98c0.002-5.339-2.075-10.359-5.848-14.135C34.378,6.083,29.357,4.002,24.014,4L24.014,4z"/></g><path style="fill:#40C351;" d="M35.176,12.832c-2.98-2.982-6.941-4.625-11.157-4.626c-8.704,0-15.783,7.076-15.787,15.774c-0.001,2.981,0.833,5.883,2.413,8.396l0.376,0.597l-1.595,5.821l5.973-1.566l0.577,0.342c2.422,1.438,5.2,2.198,8.032,2.199h0.006c8.698,0,15.777-7.077,15.78-15.776C39.795,19.778,38.156,15.814,35.176,12.832z"/><path style="fill-rule:evenodd;clip-rule:evenodd;fill:#FFFFFF;" d="M19.268,16.045c-0.355-0.79-0.729-0.806-1.068-0.82c-0.277-0.012-0.593-0.011-0.909-0.011c-0.316,0-0.83,0.119-1.265,0.594c-0.435,0.475-1.661,1.622-1.661,3.956c0,2.334,1.7,4.59,1.937,4.906c0.237,0.316,3.282,5.259,8.104,7.161c4.007,1.58,4.823,1.266,5.693,1.187c0.87-0.079,2.807-1.147,3.202-2.255c0.395-1.108,0.395-2.057,0.277-2.255c-0.119-0.198-0.435-0.316-0.909-0.554s-2.807-1.385-3.242-1.543c-0.435-0.158-0.751-0.237-1.068,0.238c-0.316,0.474-1.225,1.543-1.502,1.859c-0.277,0.317-0.554,0.357-1.028,0.119c-0.474-0.238-2.002-0.738-3.815-2.354c-1.41-1.257-2.362-2.81-2.639-3.285c-0.277-0.474-0.03-0.731,0.208-0.968c0.213-0.213,0.474-0.554,0.712-0.831c0.237-0.277,0.316-0.475,0.474-0.791c0.158-0.317,0.079-0.594-0.04-0.831C20.612,19.329,19.69,16.983,19.268,16.045z"/></svg>
			</a>
		</div>
	</div>
		</div>
		<form class="flex flex-col py-6 space-y-6 md:py-0 md:px-6" onsubmit={sendToWhatsApp}>
			<label class="block">
				<span class="mb-1">Full name</span>
				<input
					type="text"
					placeholder="Jina Langu"
					bind:value={contactName}
					required
					class="block w-full rounded-md shadow-sm focus:ring focus:ring-opacity-75 focus:ring-primary-light bg-gray-600 p-2 text-white placeholder-gray-300"
				/>
			</label>
			<label class="block">
				<span class="mb-1">Message</span>
				<textarea
					rows="3"
					bind:value={contactMessage}
					required
					class="block w-full rounded-md focus:ring focus:ring-opacity-75 focus:ring-primary-light bg-gray-600 p-2 text-white placeholder-gray-300"
				></textarea>
			</label>
			<button
				type="submit"
				class="self-center px-8 py-3 text-lg rounded focus:ring hover:ring focus:ring-opacity-75 bg-primary-light text-gray-100 focus:ring-primary-light hover:ring-primary-light"
				>Continue to WhatsApp</button
			>
		</form>
	</div>
	<div class="flex justify-center px-4 pb-2 mx-auto min-w-full">
		<iframe
			src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d13415.689564339367!2d37.00280959213042!3d-1.4682508564387338!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x182f756764eb9785%3A0xfd9729a61105f000!2sLife%20Outreach%20Church!5e0!3m2!1sen!2ske!4v1718039771606!5m2!1sen!2ske"
			width="600"
			height="450"
			style="border:0;"
			allowfullscreen
			loading="lazy"
			referrerpolicy="no-referrer-when-downgrade"
			title="map"
		></iframe>
	</div>
</section>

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

	.dancing-script-hand {
		font-family: 'Dancing Script', cursive;
	}

	.subsection {
		display: flex;
		justify-content: center;
		padding-bottom: 3rem;
	}

	.tab__container {
		width: 100%;
		background-color: white;
		padding: 1rem;
		border-radius: 15px;
		box-shadow: 0 0 8px rgba(0, 0, 0, 0.2);
	}

	.tab__container nav {
		position: relative;
		width: 100%;
		display: flex;
		flex-direction: column;
	}

	.tabs {
		position: relative;
		display: flex;
		width: 100%;
		margin-bottom: 1rem;
	}

	.tab__container nav label {
		position: relative;
		flex: 1 1 0;
		display: flex;
		align-items: center;
		justify-content: center;
		min-height: 44px;
		padding: 0.5rem 0.25rem;
		text-align: center;
		line-height: 1.2;
		cursor: pointer;
		font-size: 0.875rem;
		font-weight: 600;
		z-index: 1;
	}

	.slider {
		position: absolute;
		inset: 0;
		pointer-events: none;
	}

	.slider::after {
		content: '';
		width: 33.333%;
		height: 100%;
		background-color: var(--site-background-color);
		position: absolute;
		top: 0;
		left: 0;
		border-radius: 25px;
		z-index: 0;
		transition: left 0.3s ease;
	}

	#mission:checked ~ nav .slider::after {
		left: 0%;
	}
	#core__values:checked ~ nav .slider::after {
		left: 33.333%;
	}
	#beliefs:checked ~ nav .slider::after {
		left: 66.666%;
	}

	#mission:checked ~ nav label.mission {
		color: white;
	}
	#core__values:checked ~ nav label.core__values {
		color: white;
	}
	#beliefs:checked ~ nav label.beliefs {
		color: white;
	}

	.tab__container ul.content {
		position: relative;
		width: 100%;
	}

	.tab__container li {
		display: none;
		width: 100%;
	}

	.tab__scroll {
		max-height: 60vh;
		overflow-y: auto;
		padding-right: 0.25rem;
	}

	#mission:checked ~ nav ul li.mission {
		display: block;
	}
	#core__values:checked ~ nav ul li.core__values {
		display: block;
	}
	#beliefs:checked ~ nav ul li.beliefs {
		display: block;
	}

	input[type='radio'] {
		display: none;
	}

	@media (min-width: 768px) {
		.subsection {
			padding-bottom: 4rem;
		}

		.tab__container {
			padding: 1.5rem;
		}

		.tab__container nav label {
			min-height: 52px;
			font-size: 1rem;
		}

		.tab__scroll {
			max-height: 600px;
		}
	}

	/* ── Responsive Banner Background ── */
	#dynamic-background {
		background-image: var(--bg-portrait);
		background-size: cover;
		background-position: top center;
	}

	@media (min-width: 768px) {
		#dynamic-background {
			background-image: var(--bg-landscape);
			background-position: center;
		}
	}

	.numbered-paragraphs {
		counter-reset: paragraph-counter;
	}

	.numbered-paragraphs p {
		counter-increment: paragraph-counter;
		position: relative;
		padding-left: 50px;
		padding-bottom: 20px;
		padding-top: 20px;
	}

	.numbered-paragraphs p::before {
		content: counter(paragraph-counter);
		position: absolute;
		left: 0;
		background-color: var(--site-background-color);
		padding: 12px 15px;
		color: white;
		border-radius: 100%;
		align-items: center;
		justify-content: center;
	}

	details[open] summary ~ * {
		animation: sweep 0.75s ease-in-out;
	}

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
