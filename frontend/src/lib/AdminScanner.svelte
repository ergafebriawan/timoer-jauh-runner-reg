<script>
    import { onMount, onDestroy } from 'svelte';
    import { Html5QrcodeScanner } from 'html5-qrcode';
    import { navigate } from "svelte-routing";

    let scanner;
    let scanResult = null;
    let errorMsg = null;
    let processing = false;

    onMount(() => {
        scanner = new Html5QrcodeScanner("reader", { fps: 10, qrbox: {width: 250, height: 250} }, false);
        scanner.render(onScanSuccess, onScanFailure);
    });

    onDestroy(() => {
        if (scanner) {
            scanner.clear().catch(error => console.error("Failed to clear html5QrcodeScanner. ", error));
        }
    });

    async function onScanSuccess(decodedText) {
        if (processing) return;
        processing = true;
        
        try {
            const res = await fetch('http://localhost:8085/api/admin/checkin', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ nik: decodedText })
            });
            const data = await res.json();
            
            if (res.ok) {
                scanResult = `Check-in Berhasil untuk NIK: ${decodedText}`;
                errorMsg = null;
            } else {
                errorMsg = data.error || "Gagal check-in";
                scanResult = null;
            }
        } catch (e) {
            errorMsg = "Koneksi ke server gagal";
        }
        
        setTimeout(() => {
            scanResult = null;
            errorMsg = null;
            processing = false;
        }, 3000);
    }

    function onScanFailure(error) {
        // handle scan failure implicitly
    }
</script>

<div style="max-width: 500px; margin: 40px auto; text-align: center;">
    <div class="glass-card">
        <h2 style="margin-bottom: 20px;">Scanner Tiket</h2>
        <p style="color: var(--color-text-muted); margin-bottom: 20px;">Arahkan QR Code peserta ke kamera</p>

        {#if scanResult}
            <div style="background: var(--color-success); padding: 15px; border-radius: 8px; margin-bottom: 20px; font-weight: bold;">
                ✅ {scanResult}
            </div>
        {/if}

        {#if errorMsg}
            <div style="background: var(--color-primary-dark); padding: 15px; border-radius: 8px; margin-bottom: 20px; font-weight: bold;">
                ❌ {errorMsg}
            </div>
        {/if}

        <div id="reader" style="width: 100%; border-radius: 12px; overflow: hidden; margin-bottom: 20px;"></div>

        <button class="btn-secondary" on:click={() => navigate('/admin/dashboard')}>Kembali ke Dashboard</button>
    </div>
</div>

<style>
    :global(#reader) {
        border: none !important;
    }
    :global(#reader__dashboard_section_csr span) {
        color: white !important;
    }
    :global(#reader button) {
        background: var(--color-secondary);
        color: white;
        border: 1px solid rgba(255,255,255,0.2);
        padding: 8px 16px;
        border-radius: 4px;
        cursor: pointer;
    }
    :global(#reader a) {
        color: var(--color-primary) !important;
    }
</style>
