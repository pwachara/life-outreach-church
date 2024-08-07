<script>
	import { onMount } from 'svelte';
	import Typewriter from 'svelte-typewriter';
	import dayjs from 'dayjs';
	import advancedFormat from 'dayjs/plugin/advancedFormat';
	import { PUBLIC_BASE_URL } from '$env/static/public'

	dayjs.extend(advancedFormat);

	export let data;

	const { banner, events } = data;

	onMount(() => {
		const bannerURL = PUBLIC_BASE_URL + '/api/files/' + banner?.collectionId + '/' + banner?.id + '/' + banner?.image;

		const bgElement = document.getElementById('dynamic-background');

		if (bgElement) {
			bgElement.style.backgroundImage = `url('${bannerURL}')`;
		}
	});
</script>

<svelte:head>
	<title>Life Outreach Church, Athi River Nairobi</title>
	<meta name="description" content="Name: Life Outreach Church">
	<meta name="description" content="About Us: Life Outreach Church is a Christian church in the Evangelical Pentecostal tradition, located in Athi River on Mombasa Road opposite Green Park estate, Nairobi">
	<meta name="description" content="Mission: Loving God, Loving People, Healing Lives">
	<meta name="description" content="Core Values: Authentic God’s Word, Discipleship, Relationships, Prayer & Worship, Healing">
	<meta name="description" content="Lunch Hour Fellowship: Weekdays 12.00 p.m. - 1.30 p.m.">
	<meta name="description" content="Main Service: Sundays 10.30 a.m. - 12.30 p.m.">
	<meta name="description" content="Children's Service: Sundays 10.30 a.m. - 12.30 p.m.">
	<meta name="description" content="Leadership: Pastor Hamaton Mwasi">
	<meta name="description" content="Ministries: Pulpit Groups, Christ's Daughters, Wise Men, Children Church, Krew for Christ">
</svelte:head>

