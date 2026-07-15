<script>
    import { navigate } from "svelte-routing";
    import { onMount } from 'svelte';

    let eventConfig = {
        logo_url: "",
        event_name: "",
        event_date: "",
        motto: "",
        flyer_url: "",
        track_distance: "",
        benefits: "[]",
        quota: 100,
        price: 150000,
        is_active: true,
        ticket_start: "",
        ticket_close: "",
        bib_start: 1
    };
    let isSaving = false;
    
    // Modal state for notifications
    let showNotificationModal = false;
    let notificationMessage = "";
    let notificationType = "success"; // 'success' or 'error'

    let benefitsList = [];
    let uploadingLogo = false;
    let uploadingFlyer = false;

    onMount(async () => {
        try {
            const res = await fetch('http://localhost:8085/api/admin/event');
            if (res.ok) {
                eventConfig = await res.json();
                try {
                    benefitsList = JSON.parse(eventConfig.benefits || '[]');
                } catch { benefitsList = []; }
                
                // Set default bib_start if undefined
                if (eventConfig.bib_start === undefined) {
                    eventConfig.bib_start = 1;
                }
            }
        } catch (e) {
            console.error(e);
        }
    });

    function addBenefit() {
        benefitsList = [...benefitsList, { icon: "🎁", label: "" }];
    }

    function removeBenefit(index) {
        benefitsList = benefitsList.filter((_, i) => i !== index);
    }

    async function uploadFile(event, target) {
        const file = event.target.files[0];
        if (!file) return;

        if (target === 'logo') uploadingLogo = true;
        if (target === 'flyer') uploadingFlyer = true;

        const formData = new FormData();
        formData.append('file', file);

        try {
            const res = await fetch('http://localhost:8085/api/upload', {
                method: 'POST',
                body: formData
            });
            const data = await res.json();
            if (res.ok) {
                if (target === 'logo') eventConfig.logo_url = data.url;
                if (target === 'flyer') eventConfig.flyer_url = data.url;
                showNotification('✅ File berhasil diupload!', 'success');
            } else {
                showNotification('❌ ' + (data.error || 'Upload gagal'), 'error');
            }
        } catch (e) {
            showNotification('❌ Gagal terhubung ke server', 'error');
        }

        uploadingLogo = false;
        uploadingFlyer = false;
    }

    function showNotification(msg, type) {
        notificationMessage = msg;
        notificationType = type;
        showNotificationModal = true;
    }

    function closeNotification() {
        showNotificationModal = false;
    }

    async function saveConfig() {
        isSaving = true;

        eventConfig.benefits = JSON.stringify(benefitsList);
        // Ensure numeric fields
        eventConfig.quota = parseInt(eventConfig.quota) || 0;
        eventConfig.price = parseFloat(eventConfig.price) || 0;
        eventConfig.bib_start = parseInt(eventConfig.bib_start) || 1;

        try {
            const res = await fetch('http://localhost:8085/api/admin/event', {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(eventConfig)
            });
            if (res.ok) {
                showNotification('✅ Pengaturan event berhasil disimpan!', 'success');
            } else {
                const data = await res.json();
                showNotification('❌ ' + (data.error || 'Gagal menyimpan!'), 'error');
            }
        } catch (e) {
            showNotification('❌ Error koneksi ke server.', 'error');
        }
        isSaving = false;
    }
</script>

