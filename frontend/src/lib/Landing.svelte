<script>
    import { navigate } from "svelte-routing";
    import { onMount } from 'svelte';

    let event = null;
    let siteSettings = null;
    let loading = true;
    let benefits = [];
    let pageStatus = 'open'; // 'open', 'coming_soon', 'closed', 'inactive'

    onMount(async () => {
        try {
            const [resEvent, resSite] = await Promise.all([
                fetch('http://localhost:8085/api/event'),
                fetch('http://localhost:8085/api/site-settings')
            ]);
            if (resEvent.ok) {
                event = await resEvent.json();
                try { benefits = JSON.parse(event.benefits || '[]'); } catch { benefits = []; }
                
                // Determine page status
                if (!event.is_active) {
                    pageStatus = 'inactive';
                } else {
                    const now = new Date();
                    if (event.ticket_start) {
                        const start = new Date(event.ticket_start);
                        if (now < start) { pageStatus = 'coming_soon'; }
                    }
                    if (event.ticket_close) {
                        const close = new Date(event.ticket_close);
                        if (now > close) { pageStatus = 'closed'; }
                    }
                }
            }
            if (resSite.ok) {
                siteSettings = await resSite.json();
            }
        } catch (e) {
            console.error(e);
        }
        loading = false;
    });

    $: formattedPrice = event ? new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', minimumFractionDigits: 0 }).format(event.price) : '';
    $: bgUrl = siteSettings?.bg_image_url || event?.flyer_url || '';
</script>

