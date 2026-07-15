<script>
    import { Router, Route, navigate } from "svelte-routing";
    import Landing from './lib/Landing.svelte';
    import Register from './lib/Register.svelte';
    import Payment from './lib/Payment.svelte';
    import Ticket from './lib/Ticket.svelte';
    import AdminLogin from './lib/AdminLogin.svelte';
    import AdminDashboard from './lib/AdminDashboard.svelte';
    import AdminScanner from './lib/AdminScanner.svelte';
    import AdminEventSettings from './lib/AdminSettings.svelte';
    import AdminSystemSettings from './lib/AdminSystemSettings.svelte';

    export let url = "";
</script>

<svelte:head>
    <title>Timoer Jauh Runner</title>
</svelte:head>

<Router {url}>
    <!-- User Routes -->
    <Route path="/" component={Landing} />
    <Route path="/register" component={Register} />
    <Route path="/payment" component={Payment} />
    <Route path="/ticket" component={Ticket} />

    <!-- Admin Routes -->
    <Route path="/admin" component={AdminLogin} />
    <Route path="/admin/dashboard" component={AdminDashboard} />
    <Route path="/admin/scanner" component={AdminScanner} />
    <Route path="/admin/settings" component={AdminEventSettings} />
    <Route path="/admin/system" component={AdminSystemSettings} />
</Router>
