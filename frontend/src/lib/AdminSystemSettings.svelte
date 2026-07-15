<script>
    import { navigate } from "svelte-routing";
    import { onMount } from 'svelte';

    let activeTab = 'users';

    // Admin Users
    let adminUsers = [];
    let showUserModal = false;
    let editingUser = null;
    let userForm = { username: '', password_hash: '', full_name: '', email: '', role: 'admin' };

    // Site Settings
    let siteSettings = { bg_image_url: '' };
    let uploadingBg = false;

    // Payment Settings
    let payments = [];
    let showPaymentModal = false;
    let editingPayment = null;
    let paymentForm = { method_name: '', account_number: '', account_name: '', is_active: true };

    // Midtrans Settings
    let midtransSettings = { server_key: '', client_key: '', is_production: false };

    // Notification Modal
    let showNotificationModal = false;
    let notificationMessage = "";
    let notificationType = "success";

    onMount(async () => {
        await loadAll();
    });

    async function loadAll() {
        try {
            const [resUsers, resSite, resPayments, resMidtrans] = await Promise.all([
                fetch('http://localhost:8085/api/admin/users'),
                fetch('http://localhost:8085/api/admin/site-settings'),
                fetch('http://localhost:8085/api/admin/payments'),
                fetch('http://localhost:8085/api/admin/midtrans')
            ]);
            if (resUsers.ok) adminUsers = await resUsers.json();
            if (resSite.ok) siteSettings = await resSite.json();
            if (resPayments.ok) payments = await resPayments.json();
            if (resMidtrans.ok) midtransSettings = await resMidtrans.json();
        } catch (e) { console.error(e); }
    }

    function showNotification(msg, type) {
        notificationMessage = msg;
        notificationType = type;
        showNotificationModal = true;
    }

    function closeNotification() {
        showNotificationModal = false;
    }

    // ===== ADMIN USERS =====
    function openAddUser() {
        editingUser = null;
        userForm = { username: '', password_hash: '', full_name: '', email: '', role: 'admin' };
        showUserModal = true;
    }
    function openEditUser(u) {
        editingUser = u;
        userForm = { username: u.username, password_hash: '', full_name: u.full_name, email: u.email, role: u.role };
        showUserModal = true;
    }
    async function saveUser() {
        const url = editingUser 
            ? `http://localhost:8085/api/admin/users/${editingUser.id}` 
            : 'http://localhost:8085/api/admin/users';
        const method = editingUser ? 'PUT' : 'POST';
        
        try {
            const res = await fetch(url, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(userForm) });
            if (res.ok) {
                showNotification('User admin berhasil disimpan!', 'success');
                showUserModal = false;
                await loadAll();
            } else {
                const data = await res.json();
                showNotification(data.error || 'Gagal menyimpan user admin.', 'error');
            }
        } catch (e) { showNotification('Gagal terhubung ke server.', 'error'); }
    }
    async function deleteUser(id) {
        if (!confirm('Hapus user admin ini?')) return;
        await fetch(`http://localhost:8085/api/admin/users/${id}`, { method: 'DELETE' });
        showNotification('User berhasil dihapus!', 'success');
        await loadAll();
    }

    // ===== SITE SETTINGS =====
    async function uploadBg(e) {
        const file = e.target.files[0];
        if (!file) return;
        uploadingBg = true;
        const formData = new FormData();
        formData.append('file', file);
        try {
            const res = await fetch('http://localhost:8085/api/upload', { method: 'POST', body: formData });
            const data = await res.json();
            if (res.ok) { 
                siteSettings.bg_image_url = data.url; 
                showNotification('Gambar background berhasil diupload!', 'success'); 
            } else {
                showNotification(data.error || 'Upload gagal', 'error');
            }
        } catch (e) { showNotification('Gagal terhubung ke server', 'error'); }
        uploadingBg = false;
    }
    async function saveSiteSettings() {
        try {
            const res = await fetch('http://localhost:8085/api/admin/site-settings', {
                method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(siteSettings)
            });
            if (res.ok) {
                showNotification('Pengaturan background berhasil disimpan!', 'success');
            } else {
                showNotification('Gagal menyimpan pengaturan background.', 'error');
            }
        } catch (e) { showNotification('Gagal terhubung ke server', 'error'); }
    }

    // ===== PAYMENT =====
    function openAddPayment() {
        editingPayment = null;
        paymentForm = { method_name: '', account_number: '', account_name: '', is_active: true };
        showPaymentModal = true;
    }
    function openEditPayment(p) {
        editingPayment = p;
        paymentForm = { method_name: p.method_name, account_number: p.account_number, account_name: p.account_name, is_active: p.is_active };
        showPaymentModal = true;
    }
    async function savePayment() {
        const url = editingPayment 
            ? `http://localhost:8085/api/admin/payments/${editingPayment.id}` 
            : 'http://localhost:8085/api/admin/payments';
        const method = editingPayment ? 'PUT' : 'POST';
        try {
            const res = await fetch(url, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(paymentForm) });
            if (res.ok) {
                showNotification('Metode pembayaran berhasil disimpan!', 'success');
                showPaymentModal = false;
                await loadAll();
            } else {
                showNotification('Gagal menyimpan metode pembayaran.', 'error');
            }
        } catch (e) { showNotification('Gagal terhubung ke server.', 'error'); }
    }
    async function deletePayment(id) {
        if (!confirm('Hapus metode pembayaran ini?')) return;
        await fetch(`http://localhost:8085/api/admin/payments/${id}`, { method: 'DELETE' });
        showNotification('Metode pembayaran berhasil dihapus!', 'success');
        await loadAll();
    }

    // ===== MIDTRANS SETTINGS =====
    async function saveMidtransSettings() {
        try {
            const res = await fetch('http://localhost:8085/api/admin/midtrans', {
                method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(midtransSettings)
            });
            if (res.ok) {
                showNotification('Pengaturan Midtrans API berhasil disimpan!', 'success');
            } else {
                showNotification('Gagal menyimpan pengaturan Midtrans.', 'error');
            }
        } catch (e) { showNotification('Gagal terhubung ke server', 'error'); }
    }