<section id="home">
	{#if banner}
		<div
			id="dynamic-background"
			class="hero min-h-[100dvh] min-w-full bg-center bg-no-repeat object-scale-down w-full"
		></div>
	{:else}
		<div class="hero min-h-screen bg-[url('/praise-worship.webp')] bg-cover bg-no-repeat">
			<div class="hero-overlay bg-opacity-60"></div>
			<div class="hero-content text-center text-neutral-content">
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
						class="btn btn-outline border-0 bg-[#740d0d] hover:bg-[#8e1515] text-white"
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
		<div class="card space-4 p-4 shadow-md bg-gray-200 w-full">
			<div class="space-y-2">
				<img
					src="/nrsv-bible.webp"
					alt="bible"
					class="object-cover rounded-md w-full h-60 sm:h-96"
				/>
				<div class="flex items-center text-lg">
					<span>Lunch Hour Fellowship</span>
				</div>
			</div>
			<div class="space-y-2">
				<div class="block">
					<h3 class="text-xl font-semibold text-gray-800">Weekdays: 12.00 p.m. - 1.30 p.m.</h3>
				</div>
				<p class="leading-snug text-gray-800 bg-gray-100 p-4 rounded-md">
					Join us every weekday for a midday break of fellowship and prayer. Every lunch hour we
					gather together to share testimonies, uplift one another, and seek the face of God through
					the power of prayer. Come, join us for an enriching experience as we journey together in
					faith.
				</p>
			</div>
		</div>
		<div class="card space-4 p-4 shadow-md bg-gray-200 w-full">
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
		<div class="card space-4 p-4 shadow-md bg-gray-200 w-full">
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
					class="text-center sm:text-left mb-6 before:block before:w-56 before:h-3 before:mb-5 before:rounded-md before:mx-auto sm:before:mx-0 before:bg-[#91202b]"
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
					{#each events as event (event.id)}
						<div
							class="flex flex-col sm:relative sm:before:absolute sm:before:top-2 sm:before:w-4 sm:before:h-4 sm:before:rounded-full sm:before:left-[-35px] sm:before:z-[1] before:bg-[#91202b]"
						>
							<h3 class="text-xl font-semibold tracking-wide mb-6">{event.name}</h3>
							<time class="text-xs tracking-wide uppercase text-gray-500"
								><span class={dayjs(event.date).diff(dayjs()) > 0? "bg-green-200 font-bold rounded-xl p-2" :"bg-red-200 font-bold rounded-xl p-2"}>{dayjs(event.date).format('Do MMMM YYYY')}</span></time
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
				<details class="w-full border rounded-lg">
					<summary class="px-4 py-6 bg-[#740d0d] text-white text-xl rounded-t-lg"
						>Pulpit Groups (PG’S)</summary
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
				<details class="w-full border rounded-lg">
					<summary class="px-4 py-6 bg-[#740d0d] text-white text-xl rounded-t-lg"
						>Christ's Daughter (Ladies Ministry)</summary
					>
					<p class="p-6 text-gray-600 text-lg">
						Our Ladies ministry vision is to nurture, encourage, and equip ladies to grow in Christ
						likeness and to serve God through their gifts and talents.
					</p>
					<div class="px-6 text-gray-600 text-lg font-semibold">Objectives:</div>
					<ul class="px-8 py-6 text=gray-600 text-lg">
						<li>1) Spiritual Growth – By studying God’s word and prayer</li>
						<li>
							2) Service – By reaching out to one another and the community with the love of Christ
						</li>
						<li>3) Mentorship and Coaching – to teach and encourage younger ladies</li>
						<li>4) Fellowship – provide forums for sharing, encouraging and equipping</li>
					</ul>
					<div class="px-6 text-gray-600 text-lg font-semibold">Yearly Events</div>
					<ul class="px-8 py-6 text=gray-600 text-lg">
						<li>1) March - Visiting the Needy e.g. Children Homes, Ladies prison</li>
						<li>2) July – Christ daughter’s conference. (Ladies conference)</li>
						<li>3) November (Social Awareness) – Visiting FGM affected community e.g Kajiado.</li>
						<li>4) Monthly Ladies Fellowship – First Saturday of the Month</li>
					</ul>
				</details>
				<details class="w-full border rounded-lg">
					<summary class="px-4 py-6 bg-[#740d0d] text-white text-xl rounded-t-lg"
						>Wise Men (Men Ministry)</summary
					>
					<p class="p-6 text-gray-600 text-2xl dancing-script-hand font-semibold">
						“Be watchful, stand firm in the faith, act like men, be strong. Let all that you do be
						done in love.”
						<span class="p-2">1 Corinthians 16:13-14</span>
					</p>
					<div class="px-6 py-2 text-gray-600 text-lg">
						Wise Men’s Ministry exists to produce Christ-like men who give their lives to be leaders
						in the Church, the home, and the community. It is our desire that the men of the church
						would embrace their God given responsibility of sacrificial leadership and through the
						preaching of God’s word, prayer, discipleship, and service we will equip each man with
						the tools necessary to accomplish this task. When God’s role for a man is fulfilled the
						way He designed it to function, great things can be achieved for His glory.
					</div>
					<div class="px-6 py-2 text-gray-600 text-lg">
						It is here we provide opportunities for men to establish a friendship, fellowship,
						minister, and have fun. In addition to the above activities are the following: Bible
						Studies, men's breakfast and dinners, camp-outs, special men’s outings, swimming and
						barbecue nights.
					</div>
				</details>
			</div>
			<div class="space-y-4 lg:col-span-6 hover:cursor-pointer">
				<details class="w-full border rounded-lg">
					<summary class="px-4 py-6 bg-[#740d0d] text-white text-xl rounded-t-lg"
						>Children Church</summary
					>
					<p class="p-6 text-gray-600 text-2xl dancing-script-hand font-semibold">
						"Train up a child in the way he should go, And when he is old he will not depart from
						it."
						<span class="p-2">Proverbs 6:22</span>
					</p>
					<div class="px-6 py-2 text-gray-600 text-lg">
						We are passionate about our children, and have a fun-packed, thriving children’s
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
							<strong>Discoverers (2yrs – 5yrs). </strong>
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
				<details class="w-full border rounded-lg">
					<summary class="px-4 py-6 bg-[#740d0d] text-white text-xl rounded-t-lg"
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
				<article class="mt-6 text-lg leading-8 text-gray-600">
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
			<figure class="max-w-lg">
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

		<div class="subsection min-h-screen">
			<div class="tab__container">
				<input type="radio" name="slider" id="mission" checked />
				<input type="radio" name="slider" id="core__values" />
				<input type="radio" name="slider" id="beliefs" />
				<nav>
					<label for="mission" class="mission text-xs md:text-base mt-2 md:mt-5">Our Mission</label>
					<label for="core__values" class="core__values text-xs md:text-base mt-2 md:mt-5">Core Values</label>
					<label for="beliefs" class="beliefs text-xs md:text-base mt-2 md:mt-5">Beliefs</label>

					<div class="slider"></div>
					<ul class="content">
						<li class="mission">
							<div style="height: 600px; overflow-y: scroll; ">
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
									<div class="mmax-w-full sm:max-w-xs p-6 rounded-md shadow-md bg-gray-500 text-gray-50 flex-1">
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
							<div style="height: 600px; overflow-y: scroll; ">
								<div class="flex space-x-5 py-5">
									<div>
										<div
											class="flex justify-center items-center bg-blue-200 text-blue-500 font-bold text-2xl md:text-5xl rounded-full w-10 h-10 md:w-20 md:h-20"
										>
											<span>1</span>
										</div>
									</div>
									<div>
										<h4 class="text-lg font-semibold"><strong>Authentic God’s Word</strong></h4>
										<div class="dark:text-gray-600">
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
										<div class="dark:text-gray-600">
											Making disciples is the core value in Life outreach church in fulfilling God’s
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
										<div class="dark:text-gray-600">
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
										<div class="dark:text-gray-600">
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
										<div class="dark:text-gray-600">
											We deliberately focus in the healing ministry, through prayer and developing
											programs which will bring the holistic healing to a Christian and their
											families.
										</div>
									</div>
								</div>
							</div>
						</li>
						<li class="beliefs px-4">
							<div style="height: 600px; overflow-y: scroll; ">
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
										Mankind was created good and upright, but by willful choice ignored God’s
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
										sprinkling), and Holy Communion (the Lord’s Supper consisting of bread and the
										fruit of the vine, as a memorial of Christ’s suffering and death).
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
										those who have died without accepting Christ’s salvation – will be raised and
										judged according to the way they lived.
									</p>
									<p>
										The new heavens and the new earth – according to God’s promise, we look for new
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

