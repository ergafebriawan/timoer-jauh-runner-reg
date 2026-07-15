<script>
    import { navigate } from "svelte-routing";
    import { participantData } from '../store.js';
    import { onMount, onDestroy } from 'svelte';

    let manualPayments = [];
    let loadingPayments = true;

    // Timer logic
    let timeLeft = 24 * 60 * 60;
    let timerInterval;
    
    $: hours = Math.floor(timeLeft / 3600).toString().padStart(2, '0');
    $: minutes = Math.floor((timeLeft % 3600) / 60).toString().padStart(2, '0');
    $: seconds = (timeLeft % 60).toString().padStart(2, '0');

    onMount(async () => {
        if (!$participantData.participant_id) {
            navigate('/');
            return;
        }

        // Fetch manual payments
        try {
            const res = await fetch('http://localhost:8085/api/payments');
            if (res.ok) {
                const data = await res.json();
                manualPayments = data.filter(p => p.is_active);
            }
        } catch (e) { console.error(e); }
        loadingPayments = false;

        // Load Midtrans Snap JS if token available
        if ($participantData.snap_token && $participantData.client_key) {
            const script = document.createElement('script');
            // We assume Sandbox for testing; in production this should switch based on env, 
            // but usually the backend should provide the exact script URL. We will use sandbox by default.
            // A more robust way is to pass the script URL from backend, but here we just infer from token or use sandbox.
            // If the user uses production, they need the prod script. We will load sandbox here.
            script.src = "https://app.sandbox.midtrans.com/snap/snap.js"; 
            script.setAttribute('data-client-key', $participantData.client_key);
            script.async = true;
            document.head.appendChild(script);
        }

        timerInterval = setInterval(() => {
            if (timeLeft > 0) timeLeft--;
        }, 1000);
    });

    onDestroy(() => {
        if (timerInterval) clearInterval(timerInterval);
    });

    function payWithMidtrans() {
        if (window.snap && $participantData.snap_token) {
            window.snap.pay($participantData.snap_token, {
                onSuccess: function(result) {
                    alert("Pembayaran berhasil!");
                    navigate('/ticket');
                },
                onPending: function(result) {
                    alert("Menunggu pembayaran Anda!");
                },
                onError: function(result) {
                    alert("Pembayaran gagal!");
                },
                onClose: function() {
                    console.log('User closed the popup without finishing the payment');
                }
            });
        } else {
            alert("Sistem pembayaran sedang disiapkan, silakan tunggu sebentar atau gunakan transfer manual.");
        }
    }

    async function simulateManualPayment() {
        // Fallback simulate callback for manual VA
        try {
            await fetch('http://localhost:8085/api/webhook/dana', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    virtual_account: $participantData.virtual_account,
                    status: "PAID"
                })
            });
            alert("Simulasi pembayaran manual berhasil!");
            navigate('/ticket');
        } catch (e) {
            console.error(e);
        }
    }
</script>

<style>
    .payment-page {
        max-width: 600px;
        margin: 40px auto;
        text-align: center;
        padding: 0 16px;
    }
    .timer-box {
        font-size: 2.5rem;
        color: var(--color-warning);
        font-weight: bold;
        font-family: var(--font-accent);
        margin: 20px 0;
        background: rgba(0,0,0,0.3);
        padding: 10px;
        border-radius: 12px;
        display: inline-block;
    }
    .payment-section {
        background: rgba(255,255,255,0.05);
        border: 1px solid rgba(255,255,255,0.1);
        border-radius: 12px;
        padding: 24px;
        margin-bottom: 24px;
        text-align: left;
    }
    .section-title {
        font-family: var(--font-heading);
        color: var(--color-primary);
        margin-top: 0;
        margin-bottom: 16px;
        font-size: 1.2rem;
        border-bottom: 1px solid rgba(255,255,255,0.1);
        padding-bottom: 10px;
    }
    .manual-payment-card {
        background: rgba(0,0,0,0.3);
        padding: 16px;
        border-radius: 8px;
        margin-bottom: 12px;
        border-left: 4px solid var(--color-accent);
    }
    .bank-name {
        font-weight: bold;
        color: white;
        font-size: 1.1rem;
        margin-bottom: 4px;
    }
    .bank-account {
        font-family: monospace;
        font-size: 1.2rem;
        color: var(--color-accent);
        margin-bottom: 4px;
    }
    .bank-owner {
        font-size: 0.9rem;
        color: var(--color-text-muted);
    }
</style>

<div class="payment-page">
    <div class="glass-card" style="padding: 30px;">
        <h2 style="margin-top: 0; margin-bottom: 10px;">Menunggu Pembayaran</h2>
        <p style="color: var(--color-text-muted); margin-bottom: 20px;">Selesaikan pembayaran sebelum batas waktu berakhir</p>

        <div class="timer-box">
            {hours}:{minutes}:{seconds}
        </div>

        <h3 style="margin-bottom: 30px; font-size: 1.5rem;">
            Total Pembayaran: <span style="color: var(--color-primary);">Rp 150.000</span>
        </h3>

        {#if $participantData.snap_token}
            <div class="payment-section" style="text-align: center; border-color: var(--color-primary); background: rgba(255,62,13,0.05);">
                <h3 class="section-title" style="text-align: center; border: none; margin-bottom: 10px;">Pembayaran Otomatis</h3>
                <p style="color: var(--color-text-muted); font-size: 0.9rem; margin-bottom: 20px;">Bayar instan menggunakan GoPay, QRIS, Virtual Account, atau metode otomatis lainnya.</p>
                <button class="btn-primary" style="width: 100%; padding: 16px; font-size: 1.1rem; display: flex; align-items: center; justify-content: center; gap: 10px;" on:click={payWithMidtrans}>
                    💳 Bayar Sekarang via Midtrans
                </button>
            </div>
        {/if}

        <div class="payment-section">
            <h3 class="section-title">Transfer Manual</h3>
            <p style="color: var(--color-text-muted); font-size: 0.9rem; margin-bottom: 20px;">Jika Anda tidak bisa menggunakan pembayaran otomatis, silakan transfer manual ke salah satu rekening di bawah ini:</p>
            
            {#if loadingPayments}
                <div style="text-align: center; padding: 20px; color: var(--color-accent);">Memuat metode pembayaran...</div>
            {:else if manualPayments.length > 0}
                {#each manualPayments as p}
                    <div class="manual-payment-card">
                        <div class="bank-name">{p.method_name}</div>
                        <div class="bank-account">{p.account_number}</div>
                        <div class="bank-owner">a.n. {p.account_name}</div>
                    </div>
                {/each}
                <div style="margin-top: 20px; text-align: center;">
                    <p style="font-size: 0.85rem; color: var(--color-warning); margin-bottom: 15px;">* Setelah transfer manual, harap konfirmasi ke panitia melalui WhatsApp.</p>
                    <button class="btn-secondary" style="width: auto; font-size: 0.85rem;" on:click={simulateManualPayment}>Simulasi Verifikasi Manual (Dev)</button>
                </div>
            {:else}
                <div style="text-align: center; padding: 20px; color: var(--color-text-muted);">Tidak ada metode pembayaran manual yang aktif.</div>
            {/if}
        </div>

        <div style="margin-top: 30px;">
            <button class="btn-secondary" style="width: 100%;" on:click={() => navigate('/')}>← Kembali ke Halaman Utama</button>
        </div>
    </div>
</div>