</script>

<style>
    .container { padding: 20px; max-width: 900px; margin: 20px auto; }
    .header-bar {
        display: flex; justify-content: space-between; align-items: center; 
        margin-bottom: 20px; flex-wrap: wrap; gap: 10px;
    }
    .tabs { 
        display: flex; gap: 8px; margin-bottom: 24px; 
        background: rgba(21,34,56,0.6); border-radius: 12px; padding: 8px; 
        overflow-x: auto;
    }
    .tab {
        flex: 1; padding: 12px 20px; text-align: center; border-radius: 8px;
        cursor: pointer; font-weight: 600; font-size: 0.95rem; white-space: nowrap;
        transition: all 0.2s; color: var(--color-text-muted); border: none; background: transparent;
    }
    .tab.active { background: var(--color-primary); color: white; }
    .tab:hover:not(.active) { background: rgba(255,255,255,0.1); color: white; }

    /* Modals */
    .modal-overlay {
        position: fixed; top: 0; left: 0; right: 0; bottom: 0;
        background: rgba(0,0,0,0.8); display: flex; justify-content: center; align-items: center;
        z-index: 2000; padding: 20px;
    }
    .modal-content {
        background: var(--color-bg); padding: 30px; border-radius: 16px;
        width: 100%; max-width: 500px; border: 1px solid rgba(255,255,255,0.1);
        max-height: 90vh; overflow-y: auto;
        box-shadow: 0 10px 30px rgba(0,0,0,0.5);
    }

    /* Forms */
    .form-group { margin-bottom: 16px; }
    .form-group label { display: block; margin-bottom: 8px; font-weight: 600; font-size: 0.9rem; color: var(--color-text-muted); }
    .form-control {
        width: 100%; padding: 10px 14px; border-radius: 8px;
        border: 1px solid rgba(255,255,255,0.2); background: rgba(0,0,0,0.2);
        color: white; font-size: 1rem; transition: border-color 0.3s;
        box-sizing: border-box;
    }
    .form-control:focus { outline: none; border-color: var(--color-primary); }
    
    /* Tables */
    .table-responsive { overflow-x: auto; width: 100%; }
    .data-table { width: 100%; border-collapse: collapse; min-width: 600px; }
    .data-table th { padding: 12px; text-align: left; color: var(--color-text-muted); border-bottom: 2px solid rgba(255,255,255,0.1); font-size: 0.9rem; text-transform: uppercase; letter-spacing: 1px; }
    .data-table td { padding: 12px; border-bottom: 1px solid rgba(255,255,255,0.05); font-size: 0.95rem; }
    
    /* Buttons */
    .btn-sm { padding: 6px 12px; border-radius: 6px; cursor: pointer; font-size: 0.85rem; border: 1px solid; background: transparent; transition: all 0.2s; }
    .btn-sm:hover { background: rgba(255,255,255,0.1); }
    
    /* Background Upload */
    .upload-zone {
        border: 2px dashed rgba(255,255,255,0.2); border-radius: 12px;
        padding: 30px 20px; text-align: center; cursor: pointer; position: relative;
        transition: border-color 0.3s; background: rgba(0,0,0,0.1);
    }
    .upload-zone:hover { border-color: var(--color-primary); background: rgba(255, 62, 13, 0.05); }
    .upload-zone input[type="file"] { position: absolute; top: 0; left: 0; width: 100%; height: 100%; opacity: 0; cursor: pointer; }

    @media (max-width: 600px) {
        .container { padding: 16px; margin: 10px auto; }
        .tab { padding: 10px; font-size: 0.85rem; }
    }
