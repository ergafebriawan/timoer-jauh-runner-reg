<script>
    import { navigate } from "svelte-routing";

    let username = "";
    let password = "";
    let errorMsg = "";

    function handleLogin() {
        if (username === "admin" && password === "timoerjauh") {
            navigate('/admin/dashboard');
        } else {
            errorMsg = "Kredensial tidak valid";
        }
    }
</script>

<div class="login-page" style="max-width: 400px; margin: 80px auto; text-align: center;">
    <div class="glass-card">
        <h2 style="margin-bottom: 20px;">Admin Login</h2>
        <p style="color: var(--color-text-muted); margin-bottom: 30px;">Gunakan username "admin" dan password "timoerjauh"</p>
        
        {#if errorMsg}
            <div style="background: var(--color-primary-dark); padding: 10px; border-radius: 8px; margin-bottom: 20px;">
                {errorMsg}
            </div>
        {/if}

        <form on:submit|preventDefault={handleLogin}>
            <div class="form-group">
                <label>Username</label>
                <input type="text" class="form-control" bind:value={username} required />
            </div>
            <div class="form-group">
                <label>Password</label>
                <input type="password" class="form-control" bind:value={password} required />
            </div>
            <button type="submit" class="btn-primary" style="margin-top: 20px;">Masuk</button>
        </form>
    </div>
</div>
