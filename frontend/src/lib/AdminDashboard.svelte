<script>
    import { navigate } from "svelte-routing";
    import { onMount } from 'svelte';
    import * as XLSX from 'xlsx';
    import html2pdf from 'html2pdf.js';

    let stats = { total_participants: 0, total_paid: 0, total_pending: 0 };
    let participants = [];
    let searchQuery = "";
    let statusFilter = "ALL";

    // Pagination
    let currentPage = 1;
    let itemsPerPage = 32;

    // Modals
    let isModalOpen = false;
    let editingParticipant = null;
    let isSaving = false;

    let isBibModalOpen = false;
    let bibParticipant = null;

    let isDetailModalOpen = false;
    let detailParticipant = null;

    let isDeleteConfirmOpen = false;
    let deleteTargetId = null;
    let deleteTargetName = '';

    // Sidebar
    let isSidebarOpen = false;

    function toggleSidebar() { isSidebarOpen = !isSidebarOpen; }
    function closeSidebar() { isSidebarOpen = false; }
    function navTo(path) { closeSidebar(); navigate(path); }

    onMount(async () => {
        await loadData();
    });

    async function loadData() {
        try {
            const resStats = await fetch('http://localhost:8085/api/admin/stats');
            stats = await resStats.json();

            const resParts = await fetch('http://localhost:8085/api/admin/participants');
            participants = await resParts.json() || [];
        } catch (e) {
            console.error(e);
        }
    }

    $: filteredParticipants = participants.filter(p => {
        const matchSearch = p.full_name.toLowerCase().includes(searchQuery.toLowerCase()) || p.nik.includes(searchQuery) || p.email.toLowerCase().includes(searchQuery.toLowerCase());
        const matchStatus = statusFilter === "ALL" || p.status === statusFilter;
        return matchSearch && matchStatus;
    });

    $: totalPages = Math.ceil(filteredParticipants.length / itemsPerPage) || 1;
    
    $: {
        if (searchQuery !== undefined || statusFilter !== undefined || itemsPerPage !== undefined) {
            currentPage = 1;
        }
    }

    $: paginatedParticipants = filteredParticipants.slice((currentPage - 1) * itemsPerPage, currentPage * itemsPerPage);
    $: showStart = filteredParticipants.length > 0 ? (currentPage - 1) * itemsPerPage + 1 : 0;
    $: showEnd = Math.min(currentPage * itemsPerPage, filteredParticipants.length);

    // EXPORT EXCEL
    function exportExcel() {
        if (filteredParticipants.length === 0) return;
        const worksheet = XLSX.utils.json_to_sheet(filteredParticipants);
        const workbook = XLSX.utils.book_new();
        XLSX.utils.book_append_sheet(workbook, worksheet, "Peserta");
        XLSX.writeFile(workbook, "Data_Peserta_TimoerJauh.xlsx");
    }

    // CRUD ACTIONS
    function openEditModal(p) {
        editingParticipant = JSON.parse(JSON.stringify(p));
        isModalOpen = true;
    }

    function closeEditModal() {
        isModalOpen = false;
        editingParticipant = null;
    }

    async function saveParticipant() {
        isSaving = true;
        try {
            const res = await fetch(`http://localhost:8085/api/admin/participants/${editingParticipant.id}`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(editingParticipant)
            });
            if (res.ok) {
                await loadData();
                closeEditModal();
            } else {
                alert("Gagal menyimpan data!");
            }
        } catch (e) {
            alert("Error: " + e.message);
        }
        isSaving = false;
    }

    function openDetailModal(p) {
        detailParticipant = p;
        isDetailModalOpen = true;
    }

    function openDeleteConfirm(p) {
        deleteTargetId = p.id;
        deleteTargetName = p.full_name;
        isDeleteConfirmOpen = true;
    }

    async function confirmDelete() {
        try {
            const res = await fetch(`http://localhost:8085/api/admin/participants/${deleteTargetId}`, { method: 'DELETE' });
            if (res.ok) { await loadData(); }
        } catch (e) { console.error(e); }
        isDeleteConfirmOpen = false;
        deleteTargetId = null;
    }

    // BIB ACTIONS
    function openBibModal(p) {
        bibParticipant = p;
        isBibModalOpen = true;
    }

    function closeBibModal() {
        isBibModalOpen = false;
        bibParticipant = null;
    }

    function downloadBibPDF() {
        const element = document.getElementById('bib-template-export');
        const opt = {
            margin:       0.5,
            filename:     `BIB_${bibParticipant.bib_name}.pdf`,
            image:        { type: 'jpeg', quality: 0.98 },
            html2canvas:  { scale: 2 },
            jsPDF:        { unit: 'in', format: 'a4', orientation: 'landscape' }
        };
        html2pdf().set(opt).from(element).save();
    }