<style>
    .settings-container {
        padding: 20px;
        max-width: 800px;
        margin: 20px auto;
        box-sizing: border-box;
    }
    .settings-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 24px;
        flex-wrap: wrap;
        gap: 10px;
    }
    .form-container {
        display: flex;
        flex-direction: column;
        gap: 24px;
    }
    .field-section {
        display: flex;
        flex-direction: column;
        gap: 8px;
    }
    .field-label {
        font-family: var(--font-heading);
        font-size: 0.9rem;
        text-transform: uppercase;
        letter-spacing: 1px;
        color: var(--color-primary);
        font-weight: bold;
    }
    .field-hint {
        font-size: 0.8rem;
        color: var(--color-text-muted);
    }
    .form-control {
        width: 100%;
        padding: 10px 14px;
        border-radius: 8px;
        border: 1px solid rgba(255,255,255,0.2);
        background: rgba(0,0,0,0.2);
        color: white;
        font-size: 1rem;
        transition: border-color 0.3s;
        box-sizing: border-box;
    }
    .form-control:focus {
        outline: none;
        border-color: var(--color-primary);
    }
    .benefit-row {
        display: flex;
        gap: 10px;
        align-items: center;
    }
    .benefit-row input:first-child { width: 60px; text-align: center; }
    .benefit-row input:nth-child(2) { flex-grow: 1; }
    .btn-remove {
        background: rgba(255, 62, 13, 0.2);
        border: 1px solid var(--color-primary);
        color: var(--color-primary);
        padding: 8px 14px;
        border-radius: 8px;
        cursor: pointer;
        font-size: 1rem;
    }
    .btn-add {
        background: rgba(204, 255, 0, 0.1);
        border: 1px dashed var(--color-accent);
        color: var(--color-accent);
        padding: 10px;
        border-radius: 8px;
        cursor: pointer;
        font-size: 0.9rem;
        width: 100%;
        box-sizing: border-box;
    }
    .preview-img {
        max-width: 100%;
        height: auto;
        max-height: 200px;
        border-radius: 8px;
        border: 1px solid rgba(255,255,255,0.1);
        object-fit: contain;
        background: rgba(0,0,0,0.2);
    }
    .upload-zone {
        border: 2px dashed rgba(255,255,255,0.2);
        border-radius: 12px;
        padding: 24px;
        text-align: center;
        cursor: pointer;
        transition: all 0.3s;
        position: relative;
        background: rgba(0,0,0,0.1);
        box-sizing: border-box;
    }
    .upload-zone:hover {
        border-color: var(--color-primary);
        background: rgba(255, 62, 13, 0.05);
    }
    .upload-zone input[type="file"] {
        position: absolute;
        top: 0; left: 0; width: 100%; height: 100%;
        opacity: 0;
        cursor: pointer;
    }
    .upload-zone-text {
        color: var(--color-text-muted);
        font-size: 0.9rem;
        margin-top: 8px;
    }
    .upload-zone-icon {
        font-size: 2rem;
    }
    
    /* Toggle Switch */
    .toggle-switch {
        position: relative;
        display: inline-block;
        width: 60px;
        height: 34px;
    }
    .toggle-switch input {
        opacity: 0;
        width: 0;
        height: 0;
    }
    .slider {
        position: absolute;
        cursor: pointer;
        top: 0; left: 0; right: 0; bottom: 0;
        background-color: #555;
        transition: .4s;
        border-radius: 34px;
    }
    .slider:before {
        position: absolute;
        content: "";
        height: 26px;
        width: 26px;
        left: 4px;
        bottom: 4px;
        background-color: white;
        transition: .4s;
        border-radius: 50%;
    }
    input:checked + .slider {
        background-color: var(--color-success);
    }
    input:checked + .slider:before {
        transform: translateX(26px);
    }

    /* Modal */
    .modal-overlay {
        position: fixed; top: 0; left: 0; right: 0; bottom: 0;
        background: rgba(0,0,0,0.8); display: flex; justify-content: center; align-items: center;
        z-index: 2000; padding: 20px;
    }
    .modal-content {
        background: var(--color-bg); padding: 30px; border-radius: 16px;
        width: 100%; max-width: 400px; border: 1px solid rgba(255,255,255,0.1);
        text-align: center;
        box-shadow: 0 10px 30px rgba(0,0,0,0.5);
        box-sizing: border-box;
    }

    @media (max-width: 768px) {
        .settings-container { padding: 16px; margin: 10px auto; }
        .form-control { font-size: 0.95rem; }
    }
</style>