<style>
    .page-wrapper {
        position: relative;
        min-height: 100vh;
        overflow: hidden;
    }
    .bg-blur {
        position: fixed;
        top: 0; left: 0; right: 0; bottom: 0;
        background-size: cover;
        background-position: center;
        filter: blur(40px) brightness(0.25);
        transform: scale(1.2);
        z-index: -2;
    }
    .bg-overlay {
        position: fixed;
        top: 0; left: 0; right: 0; bottom: 0;
        background: linear-gradient(180deg, rgba(11,15,25,0.6) 0%, rgba(11,15,25,0.85) 40%, rgba(11,15,25,0.95) 100%);
        z-index: -1;
    }

    .navbar {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 16px 40px;
        background: rgba(11, 15, 25, 0.75);
        backdrop-filter: blur(16px);
        border-bottom: 1px solid rgba(255,255,255,0.06);
        position: sticky;
        top: 0;
        z-index: 100;
    }
    .navbar-brand {
        font-family: var(--font-accent);
        font-size: 1rem;
        color: var(--color-primary);
        text-transform: uppercase;
        letter-spacing: 2px;
    }
    .navbar-links {
        display: flex;
        gap: 24px;
        align-items: center;
    }
    .navbar-links a {
        color: var(--color-text-muted);
        text-decoration: none;
        font-size: 0.9rem;
        font-weight: 500;
        transition: color 0.2s;
    }
    .navbar-links a:hover { color: var(--color-text); }

    .hero-section {
        text-align: center;
        padding: 60px 20px 40px;
        max-width: 800px;
        margin: 0 auto;
    }
    .hero-logo {
        width: 130px; height: 130px;
        border-radius: 50%; object-fit: cover;
        border: 3px solid var(--color-primary);
        margin-bottom: 24px;
        box-shadow: 0 0 40px rgba(255, 62, 13, 0.25);
        animation: floatUp 0.8s ease;
    }
    .hero-logo-placeholder {
        width: 130px; height: 130px;
        border-radius: 50%;
        border: 3px solid var(--color-primary);
        margin: 0 auto 24px;
        display: flex; align-items: center; justify-content: center;
        font-size: 3rem;
        background: rgba(255, 62, 13, 0.1);
        box-shadow: 0 0 40px rgba(255, 62, 13, 0.25);
    }
    .hero-event-name {
        font-family: var(--font-heading);
        font-size: 2.6rem; font-weight: 800;
        line-height: 1.1; margin-bottom: 14px;
        text-transform: uppercase;
        background: linear-gradient(135deg, var(--color-text) 0%, var(--color-primary) 100%);
        -webkit-background-clip: text;
        -webkit-text-fill-color: transparent;
        background-clip: text;
        animation: floatUp 0.9s ease;
    }
    .hero-date {
        font-family: var(--font-accent); font-size: 0.95rem;
        color: var(--color-accent); letter-spacing: 3px;
        margin-bottom: 16px; animation: floatUp 1s ease;
    }
    .hero-motto {
        font-size: 1.1rem; color: var(--color-text-muted);
        max-width: 550px; margin: 0 auto;
        line-height: 1.6; font-style: italic;
        animation: floatUp 1.1s ease;
    }

    .flyer-section { padding: 30px 20px; text-align: center; animation: floatUp 1.2s ease; }
    .flyer-img {
        width: 100%; max-width: 650px;
        border-radius: 16px;
        box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
        border: 1px solid rgba(255,255,255,0.08);
        transition: transform 0.4s;
    }
    .flyer-img:hover { transform: scale(1.02); }

    .track-section { padding: 50px 20px; text-align: center; }
    .track-badge {
        display: inline-block;
        font-family: var(--font-accent);
        font-size: 3.2rem; font-weight: 700;
        color: var(--color-primary);
        border: 3px solid var(--color-primary);
        border-radius: 16px;
        padding: 20px 50px;
        background: rgba(255, 62, 13, 0.06);
        letter-spacing: 4px;
    }
    .track-label {
        margin-top: 12px; color: var(--color-text-muted);
        font-size: 0.95rem; text-transform: uppercase; letter-spacing: 2px;
    }

    .benefits-section { padding: 40px 20px; max-width: 800px; margin: 0 auto; }
    .section-title {
        text-align: center; font-family: var(--font-heading);
        font-size: 1.4rem; margin-bottom: 28px;
        text-transform: uppercase; letter-spacing: 2px;
    }
    .benefits-grid { display: flex; gap: 16px; justify-content: center; flex-wrap: wrap; }
    .benefit-card {
        background: rgba(21, 34, 56, 0.5);
        backdrop-filter: blur(10px);
        border: 1px solid rgba(255,255,255,0.08);
        border-radius: 12px;
        padding: 24px 20px; text-align: center;
        min-width: 120px; flex: 1; max-width: 170px;
        transition: transform 0.3s, border-color 0.3s;
    }
    .benefit-card:hover { transform: translateY(-4px); border-color: rgba(255, 62, 13, 0.3); }
    .benefit-icon { font-size: 2.2rem; margin-bottom: 10px; }
    .benefit-label { font-weight: 600; font-size: 0.95rem; }

    .quota-section { padding: 40px 20px; text-align: center; }
    .quota-number { font-family: var(--font-accent); font-size: 4rem; font-weight: 700; color: var(--color-accent); }
    .quota-label { font-size: 0.95rem; color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 2px; margin-top: 4px; }

    .cta-section { padding: 40px 20px 70px; text-align: center; max-width: 500px; margin: 0 auto; }
    .cta-price { font-family: var(--font-accent); font-size: 2rem; color: var(--color-primary); margin-bottom: 20px; }

    .footer {
        padding: 30px 40px;
        border-top: 1px solid rgba(255,255,255,0.06);
        text-align: center;
        color: var(--color-text-muted); font-size: 0.85rem;
    }

    .section-divider {
        width: 60px; height: 3px;
        background: linear-gradient(90deg, var(--color-primary), var(--color-accent));
        margin: 0 auto 28px; border-radius: 2px;
    }

    .loading-screen { text-align: center; margin-top: 120px; color: var(--color-primary); font-size: 1.2rem; }
    .loading-spinner {
        display: inline-block; width: 30px; height: 30px;
        border: 3px solid rgba(255,62,13,0.3);
        border-top-color: var(--color-primary);
        border-radius: 50%;
        animation: spin 0.8s linear infinite;
        margin-bottom: 16px;
    }

    /* Status screens */
    .status-screen {
        display: flex; flex-direction: column;
        align-items: center; justify-content: center;
        min-height: 80vh; text-align: center;
        padding: 40px 20px;
    }
    .status-icon { font-size: 5rem; margin-bottom: 24px; }
    .status-title {
        font-family: var(--font-accent);
        font-size: 2.5rem; font-weight: 700;
        text-transform: uppercase; letter-spacing: 3px;
        margin-bottom: 16px;
    }
    .status-subtitle {
        color: var(--color-text-muted);
        font-size: 1.1rem; max-width: 500px;
        line-height: 1.6;
    }

    @keyframes spin { to { transform: rotate(360deg); } }
    @keyframes floatUp {
        from { transform: translateY(20px); opacity: 0; }
        to { transform: translateY(0); opacity: 1; }
    }
</style>

