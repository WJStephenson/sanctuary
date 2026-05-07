<script lang="ts">
	import favicon from '$lib/assets/favicon.svg';
	import '../app.css';

	let { children } = $props();
</script>

<svelte:head>
	<title>Sanctuary</title>
	<link rel="icon" href={favicon} />
</svelte:head>

<main class="stack" style="padding: 1.25rem 1.5rem 2rem; max-width: 58rem; margin: 0 auto;">
	<header>
		<h1 style="margin: 0 0 0.25rem; font-size: 1.65rem; font-weight: 600;">Sanctuary</h1>
		<p class="muted" style="margin: 0;">Personal Git forge · Phase 1</p>
	</header>
	{@render children()}
</main>