<div class="settings-container">
    <div class="settings-header">
        <h2 class="orbitron" style="color: var(--color-primary); margin: 0;">⚙️ Pengaturan Event</h2>
        <button class="btn-secondary" style="width: auto; padding: 8px 16px;" on:click={() => navigate('/admin/dashboard')}>← Kembali</button>
    </div>

    <div class="glass-card">
        <div class="form-container">
            
            <!-- Event Status Toggle -->
            <div class="field-section" style="flex-direction: row; justify-content: space-between; align-items: center; background: rgba(0,0,0,0.2); padding: 16px; border-radius: 12px;">
                <div>
                    <div class="field-label">Status Event</div>
                    <div class="field-hint">Aktifkan atau nonaktifkan halaman pendaftaran</div>
                </div>
                <label class="toggle-switch">
                    <input type="checkbox" bind:checked={eventConfig.is_active}>
                    <span class="slider"></span>
                </label>
            </div>

            <!-- Ticket Start & Close -->
            <div class="field-section">
                <div class="field-label">Mulai Pendaftaran</div>
                <div class="field-hint">Kapan pendaftaran dibuka? (kosongkan jika langsung buka)</div>
                <input type="datetime-local" class="form-control" bind:value={eventConfig.ticket_start} />
            </div>
            
            <div class="field-section">
                <div class="field-label">Tutup Pendaftaran</div>
                <div class="field-hint">Kapan pendaftaran ditutup? (kosongkan jika tidak dibatasi)</div>
                <input type="datetime-local" class="form-control" bind:value={eventConfig.ticket_close} />
            </div>

            <!-- Logo Upload -->
            <div class="field-section">
                <div class="field-label">Logo Event</div>
                <div class="field-hint">Upload gambar logo (JPG, PNG, max 10MB)</div>
                <div class="upload-zone">
                    <input type="file" accept="image/*" on:change={(e) => uploadFile(e, 'logo')} />
                    {#if uploadingLogo}
                        <div style="color: var(--color-accent);">⏳ Mengupload...</div>
                    {:else}
                        <div class="upload-zone-icon">📷</div>
                        <div class="upload-zone-text">Klik atau seret logo ke sini</div>
                    {/if}
                </div>
                {#if eventConfig.logo_url}
                    <div style="margin-top: 10px; text-align: center;">
                        <img src={eventConfig.logo_url} alt="Logo" class="preview-img" style="width: 100px; height: 100px; border-radius: 50%; object-fit: cover;" />
                    </div>
                {/if}
            </div>

            <!-- Event Name -->
            <div class="field-section">
                <div class="field-label">Nama Event</div>
                <input type="text" class="form-control" bind:value={eventConfig.event_name} placeholder="Anniversary 1 Timoer Jauh" />
            </div>

            <!-- Event Date -->
            <div class="field-section">
                <div class="field-label">Tanggal Event</div>
                <input type="date" class="form-control" bind:value={eventConfig.event_date} />
            </div>

            <!-- Motto -->
            <div class="field-section">
                <div class="field-label">Moto Event</div>
                <textarea class="form-control" rows="3" bind:value={eventConfig.motto} placeholder="Berlari Bersama..."></textarea>
            </div>

            <!-- Flyer Upload -->
            <div class="field-section">
                <div class="field-label">Gambar Flyer Event</div>
                <div class="field-hint">Upload gambar flyer/poster (JPG, PNG, max 10MB)</div>
                <div class="upload-zone">
                    <input type="file" accept="image/*" on:change={(e) => uploadFile(e, 'flyer')} />
                    {#if uploadingFlyer}
                        <div style="color: var(--color-accent);">⏳ Mengupload...</div>
                    {:else}
                        <div class="upload-zone-icon">🖼️</div>
                        <div class="upload-zone-text">Klik atau seret flyer ke sini</div>
                    {/if}
                </div>
                {#if eventConfig.flyer_url}
                    <div style="margin-top: 10px; text-align: center;">
                        <img src={eventConfig.flyer_url} alt="Flyer" class="preview-img" />
                    </div>
                {/if}
            </div>

            <!-- Track Distance -->
            <div class="field-section">
                <div class="field-label">Jarak Track</div>
                <input type="text" class="form-control" bind:value={eventConfig.track_distance} placeholder="5K Fun Run" />
            </div>

            <!-- Benefits -->
            <div class="field-section">
                <div class="field-label">Benefit Peserta</div>
                {#each benefitsList as b, i}
                    <div class="benefit-row">
                        <input type="text" class="form-control" bind:value={b.icon} placeholder="👕" />
                        <input type="text" class="form-control" bind:value={b.label} placeholder="Nama benefit..." />
                        <button class="btn-remove" on:click={() => removeBenefit(i)}>✕</button>
                    </div>
                {/each}
                <button class="btn-add" on:click={addBenefit}>+ Tambah Benefit</button>
            </div>

            <!-- Quota, Price, BIB Start -->
            <div class="field-section">
                <div class="field-label">Total Kuota</div>
                <input type="number" class="form-control" bind:value={eventConfig.quota} min="0" />
            </div>
            <div class="field-section">
                <div class="field-label">Harga Tiket (Rp)</div>
                <input type="number" class="form-control" bind:value={eventConfig.price} min="0" />
            </div>
            <div class="field-section">
                <div class="field-label">Start BIB Number</div>
                <div class="field-hint">Nomor urut BIB pertama (misal: 1001)</div>
                <input type="number" class="form-control" bind:value={eventConfig.bib_start} min="1" />
            </div>

            <!-- Save Action -->
            <div style="margin-top: 20px;">
                <button class="btn-primary" style="width: 100%; padding: 14px; font-size: 1.1rem;" on:click={saveConfig} disabled={isSaving}>
                    {isSaving ? 'Menyimpan...' : '💾 Simpan Semua Pengaturan'}
                </button>
            </div>
            
        </div>
    </div>
</div>

<!-- Notification Modal -->
{#if showNotificationModal}
<div class="modal-overlay" on:click|self={closeNotification}>
    <div class="modal-content">
        {#if notificationType === 'success'}
            <div style="font-size: 3rem; margin-bottom: 10px;">✅</div>
            <h3 style="color: var(--color-success); margin-top: 0;">Berhasil</h3>
        {:else}
            <div style="font-size: 3rem; margin-bottom: 10px;">❌</div>
            <h3 style="color: var(--color-primary); margin-top: 0;">Gagal</h3>
        {/if}
        <p style="font-size: 1.1rem; margin-bottom: 24px; color: var(--color-text);">{notificationMessage}</p>
        <button class="btn-secondary" style="width: 100%;" on:click={closeNotification}>Tutup</button>
    </div>
</div>
{/if}