</script>

<style>
    /* ===== HEADER ===== */
    .admin-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 16px 24px;
        background: rgba(11, 15, 25, 0.85);
        backdrop-filter: blur(16px);
        border-bottom: 1px solid rgba(255,255,255,0.06);
        position: sticky;
        top: 0;
        z-index: 100;
    }
    .admin-header h2 { margin: 0; font-size: 1.2rem; }
    .desktop-nav {
        display: flex;
        gap: 8px;
        align-items: center;
    }
    .desktop-nav button {
        padding: 8px 16px;
        font-size: 0.85rem;
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 6px;
    }
    .nav-icon {
        font-size: 1.15rem;
        display: flex;
        align-items: center;
        justify-content: center;
        line-height: 1;
    }
    .hamburger-btn {
        display: none;
        background: transparent;
        border: 1px solid rgba(255,255,255,0.2);
        color: white;
        font-size: 1.4rem;
        padding: 6px 10px;
        border-radius: 6px;
        cursor: pointer;
    }

    /* ===== SIDEBAR ===== */
    .sidebar-overlay {
        display: none;
        position: fixed;
        top: 0; left: 0; right: 0; bottom: 0;
        background: rgba(0,0,0,0.7);
        z-index: 200;
    }
    .sidebar-overlay.open { display: block; }
    .sidebar {
        position: fixed;
        top: 0; left: -280px;
        width: 260px;
        height: 100vh;
        background: var(--color-bg);
        border-right: 1px solid rgba(255,255,255,0.08);
        z-index: 300;
        transition: left 0.3s ease;
        display: flex;
        flex-direction: column;
        padding: 20px 0;
    }
    .sidebar.open { left: 0; }
    .sidebar-header {
        padding: 0 20px 16px;
        border-bottom: 1px solid rgba(255,255,255,0.08);
        display: flex;
        justify-content: space-between;
        align-items: center;
    }
    .sidebar-header h3 { margin: 0; color: var(--color-primary); font-size: 1rem; }
    .sidebar-close {
        background: transparent; border: none;
        color: var(--color-text-muted); font-size: 1.3rem;
        cursor: pointer;
    }
    .sidebar-menu { list-style: none; padding: 12px 0; margin: 0; flex: 1; }
    .sidebar-menu li {
        padding: 12px 24px;
        cursor: pointer;
        font-size: 0.95rem;
        transition: background 0.2s;
        display: flex;
        align-items: center;
        gap: 10px;
    }
    .sidebar-menu li:hover { background: rgba(255,255,255,0.05); }
    .sidebar-menu li.logout { color: var(--color-warning); margin-top: auto; border-top: 1px solid rgba(255,255,255,0.08); }

    /* ===== PAGE CONTENT ===== */
    .page-content { padding: 20px 24px; max-width: 1200px; margin: 0 auto; }

    /* ===== STATS ===== */
    .stats-grid {
        display: grid;
        grid-template-columns: repeat(3, 1fr);
        gap: 16px;
        margin-bottom: 24px;
    }
    .stat-card { text-align: center; }
    .stat-card h4 { margin: 0; font-size: 0.8rem; color: var(--color-text-muted); }
    .stat-card h2 { margin: 8px 0 0 0; font-size: 2.2rem; }

    /* ===== TOOLBAR ===== */
    .custom-grid-toolbar {
        display: grid;
        width: 100%;
        margin-bottom: 24px;
        align-items: center;
    }

    .custom-grid-toolbar input, .custom-grid-toolbar select, .custom-grid-toolbar button {
        box-sizing: border-box;
        margin-bottom: 0;
    }

    .cgt-search input { width: 100%; }
    .cgt-status select { width: 100%; }
    .cgt-export button { width: auto; padding: 8px 16px; background: var(--color-success); font-size: 0.85rem; white-space: nowrap; }

    /* Desktop layout */
    @media (min-width: 769px) {
        .custom-grid-toolbar {
            grid-template-columns: minmax(200px, 320px) 160px 1fr auto;
            grid-template-rows: auto auto;
            column-gap: 24px;
            row-gap: 16px;
        }
        
        .cgt-search { grid-column: 1; grid-row: 1; }
        .cgt-status { grid-column: 2; grid-row: 1; }
        .cgt-export { grid-column: 4; grid-row: 1; justify-self: end; }
        
        .cgt-show { 
            grid-column: 3 / 5; grid-row: 2; 
            justify-self: end; 
            display: flex; align-items: center; gap: 16px; 
        }
    }

    .cgt-show-dropdown { 
        display: flex; align-items: center; gap: 8px; 
        font-size: 0.85rem; color: var(--color-text-muted); 
    }
    .cgt-show-dropdown select {
        background: var(--color-bg); color: white; 
        border: 1px solid rgba(255,255,255,0.2); border-radius: 6px; 
        padding: 4px 8px; font-size: 0.85rem; width: auto;
    }
    .cgt-show-text { 
        font-size: 0.85rem; color: var(--color-text-muted); 
        white-space: nowrap;
    }
    .cgt-show-text strong { color: var(--color-primary); }

    /* ===== MODAL ===== */
    .modal-overlay {
        position: fixed; top: 0; left: 0; right: 0; bottom: 0;
        background: rgba(0,0,0,0.8); display: flex; justify-content: center; align-items: center;
        z-index: 1000; padding: 20px; overflow-y: auto;
    }
    .modal-content {
        background: var(--color-bg); padding: 24px; border-radius: 12px;
        width: 100%; max-width: 600px; border: 1px solid rgba(255,255,255,0.1);
        max-height: 90vh; overflow-y: auto;
    }

    /* ===== BIB ===== */
    .bib-export-container {
        width: 800px; height: 500px; background: white; color: black;
        position: relative; padding: 40px; border: 10px solid var(--color-primary);
        display: flex; flex-direction: column; justify-content: space-between; align-items: center;
    }

    /* ===== RESPONSIVE ===== */

    /* Tablet: 640px - 768px */
    @media (max-width: 768px) {
        .desktop-nav { display: none; }
        .hamburger-btn { display: block; }

        .admin-header h2 { font-size: 1rem; }

        .page-content { padding: 16px; }

        .stats-grid { gap: 10px; }
        .stat-card h2 { font-size: 1.6rem; }
        .stat-card h4 { font-size: 0.7rem; }

        .custom-grid-toolbar {
            grid-template-columns: 1fr auto;
            grid-template-rows: auto auto auto;
            column-gap: 12px;
            row-gap: 12px;
        }
        .cgt-search { grid-column: 1 / 3; grid-row: 1; width: 100%; }
        .cgt-status { grid-column: 1; grid-row: 2; justify-self: start; width: 100%; }
        .cgt-status select { width: 100%; max-width: 200px; }
        .cgt-export { grid-column: 2; grid-row: 2; justify-self: end; }
        
        .cgt-show { 
            grid-column: 1 / 3; grid-row: 3; 
            display: flex; justify-content: space-between; align-items: center; gap: 8px; width: 100%;
        }

        .modal-content { padding: 20px; }
    }

    /* Mobile: 320px - 430px */
    @media (max-width: 430px) {
        .admin-header { padding: 12px 16px; }
        .admin-header h2 { font-size: 0.9rem; }

        .page-content { padding: 12px; }

        .stats-grid { gap: 8px; }
        .stat-card h2 { font-size: 1.3rem; }
        .stat-card h4 { font-size: 0.65rem; letter-spacing: 0; }

        .cgt-show { flex-wrap: wrap; justify-content: flex-end; }

        .modal-content {
            padding: 16px;
            max-width: 100%;
            border-radius: 8px;
        }
        .modal-overlay { padding: 10px; }
    }
