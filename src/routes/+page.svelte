<script>
    import Typewriter from 'svelte-typewriter'
</script>

<section id="home">
  <div class="hero min-h-screen bg-[url('/praise-worship.webp')] bg-cover bg-no-repeat" >
      <div class="hero-overlay bg-opacity-60"></div>
      <div class="hero-content text-center text-neutral-content">
        <div class="max-w-4xl">
          <h1 class="mb-5 text-7xl font-bold">Life Outreach Church</h1>
          <div class="mb-10 text-5xl">
            <Typewriter interval={150} mode="loop" delay={1000} >
                <p>Loving God.</p>
                <p>Loving People.</p>
                <p>Healing Lives.</p>
            </Typewriter>
          </div>
          <a href="#contact" class="btn btn-outline border-0 bg-[#740d0d] hover:bg-[#8e1515] text-white ">Reach Out</a>
        </div>
      </div>
  </div>
</section>

<section id="contact">
  <div class="min-h-screen bg-white">
    <h1>This is the Contact Section</h1>
  </div>
</section>