{#if loading}
    <div class="loading-screen">
        <div class="loading-spinner"></div>
        <div>Memuat data event...</div>
    </div>
{:else if event}

<div class="page-wrapper">
    {#if bgUrl}
        <div class="bg-blur" style="background-image: url('{bgUrl}');"></div>
    {/if}
    <div class="bg-overlay"></div>

    <!-- NAVBAR -->
    <nav class="navbar">
        <div class="navbar-brand">Timoer Jauh Runners</div>
        <div class="navbar-links">
            <a href="#benefits">Benefits</a>
            <a href="#tickets">Tickets</a>
        </div>
    </nav>

    {#if pageStatus === 'inactive'}
        <!-- EVENT INACTIVE -->
        <div class="status-screen">
            <div class="status-icon">🚧</div>
            <div class="status-title" style="color: var(--color-warning);">Coming Soon</div>
            <div class="status-subtitle">We're preparing an awesome event for you. Stay tuned!</div>
            {#if event.event_name}
                <h2 style="margin-top: 30px; color: var(--color-primary);">{event.event_name}</h2>
            {/if}
        </div>

    {:else if pageStatus === 'coming_soon'}
        <!-- TICKET NOT OPEN YET -->
        <section class="hero-section">
            {#if event.logo_url}
                <img src={event.logo_url} alt="Logo" class="hero-logo" />
            {:else}
                <div class="hero-logo-placeholder">🏃</div>
            {/if}
            <h1 class="hero-event-name">{event.event_name}</h1>
            {#if event.event_date}
                <div class="hero-date">📅 {event.event_date}</div>
            {/if}
        </section>
        <div class="status-screen" style="min-height: 40vh;">
            <div class="status-icon">⏳</div>
            <div class="status-title" style="color: var(--color-accent);">Coming Soon</div>
            <div class="status-subtitle">Pendaftaran belum dibuka. Pendaftaran mulai: <strong style="color: var(--color-accent);">{event.ticket_start}</strong></div>
        </div>

    {:else if pageStatus === 'closed'}
        <!-- TICKET CLOSED -->
        <section class="hero-section">
            {#if event.logo_url}
                <img src={event.logo_url} alt="Logo" class="hero-logo" />
            {:else}
                <div class="hero-logo-placeholder">🏃</div>
            {/if}
            <h1 class="hero-event-name">{event.event_name}</h1>
        </section>
        <div class="status-screen" style="min-height: 40vh;">
            <div class="status-icon">🔒</div>
            <div class="status-title" style="color: var(--color-primary);">We Are Closed</div>
            <div class="status-subtitle">Pendaftaran telah ditutup. Terima kasih atas antusiasme Anda!</div>
        </div>

    {:else}
        <!-- NORMAL / OPEN -->
        <section class="hero-section">
            {#if event.logo_url}
                <img src={event.logo_url} alt="Logo" class="hero-logo" />
            {:else}
                <div class="hero-logo-placeholder">🏃</div>
            {/if}
            <h1 class="hero-event-name">{event.event_name}</h1>
            {#if event.event_date}
                <div class="hero-date">📅 {event.event_date}</div>
            {/if}
            {#if event.motto}
                <p class="hero-motto">"{event.motto}"</p>
            {/if}
        </section>

        {#if event.flyer_url}
        <section class="flyer-section">
            <img src={event.flyer_url} alt="Event Flyer" class="flyer-img" />
        </section>
        {/if}

        {#if event.track_distance}
        <section class="track-section">
            <div class="section-divider"></div>
            <h2 class="section-title">Jarak Tempuh</h2>
            <div class="track-badge">{event.track_distance}</div>
            <p class="track-label">Track Distance</p>
        </section>
        {/if}

        {#if benefits.length > 0}
        <section class="benefits-section" id="benefits">
            <div class="section-divider"></div>
            <h2 class="section-title">Yang Kamu Dapatkan</h2>
            <div class="benefits-grid">
                {#each benefits as b}
                    <div class="benefit-card">
                        <div class="benefit-icon">{b.icon}</div>
                        <div class="benefit-label">{b.label}</div>
                    </div>
                {/each}
            </div>
        </section>
        {/if}

        <section class="quota-section">
            <div class="section-divider"></div>
            <h2 class="section-title">Sisa Kuota</h2>
            <div class="quota-number">{event.quota}</div>
            <p class="quota-label">Slot Tersisa</p>
        </section>

        <section class="cta-section" id="tickets">
            <div class="section-divider"></div>
            <div class="cta-price">{formattedPrice}</div>
            <button class="btn-primary" style="max-width: 320px; margin: 0 auto; font-size: 1.2rem; padding: 16px 32px;" on:click={() => navigate('/register')}>
                🎫 Get Tickets
            </button>
        </section>
    {/if}

    <footer class="footer">
        <p>© 2026 Komunitas Timoer Jauh Runners. All rights reserved.</p>
        <p style="margin-top: 8px;">Made with ❤️ for runners</p>
    </footer>
</div>
{/if}
