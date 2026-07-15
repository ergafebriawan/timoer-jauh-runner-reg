<script>
    import { navigate } from "svelte-routing";
    import { participantData } from '../store.js';

    let formData = {
        full_name: "",
        bib_name: "",
        nik: "",
        email: "",
        whatsapp: "",
        address: "",
        emergency_contact_name: "",
        emergency_contact_phone: ""
    };
    
    let loading = false;
    let errorMsg = "";

    async function submitForm() {
        loading = true;
        errorMsg = "";
        
        try {
            const res = await fetch('http://localhost:8085/api/register', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(formData)
            });
            const data = await res.json();
            
            if (!res.ok) throw new Error(data.error || "Gagal mendaftar");
            
            participantData.set({ ...formData, virtual_account: data.virtual_account, participant_id: data.participant_id });
            navigate('/payment');
        } catch (err) {
            errorMsg = err.message;
        } finally {
            loading = false;
        }
    }
</script>

<div class="register-page" style="max-width: 600px; margin: 40px auto;">
    <div class="glass-card">
        <h2 style="text-align: center; margin-bottom: 30px;">Formulir Pendaftaran</h2>
        
        {#if errorMsg}
            <div style="background: var(--color-primary-dark); padding: 15px; border-radius: 8px; margin-bottom: 20px;">
                {errorMsg}
            </div>
        {/if}

        <form on:submit|preventDefault={submitForm}>
            <div class="form-group">
                <label>Nama Lengkap <span>*</span></label>
                <input type="text" class="form-control" bind:value={formData.full_name} required />
            </div>
            <div class="form-group">
                <label>Nama BIB (Di nomor dada) <span>*</span></label>
                <input type="text" class="form-control" bind:value={formData.bib_name} required maxlength="12" />
            </div>
            <div class="form-group">
                <label>Nomor Induk Kependudukan (NIK) <span>*</span></label>
                <input type="text" class="form-control" bind:value={formData.nik} required pattern="[0-9]+" />
            </div>
            <div class="form-group">
                <label>Email <span>*</span></label>
                <input type="email" class="form-control" bind:value={formData.email} required />
            </div>
            <div class="form-group">
                <label>Nomor WhatsApp <span>*</span></label>
                <input type="tel" class="form-control" bind:value={formData.whatsapp} required />
            </div>
            <div class="form-group">
                <label>Alamat Lengkap <span>*</span></label>
                <textarea class="form-control" bind:value={formData.address} required rows="3"></textarea>
            </div>
            
            <h3 style="margin-top: 30px; border-bottom: 1px solid rgba(255,255,255,0.1); padding-bottom: 10px;">Kontak Darurat</h3>
            <div class="form-group">
                <label>Nama Kontak Darurat <span>*</span></label>
                <input type="text" class="form-control" bind:value={formData.emergency_contact_name} required />
            </div>
            <div class="form-group">
                <label>Nomor Telepon Darurat <span>*</span></label>
                <input type="tel" class="form-control" bind:value={formData.emergency_contact_phone} required />
            </div>

            <div style="display: flex; gap: 15px; margin-top: 40px;">
                <button type="button" class="btn-secondary" on:click={() => navigate('/')}>Kembali</button>
                <button type="submit" class="btn-primary" disabled={loading}>
                    {loading ? 'Memproses...' : 'Lanjut Pembayaran'}
                </button>
            </div>
        </form>
    </div>
</div>