</style>

<div class="container">
    <div class="header-bar">
        <h2 class="orbitron" style="color: var(--color-primary); margin: 0;">⚙️ System Settings</h2>
        <button class="btn-secondary" style="width: auto; padding: 8px 16px;" on:click={() => navigate('/admin/dashboard')}>← Kembali</button>
    </div>

    <!-- TABS -->
    <div class="tabs">
        <button class="tab {activeTab === 'users' ? 'active' : ''}" on:click={() => activeTab = 'users'}>👤 Admin Users</button>
        <button class="tab {activeTab === 'background' ? 'active' : ''}" on:click={() => activeTab = 'background'}>🖼️ Background</button>
        <button class="tab {activeTab === 'payment' ? 'active' : ''}" on:click={() => activeTab = 'payment'}>💳 Payment Manual</button>
        <button class="tab {activeTab === 'midtrans' ? 'active' : ''}" on:click={() => activeTab = 'midtrans'}>🚀 Midtrans API</button>
    </div>

    <!-- TAB: ADMIN USERS -->
    {#if activeTab === 'users'}
    <div class="glass-card">
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 10px;">
            <h3 style="margin: 0; font-family: var(--font-heading);">Manajemen Admin</h3>
            <button class="btn-primary" style="width: auto; padding: 8px 16px; font-size: 0.9rem;" on:click={openAddUser}>+ Tambah Admin</button>
        </div>
        <div class="table-responsive">
            <table class="data-table">
                <thead>
                    <tr><th>Username</th><th>Nama Lengkap</th><th>Email</th><th>Role</th><th style="text-align: right;">Aksi</th></tr>
                </thead>
                <tbody>
                    {#each adminUsers as u}
                    <tr>
                        <td style="font-weight: bold; color: var(--color-primary);">{u.username}</td>
                        <td>{u.full_name}</td>
                        <td>{u.email}</td>
                        <td><span style="background: var(--color-secondary); padding: 4px 10px; border-radius: 12px; font-size: 0.8rem; font-weight: bold;">{u.role}</span></td>
                        <td style="text-align: right; white-space: nowrap;">
                            <button class="btn-sm" style="color: white; border-color: rgba(255,255,255,0.3); margin-right: 6px;" on:click={() => openEditUser(u)}>✏️ Edit</button>
                            <button class="btn-sm" style="color: #e74c3c; border-color: #e74c3c;" on:click={() => deleteUser(u.id)}>🗑️ Hapus</button>
                        </td>
                    </tr>
                    {/each}
                    {#if adminUsers.length === 0}
                    <tr><td colspan="5" style="text-align: center; padding: 30px; color: var(--color-text-muted);">Belum ada admin user</td></tr>
                    {/if}
                </tbody>
            </table>
        </div>
    </div>
    {/if}

    <!-- TAB: BACKGROUND -->
    {#if activeTab === 'background'}
    <div class="glass-card">
        <h3 style="margin-top: 0; font-family: var(--font-heading);">Background Halaman Pendaftaran</h3>
        <p style="color: var(--color-text-muted); font-size: 0.95rem; margin-bottom: 20px;">Upload gambar untuk dijadikan background transparan blur di halaman utama pendaftaran.</p>
        
        <div class="upload-zone">
            <input type="file" accept="image/*" on:change={uploadBg} />
            {#if uploadingBg}
                <div style="color: var(--color-accent); font-size: 1.1rem;">⏳ Sedang mengupload...</div>
            {:else}
                <div style="font-size: 2.5rem; margin-bottom: 10px;">🖼️</div>
                <div style="color: var(--color-text-muted); font-size: 1rem;">Klik atau seret gambar background ke sini</div>
            {/if}
        </div>
        
        {#if siteSettings.bg_image_url}
            <div style="margin-top: 24px; text-align: center;">
                <h4 style="margin: 0 0 10px 0; color: var(--color-text-muted);">Preview Background Aktif:</h4>
                <img src={siteSettings.bg_image_url} alt="BG Preview" style="max-width: 100%; height: auto; max-height: 300px; border-radius: 12px; border: 1px solid rgba(255,255,255,0.2); box-shadow: 0 4px 15px rgba(0,0,0,0.3);" />
            </div>
        {/if}
        
        <div style="margin-top: 24px; text-align: right;">
            <button class="btn-primary" style="padding: 12px 24px; font-size: 1rem;" on:click={saveSiteSettings}>💾 Simpan Pengaturan Background</button>
        </div>
    </div>
    {/if}

    <!-- TAB: PAYMENT -->
    {#if activeTab === 'payment'}
    <div class="glass-card">
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 10px;">
            <h3 style="margin: 0; font-family: var(--font-heading);">Metode Pembayaran</h3>
            <button class="btn-primary" style="width: auto; padding: 8px 16px; font-size: 0.9rem;" on:click={openAddPayment}>+ Tambah Metode</button>
        </div>
        <div class="table-responsive">
            <table class="data-table">
                <thead>
                    <tr><th>Nama Metode</th><th>No. Rekening / Akun</th><th>Atas Nama</th><th>Status</th><th style="text-align: right;">Aksi</th></tr>
                </thead>
                <tbody>
                    {#each payments as p}
                    <tr>
                        <td style="font-weight: bold; color: var(--color-accent);">{p.method_name}</td>
                        <td style="font-family: monospace; font-size: 1.05rem;">{p.account_number}</td>
                        <td>{p.account_name}</td>
                        <td>
                            <span style="padding: 4px 10px; border-radius: 12px; font-size: 0.8rem; font-weight: bold; background: {p.is_active ? 'var(--color-success)' : '#555'}; color: white;">
                                {p.is_active ? 'Aktif' : 'Non-aktif'}
                            </span>
                        </td>
                        <td style="text-align: right; white-space: nowrap;">
                            <button class="btn-sm" style="color: white; border-color: rgba(255,255,255,0.3); margin-right: 6px;" on:click={() => openEditPayment(p)}>✏️ Edit</button>
                            <button class="btn-sm" style="color: #e74c3c; border-color: #e74c3c;" on:click={() => deletePayment(p.id)}>🗑️ Hapus</button>
                        </td>
                    </tr>
                    {/each}
                    {#if payments.length === 0}
                    <tr><td colspan="5" style="text-align: center; padding: 30px; color: var(--color-text-muted);">Belum ada metode pembayaran yang dikonfigurasi</td></tr>
                    {/if}
                </tbody>
            </table>
        </div>
    </div>
    {/if}

    <!-- TAB: MIDTRANS -->
    {#if activeTab === 'midtrans'}
    <div class="glass-card">
        <h3 style="margin-top: 0; font-family: var(--font-heading);">Midtrans API Settings</h3>
        <p style="color: var(--color-text-muted); font-size: 0.95rem; margin-bottom: 24px;">Konfigurasi API Key untuk menggunakan payment gateway Midtrans.</p>
        
        <div class="form-group">
            <label style="color: var(--color-text); font-weight: 600;">Server Key</label>
            <input type="text" class="form-control" bind:value={midtransSettings.server_key} placeholder="SB-Mid-server-..." style="font-family: monospace; letter-spacing: 0.5px;" />
        </div>
        
        <div class="form-group">
            <label style="color: var(--color-text); font-weight: 600;">Client Key</label>
            <input type="text" class="form-control" bind:value={midtransSettings.client_key} placeholder="SB-Mid-client-..." style="font-family: monospace; letter-spacing: 0.5px;" />
        </div>
        
        <div style="background: rgba(0,0,0,0.25); border: 1px solid rgba(255,255,255,0.05); border-radius: 8px; padding: 16px 20px; margin-top: 24px; display: flex; align-items: center; justify-content: space-between; gap: 16px; flex-wrap: wrap;">
            <div>
                <div style="font-size: 1rem; font-weight: 600; color: #f1f1f1; margin-bottom: 4px;">Production Mode</div>
                <div style="font-size: 0.85rem; color: var(--color-text-muted);">Aktifkan ini jika menggunakan API Key Production (bukan Sandbox)</div>
            </div>
            
            <label style="position: relative; display: inline-block; width: 50px; height: 26px; cursor: pointer; flex-shrink: 0;">
                <input type="checkbox" bind:checked={midtransSettings.is_production} style="opacity: 0; width: 0; height: 0;" />
                <span style="position: absolute; top: 0; left: 0; right: 0; bottom: 0; background: {midtransSettings.is_production ? 'var(--color-primary)' : 'rgba(255,255,255,0.2)'}; border-radius: 26px; transition: 0.3s; box-shadow: inset 0 2px 4px rgba(0,0,0,0.3);"></span>
                <span style="position: absolute; top: 3px; left: {midtransSettings.is_production ? '27px' : '3px'}; width: 20px; height: 20px; background: white; border-radius: 50%; transition: 0.3s; box-shadow: 0 2px 5px rgba(0,0,0,0.2);"></span>
            </label>
        </div>
        
        <div style="margin-top: 24px; text-align: right;">
            <button class="btn-primary" style="padding: 12px 24px; font-size: 1rem;" on:click={saveMidtransSettings}>
                💾 Simpan API Keys
            </button>
        </div>
    </div>
    {/if}
</div>

<!-- Notification Modal -->
{#if showNotificationModal}
<div class="modal-overlay" on:click|self={closeNotification}>
    <div class="modal-content" style="text-align: center; max-width: 400px; padding: 30px;">
        {#if notificationType === 'success'}
            <div style="font-size: 3rem; margin-bottom: 10px;">✅</div>
            <h3 style="color: var(--color-success); margin-top: 0;">Berhasil</h3>
        {:else}
            <div style="font-size: 3rem; margin-bottom: 10px;">❌</div>
            <h3 style="color: var(--color-primary); margin-top: 0;">Gagal</h3>
        {/if}
        <p style="font-size: 1.1rem; margin-bottom: 24px; color: var(--color-text); line-height: 1.5;">{notificationMessage}</p>
        <button class="btn-secondary" style="width: 100%; padding: 12px;" on:click={closeNotification}>Tutup</button>
    </div>
</div>
{/if}

<!-- USER MODAL FORM -->
{#if showUserModal}
<div class="modal-overlay" on:click|self={() => showUserModal = false}>
    <div class="modal-content">
        <h3 style="margin-top: 0; color: var(--color-primary); border-bottom: 1px solid rgba(255,255,255,0.1); padding-bottom: 16px; margin-bottom: 20px;">
            {editingUser ? 'Edit' : 'Tambah'} Admin User
        </h3>
        
        <div class="form-group">
            <label>Username</label>
            <input type="text" class="form-control" bind:value={userForm.username} placeholder="admin123" />
        </div>
        
        <div class="form-group">
            <label>Password {editingUser ? '(kosongkan jika tidak diubah)' : ''}</label>
            <input type="password" class="form-control" bind:value={userForm.password_hash} placeholder={editingUser ? '********' : 'Password rahasia'} />
        </div>
        
        <div class="form-group">
            <label>Nama Lengkap</label>
            <input type="text" class="form-control" bind:value={userForm.full_name} placeholder="Budi Santoso" />
        </div>
        
        <div class="form-group">
            <label>Email</label>
            <input type="email" class="form-control" bind:value={userForm.email} placeholder="budi@example.com" />
        </div>
        
        <div class="form-group">
            <label>Role</label>
            <select class="form-control" bind:value={userForm.role}>
                <option value="admin">Admin</option>
                <option value="superadmin">Super Admin</option>
            </select>
        </div>
        
        <div style="display: flex; gap: 12px; margin-top: 30px;">
            <button class="btn-secondary" style="flex: 1; padding: 12px;" on:click={() => showUserModal = false}>Batal</button>
            <button class="btn-primary" style="flex: 1; padding: 12px;" on:click={saveUser}>Simpan</button>
        </div>
    </div>
</div>
{/if}

<!-- PAYMENT MODAL FORM -->
{#if showPaymentModal}
<div class="modal-overlay" on:click|self={() => showPaymentModal = false}>
    <div class="modal-content">
        <h3 style="margin-top: 0; color: var(--color-primary); border-bottom: 1px solid rgba(255,255,255,0.1); padding-bottom: 16px; margin-bottom: 20px;">
            {editingPayment ? 'Edit' : 'Tambah'} Metode Pembayaran
        </h3>
        
        <div class="form-group">
            <label>Nama Metode</label>
            <div style="font-size: 0.8rem; color: var(--color-text-muted); margin-bottom: 8px;">Contoh: DANA, BCA, Mandiri, dll</div>
            <input type="text" class="form-control" bind:value={paymentForm.method_name} placeholder="BCA" />
        </div>
        
        <div class="form-group">
            <label>Nomor Rekening / Akun</label>
            <input type="text" class="form-control" bind:value={paymentForm.account_number} placeholder="1234567890" />
        </div>
        
        <div class="form-group">
            <label>Atas Nama</label>
            <input type="text" class="form-control" bind:value={paymentForm.account_name} placeholder="PT Timoer Jauh Runner" />
        </div>
        
        <div class="form-group" style="display: flex; align-items: center; justify-content: space-between; background: rgba(0,0,0,0.2); padding: 12px 16px; border-radius: 8px; margin-top: 24px;">
            <label style="margin: 0; font-size: 1rem;">Status Aktif</label>
            
            <label style="position: relative; display: inline-block; width: 50px; height: 26px; cursor: pointer;">
                <input type="checkbox" bind:checked={paymentForm.is_active} style="opacity: 0; width: 0; height: 0;" />
                <span style="position: absolute; top: 0; left: 0; right: 0; bottom: 0; background: {paymentForm.is_active ? 'var(--color-success)' : '#555'}; border-radius: 26px; transition: 0.3s;"></span>
                <span style="position: absolute; top: 3px; left: {paymentForm.is_active ? '27px' : '3px'}; width: 20px; height: 20px; background: white; border-radius: 50%; transition: 0.3s;"></span>
            </label>
        </div>
        
        <div style="display: flex; gap: 12px; margin-top: 30px;">
            <button class="btn-secondary" style="flex: 1; padding: 12px;" on:click={() => showPaymentModal = false}>Batal</button>
            <button class="btn-primary" style="flex: 1; padding: 12px;" on:click={savePayment}>Simpan</button>
        </div>
    </div>
</div>
{/if}
