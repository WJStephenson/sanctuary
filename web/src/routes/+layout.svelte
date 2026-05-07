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
	<header class="stack" style="gap: 0.75rem;">
		<div>
			<h1 style="margin: 0 0 0.25rem; font-size: 1.65rem; font-weight: 600;">
				<a href="/" style="color: inherit; text-decoration: none;">Sanctuary</a>
			</h1>
			<p class="muted" style="margin: 0;">Personal Git forge</p>
		</div>
		<nav class="row" style="flex-wrap: wrap; gap: 0.35rem 1rem; font-size: 0.95rem;">
			<a href="/">Home</a>
			<a href="/repos">Repositories</a>
			<a href="/browse">Browse</a>
			<a href="/graph">Graph</a>
			<a href="/issues">Issues</a>
			<a href="/pulls">Pull requests</a>
			<a href="/guard">Guard</a>
			<a href="/search">Search</a>
			<a href="/timemachine">Time machine</a>
			<a href="/wiki">Wiki</a>
		</nav>
	</header>
	{@render children()}
</main>