<section id="contact" class=" bg-gray-800 text-gray-50 min-h-screen py-20">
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
					<span>0725 650253</span>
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
		</div>
		<form class="flex flex-col py-6 space-y-6 md:py-0 md:px-6">
			<label class="block">
				<span class="mb-1">Full name</span>
				<input
					type="text"
					placeholder="Jina Langu"
					class="block w-full rounded-md shadow-sm focus:ring focus:ring-opacity-75 focus:ring-[#91202b] bg-gray-600 p-2"
				/>
			</label>
			<label class="block">
				<span class="mb-1">Email address</span>
				<input
					type="email"
					placeholder="jina@langu.com"
					class="block w-full rounded-md shadow-sm focus:ring focus:ring-opacity-75 focus:ring-[#91202b] bg-gray-600 p-2"
				/>
			</label>
			<label class="block">
				<span class="mb-1">Message</span>
				<textarea
					rows="3"
					class="block w-full rounded-md focus:ring focus:ring-opacity-75 focus:ring-[#91202b] bg-gray-600 p-2"
				></textarea>
			</label>
			<button
				type="button"
				class="self-center px-8 py-3 text-lg rounded focus:ring hover:ring focus:ring-opacity-75 bg-[#91202b] text-gray-100 focus:ring-[#91202b] hover:ring-[#91202b]"
				>Submit</button
			>
		</form>
	</div>
	<div class="flex justify-center p-16 mx-auto min-w-full h-full">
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
		/*align-items: center;*/
		justify-content: center;
		height: 1024px;
		/** height: max-content;*/
	}

	.tab__container {
		height: 768px;
		width: 100%;
		background-color: white;
		padding: 5px 10px;
		border-radius: 15px;
		display: flex;
		align-items: center;
		justify-content: center;
		flex-direction: column;
		box-shadow: 0 0 8px rgba(0, 0, 0, 0.2);
	}

	.tab__container nav {
		position: relative;
		height: 100vh;
		width: 80%;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	.tab__container li {
		position: absolute;
		top: 10%;
		left: 10px;
		display: none;
	}

	.tab__container nav label {
		position: relative;
		display: block;
		height: 100%;
		width: 33.3%;
		text-align: center;
		line-height: 30px;
		/* margin-top: 20px; */
		cursor: pointer;
		font-size: 17px;
		font-weight: 600;
		z-index: 1;
	}
	.slider::after {
		content: '';
		width: 33.3%;
		height: 60px;
		background-color: var(--site-background-color);
		position: absolute;
		top: 0;
		left: 0;
		border-radius: 25px;
		z-index: 0;
		transition: all 0.3s ease;
	}

	#mission:checked ~ nav .slider::after {
		left: 0%;
	}
	#core__values:checked ~ nav .slider::after {
		left: 33.3%;
	}
	#beliefs:checked ~ nav .slider::after {
		left: 66.6%;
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

	#mission:checked ~ nav ul li.mission {
		display: block;
		z-index: 2;
	}
	#core__values:checked ~ nav ul li.core__values {
		display: block;
		z-index: 2;
	}
	#beliefs:checked ~ nav ul li.beliefs {
		display: block;
		z-index: 2;
		overflow: hidden;
	}

	input[type='radio'] {
		display: none;
	}

	.numbered-paragraphs {
		counter-reset: paragraph-counter; /* Initialize the counter */
	}

	.numbered-paragraphs p {
		counter-increment: paragraph-counter; /* Increment the counter for each p element */
		position: relative; /* Create a positioning context */
		padding-left: 50px; /* Add space for the number */
		padding-bottom: 20px;
		padding-top: 20px;
	}

	.numbered-paragraphs p::before {
		content: counter(paragraph-counter); /* Add the counter before each p element */
		position: absolute; /* Position the counter absolutely within the p element */
		left: 0; /* Align the counter to the left */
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