</style>

<!-- SIDEBAR OVERLAY -->
<div class="sidebar-overlay {isSidebarOpen ? 'open' : ''}" on:click={closeSidebar}></div>

<!-- SIDEBAR -->
<div class="sidebar {isSidebarOpen ? 'open' : ''}">
    <div class="sidebar-header">
        <h3>📋 Menu Admin</h3>
        <button class="sidebar-close" on:click={closeSidebar}>✕</button>
    </div>
    <ul class="sidebar-menu">
        <li on:click={() => navTo('/admin/dashboard')}>📊 Dashboard</li>
        <li on:click={() => navTo('/admin/settings')}>📋 Event</li>
        <li on:click={() => navTo('/admin/system')}>⚙️ Setting</li>
        <li on:click={() => navTo('/admin/scanner')}>📸 Scanner</li>
        <li class="logout" on:click={() => navTo('/')}>🚪 Logout</li>
    </ul>
</div>

<!-- HEADER -->
<header class="admin-header">
    <h2 class="orbitron" style="color: var(--color-primary);">Admin Dashboard</h2>
    <div class="desktop-nav">
        <button class="btn-secondary" on:click={() => navigate('/admin/settings')}>
            <span class="nav-icon">📋</span><span>Event</span>
        </button>
        <button class="btn-secondary" on:click={() => navigate('/admin/system')}>
            <span class="nav-icon">⚙️</span><span>Setting</span>
        </button>
        <button class="btn-secondary" on:click={() => navigate('/admin/scanner')}>
            <span class="nav-icon">📸</span><span>Scanner</span>
        </button>
        <button class="btn-secondary" style="color: var(--color-warning);" on:click={() => navigate('/')}>
            <span class="nav-icon">🚪</span><span>Logout</span>
        </button>
    </div>
    <button class="hamburger-btn" on:click={toggleSidebar}>☰</button>
