<script>
    import { navigate } from "svelte-routing";
    import { participantData } from '../store.js';
    import { onMount } from 'svelte';
    import QRCode from 'qrcode';
    import html2pdf from 'html2pdf.js';

    let canvas;

    onMount(() => {
        if (!$participantData.nik) {
            navigate('/');
            return;
        }
        if (canvas) {
            QRCode.toCanvas(canvas, $participantData.nik, { 
                width: 200,
                color: {
                    dark: '#0B0F19',
                    light: '#FFFFFF'
                }
            });
        }
    });

    function savePDF() {
        const element = document.getElementById('ticket-content');
        const opt = {
            margin:       0.2,
            filename:     `BIB_${$participantData.bib_number || $participantData.nik}.pdf`,
            image:        { type: 'jpeg', quality: 0.98 },
            html2canvas:  { scale: 2 },
            jsPDF:        { unit: 'in', format: 'a4', orientation: 'portrait' }
        };
        html2pdf().set(opt).from(element).save();
    }
</script>

<div class="ticket-page" style="max-width: 400px; margin: 40px auto; text-align: center;">
    <div id="ticket-content" style="background: var(--color-text); color: var(--color-bg); border-radius: 16px; padding: 30px; box-shadow: 0 10px 30px rgba(0,0,0,0.5);">
        
        <h3 class="orbitron" style="color: var(--color-primary); margin-bottom: 5px;">Anniversary 1</h3>
        <h2 style="margin-bottom: 20px;">TIMOER JAUH</h2>

        <div style="border-top: 2px dashed #ccc; border-bottom: 2px dashed #ccc; padding: 20px 0; margin-bottom: 20px;">
            <h2 class="orbitron" style="font-size: 1.2rem; margin-bottom: 5px; color: var(--color-bg);">{$participantData.bib_name}</h2>
            <h1 class="orbitron" style="font-size: 3.5rem; margin-bottom: 10px; color: var(--color-primary); line-height: 1;">{$participantData.bib_number || '-'}</h1>
            <p style="color: #666; font-size: 0.9rem; margin-bottom: 5px;">Kategori: Umum</p>
            <p style="font-weight: bold; margin-bottom: 0;">{$participantData.full_name}</p>
        </div>

        <div style="margin: 20px auto; width: 200px; height: 200px; background: #eee;">
            <canvas bind:this={canvas}></canvas>
        </div>
        <p class="orbitron" style="font-size: 0.9rem; color: #666;">NIK: {$participantData.nik}</p>
        
        <div style="margin-top: 20px; color: var(--color-success); font-weight: bold; display: flex; align-items: center; justify-content: center; gap: 8px;">
            ✅ STATUS: PAID
        </div>
    </div>

    <div style="margin-top: 30px; display: flex; gap: 10px;">
        <button class="btn-secondary" style="color: white; border-color: white;" on:click={savePDF}>💾 Save PDF</button>
        <button class="btn-primary" on:click={() => navigate('/')}>Selesai</button>
    </div>
</div>