</header>

<div class="page-content">
    <!-- Stats Cards -->
    <div class="stats-grid">
        <div class="glass-card stat-card">
            <h4>Total Peserta</h4>
            <h2>{stats.total_participants}</h2>
        </div>
        <div class="glass-card stat-card" style="border-color: rgba(39, 174, 96, 0.4);">
            <h4 style="color: var(--color-success);">Sudah Bayar</h4>
            <h2 style="color: var(--color-success);">{stats.total_paid}</h2>
        </div>
        <div class="glass-card stat-card" style="border-color: rgba(242, 153, 74, 0.4);">
            <h4 style="color: var(--color-warning);">Menunggu</h4>
            <h2 style="color: var(--color-warning);">{stats.total_pending}</h2>
        </div>
    </div>

    <!-- Table Section -->
    <div class="glass-card">
        <!-- Toolbar -->
        <div class="custom-grid-toolbar">
            <div class="cgt-search">
                <input type="text" class="form-control" placeholder="Cari Nama / NIK / Email..." bind:value={searchQuery} />
            </div>
            <div class="cgt-status">
                <select class="form-control" bind:value={statusFilter}>
                    <option value="ALL">Semua Status</option>
                    <option value="PAID">PAID</option>
                    <option value="PENDING">PENDING</option>
                    <option value="CHECKED_IN">CHECKED_IN</option>
                </select>
            </div>
            <div class="cgt-export">
                <button class="btn-primary" on:click={exportExcel}>📥 Export</button>
            </div>
            <div class="cgt-show">
                <div class="cgt-show-dropdown">
                    <span>Tampilkan</span>
                    <select bind:value={itemsPerPage}>
                        <option value={32}>32</option>
                        <option value={50}>50</option>
                        <option value={100}>100</option>
                        <option value={999999}>All</option>
                    </select>
                </div>
                <div class="cgt-show-text">
                    <span>— <strong>{showStart}-{showEnd}</strong> dari <strong>{filteredParticipants.length}</strong> data</span>
                </div>
            </div>
        </div>

        <!-- Table -->
        <div style="overflow-x: auto;">
            <table style="width: 100%; border-collapse: collapse; text-align: left; font-size: 0.9rem;">
                <thead>
                    <tr style="border-bottom: 2px solid rgba(255,255,255,0.1); color: var(--color-text-muted);">
                        <th style="padding: 10px;">BIB</th>
                        <th style="padding: 10px;">Nama Lengkap</th>
                        <th style="padding: 10px;">Email & WA</th>
                        <th style="padding: 10px;">Status</th>
                        <th style="padding: 10px; text-align: right;">Aksi</th>
                    </tr>
                </thead>
                <tbody>
                    {#each paginatedParticipants as p}
                        <tr style="border-bottom: 1px solid rgba(255,255,255,0.05);">
                            <td style="padding: 10px;">
                                <div style="font-family: var(--font-accent); font-weight: bold; font-size: 1.1rem; color: var(--color-primary);">{p.bib_number || '-'}</div>
                                <div style="font-size: 0.8rem; opacity: 0.8;">{p.bib_name}</div>
                            </td>
                            <td style="padding: 10px; font-weight: bold;">
                                {p.full_name}
                                <div style="font-size: 0.75rem; font-weight: normal; color: var(--color-text-muted);">NIK: {p.nik}</div>
                            </td>
                            <td style="padding: 10px;">
                                <div>{p.email}</div>
                                <div style="font-size: 0.75rem; color: var(--color-text-muted);">{p.whatsapp}</div>
                            </td>
                            <td style="padding: 10px;">
                                <span style="padding: 3px 8px; border-radius: 10px; font-size: 0.75rem; font-weight: bold; 
                                    background: {p.status === 'PAID' ? 'var(--color-success)' : p.status === 'PENDING' ? 'var(--color-warning)' : p.status === 'CHECKED_IN' ? 'var(--color-primary)' : 'gray'};
                                    color: {p.status === 'PENDING' ? 'black' : 'white'};">
                                    {p.status}
                                </span>
                            </td>
                            <td style="padding: 10px; text-align: right; white-space: nowrap;">
                                <button style="background: transparent; border: 1px solid var(--color-accent); color: var(--color-accent); padding: 4px 8px; border-radius: 4px; cursor: pointer; margin-right: 3px; font-size: 0.78rem;" on:click={() => openDetailModal(p)}>👁️</button>
                                <button style="background: transparent; border: 1px solid var(--color-primary); color: var(--color-primary); padding: 4px 8px; border-radius: 4px; cursor: pointer; margin-right: 3px; font-size: 0.78rem;" on:click={() => openBibModal(p)}>🏷️</button>
                                <button style="background: transparent; border: 1px solid white; color: white; padding: 4px 8px; border-radius: 4px; cursor: pointer; margin-right: 3px; font-size: 0.78rem;" on:click={() => openEditModal(p)}>✏️</button>
                                <button style="background: transparent; border: 1px solid #e74c3c; color: #e74c3c; padding: 4px 8px; border-radius: 4px; cursor: pointer; font-size: 0.78rem;" on:click={() => openDeleteConfirm(p)}>🗑️</button>
                            </td>
                        </tr>
                    {/each}
                    {#if paginatedParticipants.length === 0}
                        <tr><td colspan="5" style="text-align: center; padding: 20px;">Tidak ada data ditemukan</td></tr>
                    {/if}
                </tbody>
            </table>
        </div>
        
        <!-- Pagination Controls -->
        {#if totalPages > 1}
            <div style="display: flex; justify-content: center; gap: 10px; margin-top: 20px;">
                <button class="btn-secondary" style="padding: 5px 15px;" disabled={currentPage === 1} on:click={() => currentPage--}>Prev</button>
                <span style="display: flex; align-items: center; color: var(--color-text-muted);">Hal {currentPage} / {totalPages}</span>
                <button class="btn-secondary" style="padding: 5px 15px;" disabled={currentPage === totalPages} on:click={() => currentPage++}>Next</button>
            </div>
        {/if}
    </div>
</div>

<!-- EDIT MODAL -->
{#if isModalOpen}
    <div class="modal-overlay" on:click|self={closeEditModal}>
        <div class="modal-content">
            <h3 style="margin-top: 0; color: var(--color-primary); border-bottom: 1px solid rgba(255,255,255,0.1); padding-bottom: 10px;">Edit Peserta</h3>
            
            <div class="form-group">
                <label>Nama Lengkap</label>
                <input type="text" class="form-control" bind:value={editingParticipant.full_name} />
            </div>
            <div class="form-group">
                <label>Nama BIB</label>
                <input type="text" class="form-control" bind:value={editingParticipant.bib_name} />
            </div>
            <div class="form-group">
                <label>NIK</label>
                <input type="text" class="form-control" bind:value={editingParticipant.nik} />
            </div>
            <div class="form-group">
                <label>Email</label>
                <input type="email" class="form-control" bind:value={editingParticipant.email} />
            </div>
            <div class="form-group">
                <label>WhatsApp</label>
                <input type="text" class="form-control" bind:value={editingParticipant.whatsapp} />
            </div>
            <div class="form-group">
                <label>Alamat</label>
                <textarea class="form-control" rows="2" bind:value={editingParticipant.address}></textarea>
            </div>
            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px;">
                <div class="form-group">
                    <label>Kontak Darurat</label>
                    <input type="text" class="form-control" bind:value={editingParticipant.emergency_contact_name} />
                </div>
                <div class="form-group">
                    <label>Telp Darurat</label>
                    <input type="text" class="form-control" bind:value={editingParticipant.emergency_contact_phone} />
                </div>
            </div>
            <div class="form-group">
                <label>Status</label>
                <select class="form-control" bind:value={editingParticipant.status}>
                    <option value="PENDING">PENDING</option>
                    <option value="PAID">PAID</option>
                    <option value="CHECKED_IN">CHECKED_IN</option>
                </select>
            </div>

            <div style="display: flex; justify-content: flex-end; gap: 10px; margin-top: 20px;">
                <button class="btn-secondary" on:click={closeEditModal}>Batal</button>
                <button class="btn-primary" on:click={saveParticipant} disabled={isSaving}>
                    {isSaving ? 'Menyimpan...' : 'Simpan Perubahan'}
                </button>
            </div>
        </div>
    </div>
{/if}

<!-- BIB MODAL -->
{#if isBibModalOpen}
    <div class="modal-overlay" on:click|self={closeBibModal}>
        <div class="modal-content" style="max-width: 900px;">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 10px;">
                <h3 style="margin: 0; color: var(--color-primary);">Template BIB - {bibParticipant.bib_name}</h3>
                <button class="btn-secondary" style="padding: 5px 15px; color: white;" on:click={downloadBibPDF}>🖨️ Cetak PDF</button>
            </div>
            
            <div style="overflow-x: auto; background: #333; padding: 20px; border-radius: 8px;">
                <div id="bib-template-export" class="bib-export-container" style="margin: 0 auto; box-sizing: border-box;">
                    <div style="width: 100%; display: flex; justify-content: space-between; align-items: flex-start;">
                        <div>
                            <h2 style="margin: 0; font-family: 'Orbitron', sans-serif; font-size: 1.5rem; color: var(--color-primary);">Anniversary 1</h2>
                            <h3 style="margin: 0; font-family: 'Montserrat', sans-serif; color: #333;">TIMOER JAUH RUNNERS</h3>
                        </div>
                        <div style="text-align: right;">
                            <div style="font-weight: bold; font-size: 1.2rem;">5K FUN RUN</div>
                            <div style="color: #666; font-size: 0.9rem;">Kategori: UMUM</div>
                        </div>
                    </div>

                    <div style="flex-grow: 1; display: flex; align-items: center; justify-content: center; width: 100%;">
                        <h1 style="font-size: 8rem; margin: 0; font-family: 'Orbitron', sans-serif; letter-spacing: 5px; text-transform: uppercase;">
                            {bibParticipant.bib_name}
                        </h1>
                    </div>

                    <div style="width: 100%; display: flex; justify-content: space-between; align-items: flex-end; border-top: 2px solid #ccc; padding-top: 20px;">
                        <div>
                            <div style="font-weight: bold; font-size: 1.5rem;">{bibParticipant.full_name}</div>
                            <div style="color: #666;">NIK: {bibParticipant.nik}</div>
                        </div>
                        <div style="font-family: 'Orbitron', sans-serif; font-size: 2rem; color: var(--color-accent); font-weight: bold;">
                            #TJR01
                        </div>
                    </div>
                </div>
            </div>

            <div style="text-align: right; margin-top: 20px;">
                <button class="btn-secondary" on:click={closeBibModal}>Tutup</button>
            </div>
        </div>
    </div>
{/if}

<!-- DETAIL MODAL -->
{#if isDetailModalOpen && detailParticipant}
    <div class="modal-overlay" on:click|self={() => isDetailModalOpen = false}>
        <div class="modal-content">
            <h3 style="margin-top: 0; color: var(--color-primary); border-bottom: 1px solid rgba(255,255,255,0.1); padding-bottom: 10px;">Detail Peserta</h3>
            
            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 16px;">
                <div>
                    <div style="font-size: 0.8rem; color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 1px;">Nama Lengkap</div>
                    <div style="font-weight: bold; margin-bottom: 12px;">{detailParticipant.full_name}</div>
                </div>
                <div>
                    <div style="font-size: 0.8rem; color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 1px;">Nama BIB</div>
                    <div style="font-weight: bold; margin-bottom: 12px; font-family: var(--font-accent);">{detailParticipant.bib_name}</div>
                </div>
                <div>
                    <div style="font-size: 0.8rem; color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 1px;">NIK</div>
                    <div style="margin-bottom: 12px;">{detailParticipant.nik}</div>
                </div>
                <div>
                    <div style="font-size: 0.8rem; color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 1px;">Email</div>
                    <div style="margin-bottom: 12px;">{detailParticipant.email}</div>
                </div>
                <div>
                    <div style="font-size: 0.8rem; color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 1px;">WhatsApp</div>
                    <div style="margin-bottom: 12px;">{detailParticipant.whatsapp}</div>
                </div>
                <div>
                    <div style="font-size: 0.8rem; color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 1px;">Status</div>
                    <div style="margin-bottom: 12px;">
                        <span style="padding: 4px 10px; border-radius: 12px; font-size: 0.85rem; font-weight: bold; 
                            background: {detailParticipant.status === 'PAID' ? 'var(--color-success)' : detailParticipant.status === 'PENDING' ? 'var(--color-warning)' : 'var(--color-primary)'};
                            color: {detailParticipant.status === 'PENDING' ? 'black' : 'white'};">
                            {detailParticipant.status}
                        </span>
                    </div>
                </div>
            </div>
            
            <div style="margin-top: 4px;">
                <div style="font-size: 0.8rem; color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 1px;">Alamat</div>
                <div style="margin-bottom: 12px;">{detailParticipant.address}</div>
            </div>
            
            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 16px; border-top: 1px solid rgba(255,255,255,0.08); padding-top: 12px; margin-top: 4px;">
                <div>
                    <div style="font-size: 0.8rem; color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 1px;">Kontak Darurat</div>
                    <div style="margin-bottom: 8px;">{detailParticipant.emergency_contact_name}</div>
                </div>
                <div>
                    <div style="font-size: 0.8rem; color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 1px;">Telp Darurat</div>
                    <div style="margin-bottom: 8px;">{detailParticipant.emergency_contact_phone}</div>
                </div>
            </div>

            <div style="text-align: right; margin-top: 20px;">
                <button class="btn-secondary" on:click={() => isDetailModalOpen = false}>Tutup</button>
            </div>
        </div>
    </div>
{/if}

<!-- DELETE CONFIRMATION MODAL -->
{#if isDeleteConfirmOpen}
    <div class="modal-overlay" on:click|self={() => isDeleteConfirmOpen = false}>
        <div class="modal-content" style="max-width: 420px; text-align: center;">
            <div style="font-size: 3rem; margin-bottom: 16px;">⚠️</div>
            <h3 style="margin-top: 0;">Konfirmasi Hapus</h3>
            <p style="color: var(--color-text-muted);">Apakah Anda yakin ingin menghapus peserta <strong style="color: var(--color-primary);">{deleteTargetName}</strong> secara permanen?</p>
            <p style="color: #e74c3c; font-size: 0.85rem;">Tindakan ini tidak dapat dibatalkan.</p>
            <div style="display: flex; gap: 10px; margin-top: 24px;">
                <button class="btn-secondary" on:click={() => isDeleteConfirmOpen = false}>Batal</button>
                <button class="btn-primary" style="background: #e74c3c;" on:click={confirmDelete}>Ya, Hapus</button>
            </div>
        </div>
    </div>
{/if}
